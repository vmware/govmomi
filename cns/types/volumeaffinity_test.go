// © Broadcom. All Rights Reserved.
// The term "Broadcom" refers to Broadcom Inc. and/or its subsidiaries.
// SPDX-License-Identifier: Apache-2.0

package types

import (
	"reflect"
	"strings"
	"testing"

	"github.com/vmware/govmomi/vim25/types"
	"github.com/vmware/govmomi/vim25/xml"
)

// TestCnsVolumeMetadataAffinity verifies that CnsVolumeMetadata.Affinity serializes only the parts that
// are set, so an update that carries no affinity leaves the affinity CNS already holds untouched, and that
// the serialized form decodes back to the same value.
func TestCnsVolumeMetadataAffinity(t *testing.T) {
	host := types.ManagedObjectReference{Type: "HostSystem", Value: "host-42"}

	tests := []struct {
		name       string
		affinity   *CnsVolumeAffinity
		wantAffin  bool
		wantZones  []string
		wantHostID string
	}{
		{
			name:       "zones and host",
			affinity:   &CnsVolumeAffinity{Zones: []string{"zone-a", "zone-b"}, Host: &host},
			wantAffin:  true,
			wantZones:  []string{"zone-a", "zone-b"},
			wantHostID: "host-42",
		},
		{
			name:      "zones only",
			affinity:  &CnsVolumeAffinity{Zones: []string{"zone-a"}},
			wantAffin: true,
			wantZones: []string{"zone-a"},
		},
		{
			name:       "host only",
			affinity:   &CnsVolumeAffinity{Host: &host},
			wantAffin:  true,
			wantHostID: "host-42",
		},
		{
			name:     "no affinity",
			affinity: nil,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			in := CnsVolumeMetadata{
				ContainerCluster:      CnsContainerCluster{ClusterId: "cluster-1"},
				ContainerClusterArray: []CnsContainerCluster{{ClusterId: "cluster-1"}},
				Affinity:              tt.affinity,
			}

			b, err := xml.Marshal(in)
			if err != nil {
				t.Fatalf("marshal: %v", err)
			}
			out := string(b)

			if got := strings.Contains(out, "<affinity>"); got != tt.wantAffin {
				t.Errorf("affinity element present = %v, want %v in:\n%s", got, tt.wantAffin, out)
			}
			if got := strings.Contains(out, "<zones>"); got != (len(tt.wantZones) != 0) {
				t.Errorf("zones element present = %v, want %v in:\n%s", got, len(tt.wantZones) != 0, out)
			}
			for _, z := range tt.wantZones {
				if !strings.Contains(out, "<zones>"+z+"</zones>") {
					t.Errorf("expected zone %q in:\n%s", z, out)
				}
			}
			if got := strings.Contains(out, "<host"); got != (tt.wantHostID != "") {
				t.Errorf("host element present = %v, want %v in:\n%s", got, tt.wantHostID != "", out)
			}
			if tt.wantHostID != "" {
				wantHost := `<host type="HostSystem">` + tt.wantHostID + `</host>`
				if !strings.Contains(out, wantHost) {
					t.Errorf("expected %s in:\n%s", wantHost, out)
				}
			}
			// The affinity is the last property on the wire, after containerClusterArray, the property
			// that precedes it in the API definition.
			if tt.wantAffin {
				clusterArray := strings.LastIndex(out, "</containerClusterArray>")
				affinity := strings.Index(out, "<affinity>")
				if clusterArray < 0 || affinity < clusterArray {
					t.Errorf("expected affinity after containerClusterArray in:\n%s", out)
				}
				if !strings.HasSuffix(out, "</affinity></CnsVolumeMetadata>") {
					t.Errorf("expected affinity to be the last property in:\n%s", out)
				}
			}

			dec := xml.NewDecoder(strings.NewReader(out))
			dec.TypeFunc = types.TypeFunc()
			var back CnsVolumeMetadata
			if err := dec.Decode(&back); err != nil {
				t.Fatalf("decode: %v", err)
			}
			if !reflect.DeepEqual(in.Affinity, back.Affinity) {
				t.Errorf("round trip mismatch: got %+v, want %+v", back.Affinity, in.Affinity)
			}
		})
	}
}

// TestCnsVolumeAffinityEmptyZonesNotSent verifies that an empty, non-nil Zones is not sent, the same as a nil
// Zones, so it cannot be used to clear the zones CNS holds for a volume.
func TestCnsVolumeAffinityEmptyZonesNotSent(t *testing.T) {
	host := types.ManagedObjectReference{Type: "HostSystem", Value: "host-42"}

	tests := []struct {
		name     string
		affinity *CnsVolumeAffinity
		wantHost bool
	}{
		{name: "empty zones", affinity: &CnsVolumeAffinity{Zones: []string{}}},
		{name: "empty zones and host", affinity: &CnsVolumeAffinity{Zones: []string{}, Host: &host}, wantHost: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			in := CnsVolumeMetadata{
				ContainerCluster: CnsContainerCluster{ClusterId: "cluster-1"},
				Affinity:         tt.affinity,
			}

			b, err := xml.Marshal(in)
			if err != nil {
				t.Fatalf("marshal: %v", err)
			}
			out := string(b)

			if strings.Contains(out, "<zones") {
				t.Errorf("expected no zones element for an empty Zones in:\n%s", out)
			}
			if got := strings.Contains(out, "<host"); got != tt.wantHost {
				t.Errorf("host element present = %v, want %v in:\n%s", got, tt.wantHost, out)
			}

			dec := xml.NewDecoder(strings.NewReader(out))
			dec.TypeFunc = types.TypeFunc()
			var back CnsVolumeMetadata
			if err := dec.Decode(&back); err != nil {
				t.Fatalf("decode: %v", err)
			}
			if back.Affinity == nil {
				t.Fatalf("expected the affinity element to decode, got nil from:\n%s", out)
			}
			if back.Affinity.Zones != nil {
				t.Errorf("zones = %#v after decoding, want nil", back.Affinity.Zones)
			}
		})
	}
}
