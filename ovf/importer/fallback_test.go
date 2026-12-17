// © Broadcom. All Rights Reserved.
// The term "Broadcom" refers to Broadcom Inc. and/or its subsidiaries.
// SPDX-License-Identifier: Apache-2.0

package importer

import (
	"bytes"
	"context"
	"errors"
	"io"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/vmware/govmomi/find"
	"github.com/vmware/govmomi/object"
	"github.com/vmware/govmomi/simulator"
	"github.com/vmware/govmomi/vim25"
	"github.com/vmware/govmomi/vim25/progress"
	"github.com/vmware/govmomi/vim25/types"
)

const diskContent = "not really a stream-optimized vmdk, but it round-trips"

func newArchiveDir(t *testing.T) string {
	t.Helper()

	dir := t.TempDir()

	ovfSrc, err := os.ReadFile(filepath.Join("..", "fixtures", "ttylinux.ovf"))
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "ttylinux.ovf"), ovfSrc, 0600); err != nil {
		t.Fatal(err)
	}

	disk := filepath.Join(dir, "ttylinux-pc_i486-16.1-disk1.vmdk")
	if err := os.WriteFile(disk, []byte(diskContent), 0600); err != nil {
		t.Fatal(err)
	}

	return dir
}

func newImporter(t *testing.T, ctx context.Context, c *vim25.Client, dir string, log ...*strings.Builder) *Importer {
	t.Helper()

	finder := find.NewFinder(c)

	dc, err := finder.DefaultDatacenter(ctx)
	if err != nil {
		t.Fatal(err)
	}
	finder.SetDatacenter(dc)

	ds, err := finder.DefaultDatastore(ctx)
	if err != nil {
		t.Fatal(err)
	}
	pools, err := finder.ResourcePoolList(ctx, "*/Resources")
	if err != nil {
		t.Fatal(err)
	}
	pool := pools[0]
	folder, err := dc.Folders(ctx)
	if err != nil {
		t.Fatal(err)
	}

	return &Importer{
		Log: func(s string) (int, error) {
			for _, b := range log {
				b.WriteString(s)
			}
			return len(s), nil
		},
		Client:       c,
		Finder:       finder,
		Sinker:       progress.NewProgressLogger(func(string) (int, error) { return 0, nil }, ""),
		Datacenter:   dc,
		Datastore:    ds,
		ResourcePool: pool,
		Folder:       folder.VmFolder,
		Archive:      &FileArchive{Path: filepath.Join(dir, "ttylinux.ovf"), Opener: Opener{Client: c}},
	}
}

func datastoreFile(t *testing.T, ctx context.Context, ds *object.Datastore, path string) []byte {
	t.Helper()

	r, _, err := ds.Download(ctx, path, nil)
	if err != nil {
		t.Fatalf("download %s: %s", path, err)
	}
	defer r.Close()

	b, err := io.ReadAll(r)
	if err != nil {
		t.Fatal(err)
	}
	return b
}

func TestImportDirect(t *testing.T) {
	simulator.Run(func(ctx context.Context, c *vim25.Client) error {
		dir := newArchiveDir(t)
		imp := newImporter(t, ctx, c, dir)

		name := "direct"
		ref, err := imp.Import(ctx, filepath.Join(dir, "ttylinux.ovf"), Options{Name: &name})
		if err != nil {
			t.Fatalf("direct import: %s", err)
		}
		if ref == nil {
			t.Fatal("expected a VM reference")
		}
		return nil
	})
}

func TestImportViaVCenterStagesAndPulls(t *testing.T) {
	simulator.Run(func(ctx context.Context, c *vim25.Client) error {
		dir := newArchiveDir(t)
		imp := newImporter(t, ctx, c, dir)

		name := "staged"
		ref, err := imp.importViaVCenter(ctx, filepath.Join(dir, "ttylinux.ovf"), Options{Name: &name})
		if err != nil {
			t.Fatalf("vCenter import: %s", err)
		}
		if ref == nil {
			t.Fatal("expected a VM reference")
		}

		vm := object.NewVirtualMachine(c, *ref)
		var devices []types.BaseVirtualDevice
		list, err := vm.Device(ctx)
		if err != nil {
			t.Fatal(err)
		}
		devices = list

		var found bool
		for _, d := range devices {
			disk, ok := d.(*types.VirtualDisk)
			if !ok {
				continue
			}
			found = true

			backing := disk.Backing.(types.BaseVirtualDeviceFileBackingInfo).GetVirtualDeviceFileBackingInfo()
			var p object.DatastorePath
			p.FromString(backing.FileName)

			if got := datastoreFile(t, ctx, imp.Datastore, p.Path); !bytes.Equal(got, []byte(diskContent)) {
				t.Fatalf("pulled disk content = %q, want %q", got, diskContent)
			}
		}
		if !found {
			t.Fatal("imported VM has no disk")
		}

		return nil
	})
}

func TestImportViaVCenterRemovesStagedFiles(t *testing.T) {
	simulator.Run(func(ctx context.Context, c *vim25.Client) error {
		dir := newArchiveDir(t)
		imp := newImporter(t, ctx, c, dir)

		name := "staged-cleanup"
		if _, err := imp.importViaVCenter(ctx, filepath.Join(dir, "ttylinux.ovf"), Options{Name: &name}); err != nil {
			t.Fatalf("vCenter import: %s", err)
		}

		browser, err := imp.Datastore.Browser(ctx)
		if err != nil {
			t.Fatal(err)
		}
		task, err := browser.SearchDatastore(ctx, imp.Datastore.Path(stagingDirectory), nil)
		if err != nil {
			t.Fatal(err)
		}
		info, err := task.WaitForResult(ctx, nil)
		if err != nil {
			t.Fatal(err)
		}
		res, ok := info.Result.(types.HostDatastoreBrowserSearchResults)
		if !ok {
			t.Fatalf("unexpected search result %T", info.Result)
		}
		if len(res.File) != 0 {
			t.Fatalf("staging directory still holds %d file(s)", len(res.File))
		}

		return nil
	})
}

// unreachableDeviceURLs points the lease device URLs vcsim hands out at a
// closed port, standing in for an ESXi host the client cannot route to.
func unreachableDeviceURLs(t *testing.T, ctx context.Context, c *vim25.Client) {
	t.Helper()

	l, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	addr := l.Addr().String()
	if err := l.Close(); err != nil {
		t.Fatal(err)
	}

	m := object.NewOptionManager(c, *c.ServiceContent.Setting)
	err = m.Update(ctx, []types.BaseOptionValue{&types.OptionValue{
		Key:   "vcsim.server.url",
		Value: "https://" + addr,
	}})
	if err != nil {
		t.Fatal(err)
	}
}

func TestImportFallsBackWhenDeviceURLIsUnreachable(t *testing.T) {
	simulator.Run(func(ctx context.Context, c *vim25.Client) error {
		dir := newArchiveDir(t)
		imp := newImporter(t, ctx, c, dir)

		unreachableDeviceURLs(t, ctx, c)

		name := "fallback"
		ref, err := imp.Import(ctx, filepath.Join(dir, "ttylinux.ovf"), Options{Name: &name})
		if err != nil {
			t.Fatalf("import with fallback: %s", err)
		}

		vm := object.NewVirtualMachine(c, *ref)
		devices, err := vm.Device(ctx)
		if err != nil {
			t.Fatal(err)
		}
		for _, d := range devices {
			disk, ok := d.(*types.VirtualDisk)
			if !ok {
				continue
			}
			backing := disk.Backing.(types.BaseVirtualDeviceFileBackingInfo).GetVirtualDeviceFileBackingInfo()
			var p object.DatastorePath
			p.FromString(backing.FileName)

			if got := datastoreFile(t, ctx, imp.Datastore, p.Path); !bytes.Equal(got, []byte(diskContent)) {
				t.Fatalf("pulled disk content = %q, want %q", got, diskContent)
			}
		}

		return nil
	})
}

func TestLocalArchiveFailureDoesNotTriggerFallback(t *testing.T) {
	simulator.Run(func(ctx context.Context, c *vim25.Client) error {
		dir := newArchiveDir(t)
		var log strings.Builder
		imp := newImporter(t, ctx, c, dir, &log)

		if err := os.Remove(filepath.Join(dir, "ttylinux-pc_i486-16.1-disk1.vmdk")); err != nil {
			t.Fatal(err)
		}

		name := "missing-disk"
		_, err := imp.Import(ctx, filepath.Join(dir, "ttylinux.ovf"), Options{Name: &name})
		if err == nil {
			t.Fatal("expected the import to fail")
		}
		if isDirectUploadError(err) {
			t.Fatalf("a missing disk must not look like an unreachable host: %s", err)
		}
		if strings.Contains(log.String(), "Retrying the import through vCenter") {
			t.Fatal("a local archive failure must not retry through vCenter")
		}

		return nil
	})
}

func TestFallbackVerifiesManifest(t *testing.T) {
	simulator.Run(func(ctx context.Context, c *vim25.Client) error {
		dir := newArchiveDir(t)
		imp := newImporter(t, ctx, c, dir)
		imp.VerifyManifest = true

		mf := "SHA1(ttylinux-pc_i486-16.1-disk1.vmdk)= " + strings.Repeat("0", 40) + "\n"
		if err := os.WriteFile(filepath.Join(dir, "ttylinux.mf"), []byte(mf), 0600); err != nil {
			t.Fatal(err)
		}

		name := "staged-bad-manifest"
		_, err := imp.importViaVCenter(ctx, filepath.Join(dir, "ttylinux.ovf"), Options{Name: &name})
		if err == nil {
			t.Fatal("a staged import must not accept a disk that fails its manifest checksum")
		}

		return nil
	})
}

func TestArchiveReadFailureDoesNotTriggerFallback(t *testing.T) {
	simulator.Run(func(ctx context.Context, c *vim25.Client) error {
		dir := newArchiveDir(t)
		var log strings.Builder
		imp := newImporter(t, ctx, c, dir, &log)

		// A directory opens but cannot be read, so the failure surfaces during
		// transfer rather than at Open.
		disk := filepath.Join(dir, "ttylinux-pc_i486-16.1-disk1.vmdk")
		if err := os.Remove(disk); err != nil {
			t.Fatal(err)
		}
		if err := os.Mkdir(disk, 0700); err != nil {
			t.Fatal(err)
		}

		name := "unreadable-disk"
		if _, err := imp.Import(ctx, filepath.Join(dir, "ttylinux.ovf"), Options{Name: &name}); err == nil {
			t.Fatal("expected the import to fail")
		}
		if strings.Contains(log.String(), "Retrying the import through vCenter") {
			t.Fatal("an unreadable local disk must not retry through vCenter")
		}

		return nil
	})
}

func TestStageRegistersPathBeforeUploading(t *testing.T) {
	simulator.Run(func(ctx context.Context, c *vim25.Client) error {
		dir := newArchiveDir(t)
		imp := newImporter(t, ctx, c, dir)

		c.Client.Transport = refusePut{base: c.Client.Transport}

		name := "stage-failure"
		staged, err := imp.stage(ctx, filepath.Join(dir, "ttylinux.ovf"), Options{Name: &name})
		if err == nil {
			t.Fatal("expected staging to fail")
		}
		if len(staged) == 0 {
			t.Fatal("a failed upload must still report its path so cleanup can remove it")
		}

		return nil
	})
}

type refusePut struct{ base http.RoundTripper }

func (t refusePut) RoundTrip(r *http.Request) (*http.Response, error) {
	if r.Method == http.MethodPut && strings.HasPrefix(r.URL.Path, "/folder/") {
		return nil, errors.New("simulated staging failure")
	}
	return t.base.RoundTrip(r)
}
