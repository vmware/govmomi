// © Broadcom. All Rights Reserved.
// The term "Broadcom" refers to Broadcom Inc. and/or its subsidiaries.
// SPDX-License-Identifier: Apache-2.0

package vm_test

import (
	"context"
	"testing"

	"github.com/google/go-cmp/cmp"

	"github.com/vmware/govmomi/cli"
	_ "github.com/vmware/govmomi/cli/vm"
	"github.com/vmware/govmomi/object"
	"github.com/vmware/govmomi/simulator"
	"github.com/vmware/govmomi/vim25"
	"github.com/vmware/govmomi/vim25/mo"
	"github.com/vmware/govmomi/vim25/types"
)

// identity holds the fields of a CustomizationSpec that vm.customize flags can override.
type identity struct {
	Domain, FullName, OrgName string
	DNSSuffix                 []string
}

func identityOf(spec types.CustomizationSpec) identity {
	id := identity{DNSSuffix: spec.GlobalIPSettings.DnsSuffixList}
	switch prep := spec.Identity.(type) {
	case *types.CustomizationLinuxPrep:
		id.Domain = prep.Domain
	case *types.CustomizationSysprep:
		id.Domain = prep.Identification.JoinDomain
		id.FullName = prep.UserData.FullName
		id.OrgName = prep.UserData.OrgName
	}
	return id
}

func TestCustomizeManagedSpec(t *testing.T) {
	tests := []struct {
		name string
		spec string
		prep types.BaseCustomizationIdentitySettings // replaces the identity of spec
		args []string
		want identity
	}{
		{
			name: "windows spec without flags",
			spec: "vcsim-windows-domain",
			want: identity{"DOMAIN", "dougm", "VMware", []string{"spec.example.com"}},
		},
		{
			name: "windows spec with flags",
			spec: "vcsim-windows-domain",
			args: []string{"-domain", "HOME", "-username", "Jane Doe", "-org", "ACME", "-dns-suffix", "flag.example.com"},
			want: identity{"HOME", "Jane Doe", "ACME", []string{"flag.example.com"}},
		},
		{
			name: "windows spec with one flag",
			spec: "vcsim-windows-domain",
			args: []string{"-org", "ACME"},
			want: identity{"DOMAIN", "dougm", "ACME", []string{"spec.example.com"}},
		},
		{
			name: "linux spec without flags",
			spec: "vcsim-linux",
			want: identity{Domain: "eng.vmware.com", DNSSuffix: []string{"spec.example.com"}},
		},
		{
			name: "linux spec with flags",
			spec: "vcsim-linux",
			args: []string{"-domain", "example.com", "-dns-suffix", "flag.example.com"},
			want: identity{Domain: "example.com", DNSSuffix: []string{"flag.example.com"}},
		},
		{
			name: "cloud-init spec without flags",
			spec: "vcsim-linux",
			prep: &types.CustomizationCloudinitPrep{Metadata: "instance-id: test"},
			want: identity{DNSSuffix: []string{"spec.example.com"}},
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			model := simulator.VPX()
			model.Autostart = false // VM must be powered off

			simulator.Test(func(ctx context.Context, c *vim25.Client) {
				// The default vcsim specs do not have a DNS suffix
				m := object.NewCustomizationSpecManager(c)
				item, err := m.GetCustomizationSpec(ctx, test.spec)
				if err != nil {
					t.Fatal(err)
				}
				item.Info.Name = t.Name()
				item.Spec.GlobalIPSettings.DnsSuffixList = []string{"spec.example.com"}
				if test.prep != nil {
					item.Spec.Identity = test.prep
				}
				if err = m.CreateCustomizationSpec(ctx, *item); err != nil {
					t.Fatal(err)
				}

				var got *types.CustomizationSpec
				simulator.Map(ctx).Handler = func(
					_ *simulator.Context, method *simulator.Method,
				) (mo.Reference, types.BaseMethodFault) {
					if req, ok := method.Body.(*types.CustomizeVM_Task); ok {
						got = &req.Spec
					}
					return nil, nil
				}

				u := *c.URL()
				u.User = simulator.DefaultLogin
				t.Setenv("GOVC_URL", u.String())
				t.Setenv("GOVC_INSECURE", "true")
				t.Setenv("GOVC_PERSIST_SESSION", "false")

				args := append([]string{"vm.customize", "-vm", "DC0_H0_VM0"}, test.args...)
				if rc := cli.Run(append(args, item.Info.Name)); rc != 0 {
					t.Fatalf("exit code %d", rc)
				}
				if got == nil {
					t.Fatal("no CustomizeVM_Task request")
				}
				if diff := cmp.Diff(test.want, identityOf(*got)); diff != "" {
					t.Errorf("unexpected spec (-want +got):\n%s", diff)
				}
			}, model)
		})
	}
}
