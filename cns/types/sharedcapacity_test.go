// © Broadcom. All Rights Reserved.
// The term "Broadcom" refers to Broadcom Inc. and/or its subsidiaries.
// SPDX-License-Identifier: Apache-2.0

package types

import (
	"strings"
	"testing"

	"github.com/vmware/govmomi/vim25/types"
	"github.com/vmware/govmomi/vim25/xml"
)

// TestCnsBlockBackingDetailsSharedCapacity verifies that a client can tell a
// server that does not report sharedCapacityInMb from one that reports 0 or -1.
func TestCnsBlockBackingDetailsSharedCapacity(t *testing.T) {
	capacity := func(v int64) *int64 { return &v }

	tests := []struct {
		name    string
		element string
		want    *int64
	}{
		{name: "not reported"},
		{name: "unknown", element: "<sharedCapacityInMb>-1</sharedCapacityInMb>", want: capacity(-1)},
		{name: "zero", element: "<sharedCapacityInMb>0</sharedCapacityInMb>", want: capacity(0)},
		{name: "shared", element: "<sharedCapacityInMb>6144</sharedCapacityInMb>", want: capacity(6144)},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			body := `<backingObjectDetails xmlns:xsi="http://www.w3.org/2001/XMLSchema-instance" ` +
				`xsi:type="CnsBlockBackingDetails"><capacityInMb>10240</capacityInMb>` +
				test.element + `</backingObjectDetails>`

			dec := xml.NewDecoder(strings.NewReader(body))
			dec.TypeFunc = types.TypeFunc()

			var details CnsBlockBackingDetails
			if err := dec.Decode(&details); err != nil {
				t.Fatal(err)
			}
			if details.CapacityInMb != 10240 {
				t.Errorf("capacityInMb = %d", details.CapacityInMb)
			}

			got := details.SharedCapacityInMb
			switch {
			case test.want == nil && got != nil:
				t.Errorf("sharedCapacityInMb = %d, want nil", *got)
			case test.want != nil && got == nil:
				t.Errorf("sharedCapacityInMb = nil, want %d", *test.want)
			case test.want != nil && *got != *test.want:
				t.Errorf("sharedCapacityInMb = %d, want %d", *got, *test.want)
			}
		})
	}
}
