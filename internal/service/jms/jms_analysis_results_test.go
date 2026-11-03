// Copyright (c) 2017, 2026, Oracle and/or its affiliates. All rights reserved.
// Licensed under the Mozilla Public License v2.0

package jms

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"net/url"
	"testing"

	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	"github.com/oracle/oci-go-sdk/v65/common"
	oci_jms "github.com/oracle/oci-go-sdk/v65/jms"
)

type analysisResultsTestSigner struct{}

func (analysisResultsTestSigner) Sign(*http.Request) error { return nil }

type analysisResultsTestCrud interface {
	GetWithContext(context.Context) error
	SetData() error
}

// Exercise provider request construction through the SDK's HTTP transport,
// including the second page, rather than just checking the configured attribute.
func TestAnalysisResultsWorkRequestFilter(t *testing.T) {
	for _, analysis := range []struct {
		name, path, collection string
		resource               func() *schema.Resource
		crud                   func(*schema.ResourceData, *oci_jms.JavaManagementServiceClient) analysisResultsTestCrud
	}{
		{
			name: "crypto", path: "cryptoAnalysisResults", collection: "crypto_analysis_result_collection",
			resource: JmsFleetCryptoAnalysisResultsDataSource,
			crud: func(d *schema.ResourceData, client *oci_jms.JavaManagementServiceClient) analysisResultsTestCrud {
				return &JmsFleetCryptoAnalysisResultsDataSourceCrud{D: d, Client: client}
			},
		},
		{
			name: "java migration", path: "javaMigrationAnalysisResults", collection: "java_migration_analysis_result_collection",
			resource: JmsFleetJavaMigrationAnalysisResultsDataSource,
			crud: func(d *schema.ResourceData, client *oci_jms.JavaManagementServiceClient) analysisResultsTestCrud {
				return &JmsFleetJavaMigrationAnalysisResultsDataSourceCrud{D: d, Client: client}
			},
		},
		{
			name: "performance tuning", path: "performanceTuningAnalysisResults", collection: "performance_tuning_analysis_result_collection",
			resource: JmsFleetPerformanceTuningAnalysisResultsDataSource,
			crud: func(d *schema.ResourceData, client *oci_jms.JavaManagementServiceClient) analysisResultsTestCrud {
				return &JmsFleetPerformanceTuningAnalysisResultsDataSourceCrud{D: d, Client: client}
			},
		},
	} {
		t.Run(analysis.name, func(t *testing.T) {
			for _, filter := range []struct{ name, value string }{
				{name: "configured", value: "work-request-id"},
				{name: "omitted"},
			} {
				t.Run(filter.name, func(t *testing.T) {
					queries := make(chan url.Values, 2)
					server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
						if r.Method != http.MethodGet || r.URL.Path != "/20210610/fleets/fleet-id/"+analysis.path {
							t.Errorf("unexpected request: %s %s", r.Method, r.URL.Path)
						}
						queries <- r.URL.Query()
						w.Header().Set("Content-Type", "application/json")
						id := "result-1"
						if r.URL.Query().Get("page") == "" {
							w.Header().Set("opc-next-page", "second-page")
						} else {
							id = "result-2"
						}
						if err := json.NewEncoder(w).Encode(map[string]interface{}{
							"items": []map[string]interface{}{{"id": id, "workRequestId": "work-request-id"}},
						}); err != nil {
							t.Error(err)
						}
					}))
					defer server.Close()
					base := common.DefaultBaseClientWithSigner(analysisResultsTestSigner{})
					base.Host, base.BasePath = server.URL, "/20210610"
					base.HTTPClient = server.Client()
					client := &oci_jms.JavaManagementServiceClient{BaseClient: base}
					attributes := map[string]interface{}{"fleet_id": "fleet-id"}
					if filter.value != "" {
						attributes["work_request_id"] = filter.value
					}
					d := schema.TestResourceDataRaw(t, analysis.resource().Schema, attributes)
					crud := analysis.crud(d, client)
					if err := crud.GetWithContext(context.Background()); err != nil {
						t.Fatal(err)
					}
					if len(queries) != 2 {
						t.Fatalf("got %d requests, want both pages", len(queries))
					}
					for _, page := range []string{"", "second-page"} {
						query := <-queries
						if got := query.Get("workRequestId"); got != filter.value {
							t.Errorf("workRequestId on page %q = %q, want %q", page, got, filter.value)
						}
						if _, exists := query["workRequestId"]; filter.value == "" && exists {
							t.Error("unset work request filter was sent")
						}
						if got := query.Get("page"); got != page {
							t.Errorf("page = %q, want %q", got, page)
						}
					}
					if err := crud.SetData(); err != nil {
						t.Fatal(err)
					}
					if got := d.Get(analysis.collection + ".0.items.#"); got != 2 {
						t.Fatalf("result count = %#v, want 2", got)
					}
					for index, id := range map[string]string{"0": "result-1", "1": "result-2"} {
						prefix := analysis.collection + ".0.items." + index + "."
						if got := d.Get(prefix + "id"); got != id {
							t.Errorf("result ID = %#v, want %q", got, id)
						}
						if got := d.Get(prefix + "work_request_id"); got != "work-request-id" {
							t.Errorf("result work request ID = %#v", got)
						}
					}
				})
			}
		})
	}
}
