// Copyright (c) 2026, Oracle and/or its affiliates.
// Licensed under the Mozilla Public License v2.0

package metering_computation

import (
	"reflect"
	"strconv"
	"testing"
	"time"

	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	oci_common "github.com/oracle/oci-go-sdk/v65/common"
	oci_metering_computation "github.com/oracle/oci-go-sdk/v65/usageapi"
)

func TestMeteringComputationScheduledRunReportMetadata(t *testing.T) {
	start := &oci_common.SDKTime{Time: time.Date(2026, time.October, 1, 0, 0, 0, 0, time.UTC)}
	middle := &oci_common.SDKTime{Time: time.Date(2026, time.October, 2, 0, 0, 0, 0, time.UTC)}
	end := &oci_common.SDKTime{Time: time.Date(2026, time.October, 3, 0, 0, 0, 0, time.UTC)}
	metadata := []oci_metering_computation.ReportGenerationSummary{
		{TargetReportId: oci_common.String("test-report-1"), TimeRangeStart: start, TimeRangeEnd: middle},
		{TargetReportId: oci_common.String("test-report-2"), TimeRangeStart: middle, TimeRangeEnd: end},
	}
	wantMetadata := []interface{}{
		map[string]interface{}{
			"target_report_id": "test-report-1", "time_range_start": start.String(), "time_range_end": middle.String(),
		},
		map[string]interface{}{
			"target_report_id": "test-report-2", "time_range_start": middle.String(), "time_range_end": end.String(),
		},
	}
	tests := []struct {
		name     string
		metadata []oci_metering_computation.ReportGenerationSummary
		want     []interface{}
	}{
		{name: "nil", metadata: nil, want: []interface{}{}},
		{name: "empty", metadata: []oci_metering_computation.ReportGenerationSummary{}, want: []interface{}{}},
		{name: "one", metadata: metadata[:1], want: wantMetadata[:1]},
		{name: "multiple", metadata: metadata, want: wantMetadata},
	}

	// Only SDK response structs and Terraform state are used; no client or OCI calls are needed.
	for _, tt := range tests {
		t.Run(tt.name+"/singular", func(t *testing.T) {
			data := schema.TestResourceDataRaw(t, MeteringComputationScheduledRunDataSource().Schema, map[string]interface{}{
				"scheduled_run_id": "test-run-id",
			})
			crud := MeteringComputationScheduledRunDataSourceCrud{
				D: data,
				Res: &oci_metering_computation.GetScheduledRunResponse{
					ScheduledRun: oci_metering_computation.ScheduledRun{
						Id:             oci_common.String("test-run-id"),
						ReportMetadata: metadata,
					},
				},
			}
			if err := crud.SetData(); err != nil {
				t.Fatal(err)
			}
			if got := data.Get("report_metadata"); !reflect.DeepEqual(got, wantMetadata) {
				t.Fatalf("initial report_metadata = %#v; want %#v", got, wantMetadata)
			}

			// Reading a legacy/empty run must remove any metadata already stored in state.
			crud.Res.ReportMetadata = tt.metadata
			if err := crud.SetData(); err != nil {
				t.Fatal(err)
			}
			if got := data.Get("report_metadata"); !reflect.DeepEqual(got, tt.want) {
				t.Errorf("report_metadata = %#v; want %#v", got, tt.want)
			}
			if got, want := data.State().Attributes["report_metadata.#"], strconv.Itoa(len(tt.metadata)); got != want {
				t.Errorf("report_metadata count = %q; want %q", got, want)
			}
		})

		t.Run(tt.name+"/list", func(t *testing.T) {
			data := schema.TestResourceDataRaw(t, MeteringComputationScheduledRunsDataSource().Schema, map[string]interface{}{
				"schedule_id": "test-schedule-id",
			})
			crud := MeteringComputationScheduledRunsDataSourceCrud{
				D: data,
				Res: &oci_metering_computation.ListScheduledRunsResponse{
					ScheduledRunCollection: oci_metering_computation.ScheduledRunCollection{
						Items: []oci_metering_computation.ScheduledRunSummary{{
							Id:             oci_common.String("test-run-id"),
							ReportMetadata: metadata,
						}},
					},
				},
			}
			if err := crud.SetData(); err != nil {
				t.Fatal(err)
			}
			const metadataKey = "scheduled_run_collection.0.items.0.report_metadata"
			if got := data.Get(metadataKey); !reflect.DeepEqual(got, wantMetadata) {
				t.Fatalf("initial report_metadata = %#v; want %#v", got, wantMetadata)
			}

			// This also exercises ScheduledRunSummaryToMap and nested list-state replacement.
			crud.Res.Items[0].ReportMetadata = tt.metadata
			if err := crud.SetData(); err != nil {
				t.Fatal(err)
			}
			if got := data.Get(metadataKey); !reflect.DeepEqual(got, tt.want) {
				t.Errorf("report_metadata = %#v; want %#v", got, tt.want)
			}
			if got, want := data.State().Attributes[metadataKey+".#"], strconv.Itoa(len(tt.metadata)); got != want {
				t.Errorf("report_metadata count = %q; want %q", got, want)
			}
		})
	}
}
