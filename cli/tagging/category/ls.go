// © Broadcom. All Rights Reserved.
// The term "Broadcom" refers to Broadcom Inc. and/or its subsidiaries.
// SPDX-License-Identifier: Apache-2.0

package category

import (
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"io"

	"github.com/vmware/govmomi/cli"
	"github.com/vmware/govmomi/cli/flags"
	"github.com/vmware/govmomi/vapi/tagging"
)

type ls struct {
	*flags.ClientFlag
	*flags.OutputFlag

	names flags.StringList
}

func init() {
	cli.Register("tagging.category.ls", &ls{})
}

func (cmd *ls) Register(ctx context.Context, f *flag.FlagSet) {
	cmd.ClientFlag, ctx = flags.NewClientFlag(ctx)
	cmd.OutputFlag, ctx = flags.NewOutputFlag(ctx)
	cmd.ClientFlag.Register(ctx, f)
	cmd.OutputFlag.Register(ctx, f)

	f.Var(&cmd.names, "n", "Only list items with this name (can be specified multiple times)")
}

func (cmd *ls) Process(ctx context.Context) error {
	if err := cmd.ClientFlag.Process(ctx); err != nil {
		return err
	}
	return cmd.OutputFlag.Process(ctx)
}

func (cmd *ls) Usage() string {
	return "[-n NAME]..."
}

func (cmd *ls) Description() string {
	return `List categories using the vSphere 9.0+ /api/vcenter/tagging/categories API.

Examples:
  govc tagging.category.ls
  govc tagging.category.ls -n my-category
  govc tagging.category.ls -json | jq .`
}

type categoryResult []tagging.CategoryListItem

func (r categoryResult) Write(w io.Writer) error {
	for _, i := range r {
		fmt.Fprintln(w, i.Info.Name)
	}
	return nil
}

func (r categoryResult) MarshalJSON() ([]byte, error) {
	return json.Marshal(struct {
		Items []tagging.CategoryListItem `json:"items"`
	}{Items: append([]tagging.CategoryListItem{}, r...)})
}

func (cmd *ls) Run(ctx context.Context, f *flag.FlagSet) error {
	c, err := cmd.RestClient()
	if err != nil {
		return err
	}
	m := tagging.NewManager(c)

	items, err := m.ListCategories(ctx, cmd.names...)
	if err != nil {
		return err
	}
	return cmd.WriteResult(categoryResult(items))
}
