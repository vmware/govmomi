// © Broadcom. All Rights Reserved.
// The term "Broadcom" refers to Broadcom Inc. and/or its subsidiaries.
// SPDX-License-Identifier: Apache-2.0

package simulator

import (
	"crypto/sha1"
	"crypto/tls"
	"encoding/hex"
	"fmt"
	"hash"
	"io"
	"log"
	"net/http"
	"net/url"
	"os"
	"path"
	"strings"
	"sync"

	"github.com/vmware/govmomi/vim25/methods"
	"github.com/vmware/govmomi/vim25/mo"
	"github.com/vmware/govmomi/vim25/soap"
	"github.com/vmware/govmomi/vim25/types"
)

type metadata struct {
	sha1 []byte
	size int64
}

type HttpNfcLease struct {
	mo.HttpNfcLease
	files    map[string]string
	metadata map[string]metadata

	// destroyOnAbort rolls the entity back when the lease is aborted, as
	// vCenter does for an import. Export leases leave their entity alone.
	destroyOnAbort bool
}

var (
	// vcsim's own certificate is self-signed and the pull source is a test
	// server, so certificate checks here would only ever reject valid fixtures.
	nfcPullClient = &http.Client{Transport: &http.Transport{
		TLSClientConfig: &tls.Config{InsecureSkipVerify: true},
	}}

	nfcLease  sync.Map // HTTP access to NFC leases are token based and do not require Session auth
	nfcPrefix = "/nfc/"
)

// ServeNFC handles NFC file upload/download
func ServeNFC(w http.ResponseWriter, r *http.Request) {
	p := strings.Split(r.URL.Path, "/")
	id, name := p[len(p)-2], p[len(p)-1]
	ref := types.ManagedObjectReference{Type: "HttpNfcLease", Value: id}
	l, ok := nfcLease.Load(ref)
	if !ok {
		log.Printf("invalid NFC lease: %s", id)
		http.NotFound(w, r)
		return
	}
	lease := l.(*HttpNfcLease)
	file, ok := lease.files[name]
	if !ok {
		log.Printf("invalid NFC device id: %s", name)
		http.NotFound(w, r)
		return
	}

	status := http.StatusOK
	var sum hash.Hash
	var dst io.Writer = w
	var src io.ReadCloser

	switch r.Method {
	case http.MethodPut, http.MethodPost:
		sum = sha1.New()
		dst = sum
		src = r.Body
	case http.MethodGet:
		f, err := os.Open(file)
		if err != nil {
			http.NotFound(w, r)
			return
		}
		src = f
	default:
		status = http.StatusMethodNotAllowed
	}

	n, err := io.Copy(dst, src)
	_ = src.Close()
	if sum != nil {
		lease.metadata[name] = metadata{
			sha1: sum.Sum(nil),
			size: n,
		}
	}

	msg := fmt.Sprintf("transferred %d bytes", n)
	if err != nil {
		status = http.StatusInternalServerError
		msg = err.Error()
	}
	tracef("nfc %s %s: %s", r.Method, file, msg)
	w.WriteHeader(status)
}

func (l *HttpNfcLease) error(ctx *Context, err *types.LocalizedMethodFault) {
	ctx.WithLock(l, func() {
		ctx.Update(l, []types.PropertyChange{
			{Name: "state", Val: types.HttpNfcLeaseStateError},
			{Name: "error", Val: err},
		})
	})
}

func (l *HttpNfcLease) ready(ctx *Context, entity types.ManagedObjectReference, urls []types.HttpNfcLeaseDeviceUrl) {
	info := &types.HttpNfcLeaseInfo{
		Lease:        l.Self,
		Entity:       entity,
		DeviceUrl:    urls,
		LeaseTimeout: 300,
	}

	ctx.WithLock(l, func() {
		ctx.Update(l, []types.PropertyChange{
			{Name: "state", Val: types.HttpNfcLeaseStateReady},
			{Name: "info", Val: info},
		})
	})
}

func newHttpNfcLease(ctx *Context) *HttpNfcLease {
	lease := &HttpNfcLease{
		HttpNfcLease: mo.HttpNfcLease{
			State: types.HttpNfcLeaseStateInitializing,
		},
		files:    make(map[string]string),
		metadata: make(map[string]metadata),
	}

	ctx.Session.Put(lease)
	nfcLease.Store(lease.Reference(), lease)

	return lease
}

func leaseURL(ctx *Context) *url.URL {
	opt := ctx.Map.OptionManager().find("vcsim.server.url")

	u, _ := url.Parse(opt.Value.(string))

	// See NfcLease.DeviceUrl doc:
	//  If a "*" is returned the client must substitute "*" with the
	//  hostname or IP address used when connecting to the server.
	// This is the case when connecting directly to an ESX host.
	if ctx.Map.IsESX() {
		u.Host = "*"
	}

	return u
}

func (l *HttpNfcLease) HttpNfcLeaseComplete(ctx *Context, req *types.HttpNfcLeaseComplete) soap.HasFault {
	ctx.Session.Remove(ctx, req.This)
	nfcLease.Delete(req.This)

	return &methods.HttpNfcLeaseCompleteBody{
		Res: new(types.HttpNfcLeaseCompleteResponse),
	}
}

func (l *HttpNfcLease) HttpNfcLeaseAbort(ctx *Context, req *types.HttpNfcLeaseAbort) soap.HasFault {
	if l.destroyOnAbort && l.Info != nil {
		if vm, ok := ctx.Map.Get(l.Info.Entity).(*VirtualMachine); ok {
			ctx.Map.Get(vm.DestroyTask(ctx, &types.Destroy_Task{This: vm.Self}).(*methods.Destroy_TaskBody).Res.Returnval).(*Task).Wait()
		}
	}

	ctx.Session.Remove(ctx, req.This)
	nfcLease.Delete(req.This)

	return &methods.HttpNfcLeaseAbortBody{
		Res: new(types.HttpNfcLeaseAbortResponse),
	}
}

func (l *HttpNfcLease) HttpNfcLeaseProgress(ctx *Context, req *types.HttpNfcLeaseProgress) soap.HasFault {
	l.TransferProgress = req.Percent

	return &methods.HttpNfcLeaseProgressBody{
		Res: new(types.HttpNfcLeaseProgressResponse),
	}
}

func (l *HttpNfcLease) getDeviceKey(name string) string {
	for _, devUrl := range l.Info.DeviceUrl {
		if name == devUrl.TargetId {
			return devUrl.Key
		}
	}
	return "unknown"
}

func (l *HttpNfcLease) HttpNfcLeaseGetManifest(ctx *Context, req *types.HttpNfcLeaseGetManifest) soap.HasFault {
	entries := []types.HttpNfcLeaseManifestEntry{}
	for name, md := range l.metadata {
		entries = append(entries, types.HttpNfcLeaseManifestEntry{
			Key:  l.getDeviceKey(name),
			Sha1: hex.EncodeToString(md.sha1),
			Size: md.size,
		})
	}
	return &methods.HttpNfcLeaseGetManifestBody{
		Res: &types.HttpNfcLeaseGetManifestResponse{
			Returnval: entries,
		},
	}
}

func (l *HttpNfcLease) targetFile(importKey string) (string, bool) {
	for _, devURL := range l.Info.DeviceUrl {
		if devURL.ImportKey == importKey {
			name, ok := l.files[devURL.TargetId]
			return name, ok
		}
	}
	return "", false
}

func (l *HttpNfcLease) pull(ctx *Context, src types.HttpNfcLeaseSourceFile) types.BaseMethodFault {
	name, ok := l.targetFile(src.TargetDeviceId)
	if !ok {
		return &types.InvalidArgument{InvalidProperty: "targetDeviceId"}
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, src.Url, nil)
	if err != nil {
		return &types.InvalidArgument{InvalidProperty: "url"}
	}
	for _, h := range src.HttpHeaders {
		req.Header.Set(h.Key, h.Value)
	}

	res, err := nfcPullClient.Do(req)
	if err != nil {
		return &types.FileFault{File: src.Url}
	}
	defer res.Body.Close()

	if res.StatusCode < 200 || res.StatusCode > 299 {
		return &types.FileFault{File: src.Url}
	}

	f, err := os.Create(name)
	if err != nil {
		return &types.FileFault{File: name}
	}
	defer f.Close()

	sum := sha1.New()
	n, err := io.Copy(io.MultiWriter(f, sum), res.Body)
	if err != nil {
		return &types.FileFault{File: name}
	}

	l.metadata[path.Base(name)] = metadata{sha1: sum.Sum(nil), size: n}

	return nil
}

func (l *HttpNfcLease) HttpNfcLeasePullFromUrlsTask(ctx *Context, req *types.HttpNfcLeasePullFromUrls_Task) soap.HasFault {
	task := CreateTask(l, "HttpNfcLeasePullFromUrls", func(*Task) (types.AnyType, types.BaseMethodFault) {
		for _, src := range req.Files {
			if fault := l.pull(ctx, src); fault != nil {
				return nil, fault
			}
		}
		return nil, nil
	})

	return &methods.HttpNfcLeasePullFromUrls_TaskBody{
		Res: &types.HttpNfcLeasePullFromUrls_TaskResponse{
			Returnval: task.Run(ctx),
		},
	}
}
