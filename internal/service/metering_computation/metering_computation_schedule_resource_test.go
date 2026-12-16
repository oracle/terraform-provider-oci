// Copyright (c) 2026, Oracle and/or its affiliates.
// Licensed under the Mozilla Public License v2.0

package metering_computation

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	oci_common "github.com/oracle/oci-go-sdk/v65/common"
	oci_metering_computation "github.com/oracle/oci-go-sdk/v65/usageapi"

	"github.com/oracle/terraform-provider-oci/internal/tfresource"
)

func TestMeteringComputationScheduleResourceSchema(t *testing.T) {
	resource := MeteringComputationScheduleResource()
	if err := resource.InternalValidate(nil, true); err != nil {
		t.Fatalf("resource schema is invalid: %v", err)
	}
	for _, name := range []string{"invoice_id", "report_type", "output_options", "time_schedule_ended", "query_properties"} {
		field, ok := resource.Schema[name]
		if !ok || !field.Optional || field.Required {
			t.Fatalf("%s must be present and optional", name)
		}
	}
	if !resource.Schema["invoice_id"].ForceNew {
		t.Error("invoice_id must require replacement because the update model has no invoiceId")
	}
	if resource.Schema["time_schedule_ended"].ForceNew {
		t.Error("time_schedule_ended must remain updatable")
	}
	if resource.Schema["time_schedule_ended"].DiffSuppressFunc == nil {
		t.Error("time_schedule_ended must suppress equivalent timestamp representations")
	}
}

func TestMeteringComputationScheduleCsvOptionsRoundTrip(t *testing.T) {
	for _, split := range []bool{false, true} {
		t.Run(fmt.Sprintf("split_%t", split), func(t *testing.T) {
			options := map[string]interface{}{
				"csv": []interface{}{map[string]interface{}{
					"row_count": 1000, "should_split_files": split,
				}},
			}
			data := schema.TestResourceDataRaw(t, MeteringComputationScheduleResource().Schema, map[string]interface{}{
				"output_options": []interface{}{options},
			})
			crud := MeteringComputationScheduleResourceCrud{BaseCrud: tfresource.BaseCrud{D: data}}
			got, err := crud.mapToOutputOptions("output_options.0.%s")
			if err != nil {
				t.Fatal(err)
			}
			if got.Csv == nil || got.Csv.ShouldSplitFiles == nil || *got.Csv.ShouldSplitFiles != split {
				t.Fatalf("explicit should_split_files=%t was not preserved: %#v", split, got.Csv)
			}
			if got.Csv.RowCount == nil || *got.Csv.RowCount != 1000 {
				t.Fatalf("row_count was not preserved: %#v", got.Csv.RowCount)
			}
			if roundTrip := OutputOptionsToMap(&got); !reflect.DeepEqual(roundTrip, options) {
				t.Fatalf("round trip = %#v; want %#v", roundTrip, options)
			}
		})
	}
}

func TestMeteringComputationScheduleSetDataInvoiceFields(t *testing.T) {
	invoiceID := "ocid1.ocs-billing-invoice.oc1..testinvoice"
	ended := time.Date(2027, time.October, 22, 12, 30, 0, 0, time.UTC)
	data := schema.TestResourceDataRaw(t, MeteringComputationScheduleResource().Schema, map[string]interface{}{})
	crud := MeteringComputationScheduleResourceCrud{
		BaseCrud: tfresource.BaseCrud{D: data},
		Res: &oci_metering_computation.Schedule{
			InvoiceId:           &invoiceID,
			ReportType:          oci_metering_computation.ScheduleReportTypeInvoiceReconciliation,
			ScheduleRecurrences: oci_common.String("ONETIME"),
			OutputFileFormat:    oci_metering_computation.ScheduleOutputFileFormatParquet,
			TimeScheduleEnded:   &oci_common.SDKTime{Time: ended},
		},
	}
	if err := crud.SetData(); err != nil {
		t.Fatal(err)
	}
	for name, want := range map[string]string{
		"invoice_id":           invoiceID,
		"report_type":          "INVOICE_RECONCILIATION",
		"schedule_recurrences": "ONETIME",
		"output_file_format":   "PARQUET",
		"time_schedule_ended":  ended.Format(time.RFC3339Nano),
	} {
		if got := data.Get(name); got != want {
			t.Errorf("%s = %v; want %s", name, got, want)
		}
	}
	if got := data.Get("query_properties").([]interface{}); len(got) != 0 {
		t.Errorf("invoice schedule must not acquire query_properties: %#v", got)
	}
}

func TestMeteringComputationScheduleCreateRequestShapes(t *testing.T) {
	invoiceID := "ocid1.ocs-billing-invoice.oc1..testinvoice"
	tests := []struct {
		name       string
		reportType string
		recurrence string
		invoiceID  string
		query      bool
	}{
		{"one_time_invoice", "INVOICE_RECONCILIATION", "ONETIME", invoiceID, false},
		{"every_invoice", "INVOICE_RECONCILIATION", "EVERY_INVOICE", "", false},
		{"cost_analysis_inline_query", "COST_ANALYSIS", "DAILY", "", true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			raw := map[string]interface{}{
				"compartment_id":       "ocid1.tenancy.oc1..testtenancy",
				"name":                 "test-schedule",
				"report_type":          tt.reportType,
				"schedule_recurrences": tt.recurrence,
				"time_scheduled":       "2026-10-22T00:00:00Z",
				"time_schedule_ended":  "2027-10-22T00:00:00Z",
				"output_file_format":   "PARQUET",
				"result_location": []interface{}{map[string]interface{}{
					"location_type": "OBJECT_STORAGE", "bucket": "test-bucket",
					"namespace": "test-namespace", "region": "us-ashburn-1",
				}},
			}
			if tt.invoiceID != "" {
				raw["invoice_id"] = tt.invoiceID
			}
			if tt.query {
				raw["query_properties"] = []interface{}{map[string]interface{}{
					"granularity": "DAILY",
					"date_range": []interface{}{map[string]interface{}{
						"date_range_type": "DYNAMIC", "dynamic_date_range_type": "LAST_7_DAYS",
					}},
				}}
			}
			data := schema.TestResourceDataRaw(t, MeteringComputationScheduleResource().Schema, raw)
			client := &oci_metering_computation.UsageapiClient{BaseClient: oci_common.DefaultBaseClientWithSigner(scheduleTestSigner{})}
			client.Host = "https://usageapi.invalid"
			client.BasePath = "/20200107"
			var fields map[string]interface{}
			calls := 0
			// The SDK transport is entirely in memory; no credentials or OCI endpoints are used.
			client.HTTPClient = scheduleTestTransport(func(request *http.Request) (*http.Response, error) {
				calls++
				if request.Method != http.MethodPost || request.URL.Path != "/20200107/schedules" {
					return nil, fmt.Errorf("unexpected request: %s %s", request.Method, request.URL.Path)
				}
				if err := json.NewDecoder(request.Body).Decode(&fields); err != nil {
					return nil, err
				}
				return &http.Response{
					StatusCode: http.StatusOK,
					Header:     http.Header{"Content-Type": []string{"application/json"}},
					Body:       io.NopCloser(strings.NewReader(`{"id":"test-schedule-id","lifecycleState":"ACTIVE"}`)),
					Request:    request,
				}, nil
			})
			crud := MeteringComputationScheduleResourceCrud{BaseCrud: tfresource.BaseCrud{D: data}, Client: client}
			if err := crud.Create(); err != nil {
				t.Fatal(err)
			}
			if calls != 1 {
				t.Fatalf("SDK calls = %d; want 1", calls)
			}
			for key, want := range map[string]string{
				"reportType": tt.reportType, "scheduleRecurrences": tt.recurrence, "outputFileFormat": "PARQUET",
			} {
				if got := fields[key]; got != want {
					t.Errorf("%s = %v; want %s", key, got, want)
				}
			}
			// Unset optional SDK fields may be encoded as JSON null rather than omitted.
			if tt.invoiceID == "" {
				if fields["invoiceId"] != nil {
					t.Errorf("unexpected invoiceId: %v", fields["invoiceId"])
				}
			} else if fields["invoiceId"] != tt.invoiceID {
				t.Errorf("invoiceId = %v; want %s", fields["invoiceId"], tt.invoiceID)
			}
			if fields["savedReportId"] != nil {
				t.Errorf("unexpected savedReportId: %v", fields["savedReportId"])
			}
			if tt.query {
				query, ok := fields["queryProperties"].(map[string]interface{})
				if !ok || query["granularity"] != "DAILY" {
					t.Errorf("inline query not preserved: %#v", fields["queryProperties"])
				}
			} else if fields["queryProperties"] != nil {
				t.Errorf("invoice request must not send queryProperties: %#v", fields["queryProperties"])
			}
			end, ok := fields["timeScheduleEnded"].(string)
			if !ok {
				t.Fatalf("timeScheduleEnded missing: %#v", fields["timeScheduleEnded"])
			}
			parsed, err := time.Parse(time.RFC3339, end)
			if err != nil || !parsed.Equal(time.Date(2027, time.October, 22, 0, 0, 0, 0, time.UTC)) {
				t.Errorf("unexpected timeScheduleEnded %q: %v", end, err)
			}
		})
	}
}

type scheduleTestTransport func(*http.Request) (*http.Response, error)

func (transport scheduleTestTransport) Do(request *http.Request) (*http.Response, error) {
	return transport(request)
}

type scheduleTestSigner struct{}

func (scheduleTestSigner) Sign(*http.Request) error { return nil }
