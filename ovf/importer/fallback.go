// © Broadcom. All Rights Reserved.
// The term "Broadcom" refers to Broadcom Inc. and/or its subsidiaries.
// SPDX-License-Identifier: Apache-2.0

package importer

import (
	"context"
	"crypto/tls"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"path"
	"time"

	"github.com/google/uuid"

	"github.com/vmware/govmomi/nfc"
	"github.com/vmware/govmomi/object"
	"github.com/vmware/govmomi/task"
	"github.com/vmware/govmomi/vim25/progress"
	"github.com/vmware/govmomi/vim25/soap"
	"github.com/vmware/govmomi/vim25/types"
)

const stagingDirectory = "govmomi-ovf-staging"

// Staged disks keep a neutral extension: a ".vmdk" on VMFS acquires virtual
// disk semantics, and a stream-optimized blob is not a valid hosted disk.
const stagingSuffix = ".upload"

const pullTimeout = 4 * time.Hour

// directUploadError marks an upload that failed before any disk data reached
// the server, leaving the import undisturbed and safe to retry another way.
type directUploadError struct {
	err error
}

func (e *directUploadError) Error() string {
	return e.err.Error()
}

func (e *directUploadError) Unwrap() error {
	return e.err
}

func isDirectUploadError(err error) bool {
	var e *directUploadError
	return errors.As(err, &e)
}

// countingReader separates a transfer that never started from one the archive
// itself broke: a zero count alone cannot tell them apart.
type countingReader struct {
	r   io.Reader
	n   int64
	err error
}

func (c *countingReader) Read(p []byte) (int, error) {
	n, err := c.r.Read(p)
	c.n += int64(n)
	if err != nil && err != io.EOF {
		c.err = err
	}
	return n, err
}

type stagedDisk struct {
	url           *url.URL
	datastorePath string
	size          int64
	create        bool
}

// importViaVCenter imports without the client ever connecting to the lease
// device URLs: each disk is uploaded to the datastore through vCenter, and the
// target host is then told to pull it from there.
func (imp *Importer) importViaVCenter(ctx context.Context, fpath string, opts Options) (*types.ManagedObjectReference, error) {
	thumbprint, err := imp.vcenterThumbprint(ctx)
	if err != nil {
		return nil, err
	}

	cookie := imp.Client.SessionCookie()
	if cookie == nil || cookie.Value == "" {
		return nil, errors.New("vCenter supplied no session cookie for the host to pull with")
	}

	staged, err := imp.stage(ctx, fpath, opts)

	defer func() {
		if staged != nil {
			imp.removeStaged(ctx, staged)
		}
	}()

	if err != nil {
		return nil, err
	}

	info, lease, err := imp.ImportVApp(ctx, fpath, opts)
	if err != nil {
		return nil, err
	}

	sources := make([]types.HttpNfcLeaseSourceFile, 0, len(info.Items))
	for _, item := range info.Items {
		disk, ok := staged[item.DeviceId]
		if !ok {
			_ = lease.Abort(ctx, nil)
			return nil, fmt.Errorf("lease asked for device %q, which was not staged", item.DeviceId)
		}

		sources = append(sources, types.HttpNfcLeaseSourceFile{
			TargetDeviceId: item.DeviceId,
			Url:            disk.url.String(),
			Create:         disk.create,
			Size:           disk.size,
			// Required even though the host already trusts vCenter: it
			// validates this value, not its own trust store.
			SslThumbprint: thumbprint,
			HttpHeaders: []types.KeyValue{{
				Key:   "Cookie",
				Value: fmt.Sprintf(`vmware_soap_session="%s"`, cookie.Value),
			}},
		})
	}

	keep, err := imp.pullAndComplete(ctx, lease, sources, info.Items)
	if keep {
		imp.logf("Keeping staged files, the pull may still be reading them: %s\n", stagedPaths(staged))
		staged = nil
	}
	if err != nil {
		return nil, err
	}

	return &info.Entity, nil
}

// pullAndComplete reports whether the staged files must be kept, which they
// must whenever the pull's outcome is unknown rather than merely failed.
func (imp *Importer) pullAndComplete(ctx context.Context, lease *nfc.Lease, sources []types.HttpNfcLeaseSourceFile, items []nfc.FileItem) (keep bool, err error) {
	wait, cancel := context.WithTimeout(ctx, pullTimeout)
	defer cancel()

	if err := lease.PullFromUrls(wait, sources); err != nil {
		_ = lease.Abort(ctx, nil)
		return wait.Err() != nil, err
	}

	for _, item := range items {
		if err := imp.verifyManifest(ctx, lease, item); err != nil {
			_ = lease.Abort(ctx, nil)
			return false, err
		}
	}

	return false, lease.Complete(ctx)
}

func (imp *Importer) stage(ctx context.Context, fpath string, opts Options) (map[string]*stagedDisk, error) {
	spec, err := imp.importSpec(ctx, fpath, opts)
	if err != nil {
		return nil, err
	}

	// NewURL builds its dcPath parameter from DatacenterPath, which only a
	// lookup populates.
	if imp.Datastore.DatacenterPath == "" {
		if err := imp.Datastore.FindInventoryPath(ctx); err != nil {
			return nil, err
		}
	}

	if err := imp.makeStagingDirectory(ctx); err != nil {
		return nil, err
	}

	staged := make(map[string]*stagedDisk, len(spec.FileItem))

	for _, item := range spec.FileItem {
		f, size, err := imp.Archive.Open(item.Path)
		if err != nil {
			return staged, err
		}

		dsPath := path.Join(stagingDirectory, uuid.New().String()+stagingSuffix)
		u := imp.Datastore.NewURL(dsPath)

		// Registered before the transfer: an upload interrupted part way still
		// leaves a file that cleanup has to find.
		staged[item.DeviceId] = &stagedDisk{
			url:           u,
			datastorePath: imp.Datastore.Path(dsPath),
			size:          size,
			create:        item.Create,
		}

		logger := progress.NewProgressLogger(imp.Log, fmt.Sprintf("Staging %s via vCenter... ", path.Base(item.Path)))
		err = imp.Client.Upload(ctx, f, u, &soap.Upload{
			ContentLength: size,
			Progress:      logger,
			Method:        http.MethodPut,
		})
		logger.Wait()
		_ = f.Close()

		if err != nil {
			return staged, err
		}
	}

	return staged, nil
}

func (imp *Importer) makeStagingDirectory(ctx context.Context) error {
	m := object.NewFileManager(imp.Client)

	err := m.MakeDirectory(ctx, imp.Datastore.Path(stagingDirectory), imp.Datacenter, true)
	if err == nil || !soap.IsSoapFault(err) {
		return err
	}

	if _, ok := soap.ToSoapFault(err).VimFault().(types.FileAlreadyExists); ok {
		return nil
	}

	return err
}

func (imp *Importer) removeStaged(ctx context.Context, staged map[string]*stagedDisk) {
	m := object.NewFileManager(imp.Client)

	for _, disk := range staged {
		task, err := m.DeleteDatastoreFile(ctx, disk.datastorePath, imp.Datacenter)
		if err == nil {
			_, err = task.WaitForResult(ctx, nil)
		}
		if err == nil || isFileNotFound(err) {
			continue
		}
		imp.logf("Could not remove staged file %s: %s\n", disk.datastorePath, err)
	}
}

// isFileNotFound reports a staged file that was never created, which happens
// when the upload failed before the server opened it.
func isFileNotFound(err error) bool {
	if soap.IsSoapFault(err) {
		switch soap.ToSoapFault(err).VimFault().(type) {
		case types.FileNotFound, types.InvalidDatastorePath:
			return true
		}
	}
	if t, ok := err.(task.Error); ok && t.Fault() != nil {
		switch t.Fault().(type) {
		case *types.FileNotFound, *types.InvalidDatastorePath:
			return true
		}
	}
	return false
}

func stagedPaths(staged map[string]*stagedDisk) string {
	paths := make([]string, 0, len(staged))
	for _, disk := range staged {
		paths = append(paths, disk.datastorePath)
	}
	return fmt.Sprint(paths)
}

func (imp *Importer) vcenterThumbprint(ctx context.Context) (string, error) {
	host := imp.Client.URL().Host

	if tp := imp.Client.Thumbprint(host); tp != "" {
		return tp, nil
	}

	// Reuse the client's TLS settings so this dial honours the same CA bundle
	// or insecure choice the caller made.
	cfg := imp.Client.DefaultTransport().TLSClientConfig
	if cfg != nil {
		cfg = cfg.Clone()
	}

	d := &tls.Dialer{Config: cfg}
	conn, err := d.DialContext(ctx, "tcp", hostPort(host))
	if err != nil {
		return "", fmt.Errorf("could not read the vCenter certificate: %w", err)
	}
	defer conn.Close()

	state := conn.(*tls.Conn).ConnectionState()
	if len(state.PeerCertificates) == 0 {
		return "", errors.New("vCenter presented no certificate")
	}

	return soap.ThumbprintSHA1(state.PeerCertificates[0]), nil
}

func hostPort(host string) string {
	if _, _, err := net.SplitHostPort(host); err == nil {
		return host
	}
	return net.JoinHostPort(host, "443")
}

func (imp *Importer) logf(format string, args ...any) {
	if imp.Log == nil {
		return
	}
	_, _ = imp.Log(fmt.Sprintf(format, args...))
}
