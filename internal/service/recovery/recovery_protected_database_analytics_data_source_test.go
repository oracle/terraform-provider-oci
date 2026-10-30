// Copyright (c) 2026, Oracle and/or its affiliates. All rights reserved.
// Licensed under the Mozilla Public License v2.0

package recovery

import (
	"encoding/json"
	"reflect"
	"testing"

	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"

	oci_recovery "github.com/oracle/oci-go-sdk/v65/recovery"
)

func TestProtectedDatabaseAnalyticsMetadataFromSDK(t *testing.T) {
	for _, tc := range []struct {
		name            string
		payload         string
		want            map[string]interface{}
		wantDecodeError bool
	}{
		{"policy", `{"metadata":{"displayName":"Silver","retentionDays":35,"isPredefinedPolicy":true}}`, map[string]interface{}{"display_name": "Silver", "retention_days": 35, "is_predefined_policy": true}, false},
		{"zero values", `{"metadata":{"displayName":"","retentionDays":0,"isPredefinedPolicy":false}}`, map[string]interface{}{"display_name": "", "retention_days": 0, "is_predefined_policy": false}, false},
		{"absent", `{}`, nil, false},
		{"null", `{"metadata":null}`, nil, false},
		{"unknown fields", `{"metadata":{"futureField":"value"}}`, map[string]interface{}{}, false},
		{"unexpected shape", `{"metadata":"value"}`, nil, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var aggregation oci_recovery.ProtectedDatabaseAggregation
			err := json.Unmarshal([]byte(tc.payload), &aggregation)
			if tc.wantDecodeError {
				if typeErr, ok := err.(*json.UnmarshalTypeError); !ok || typeErr.Field != "metadata" {
					t.Fatalf("expected metadata unmarshal type error, got %v", err)
				}
				return
			}
			if err != nil {
				t.Fatal(err)
			}
			if tc.want == nil {
				if aggregation.Metadata != nil {
					t.Fatalf("expected nil SDK metadata, got %#v", aggregation.Metadata)
				}
				if _, exists := ProtectedDatabaseAggregationToMap(aggregation)["metadata"]; exists {
					t.Fatal("absent or null metadata must be omitted from the aggregation map")
				}
				return
			}
			if got := ProtectedDatabaseAnalyticsMetadataToMap(aggregation.Metadata); !reflect.DeepEqual(got, tc.want) {
				t.Fatalf("metadata = %#v, want %#v", got, tc.want)
			}
		})
	}
}

func TestProtectedDatabaseAnalyticsCollectionFromSDK(t *testing.T) {
	for _, tc := range []struct {
		name    string
		payload string
		count   int
	}{
		{"empty", `{"items":[]}`, 0},
		{"multiple health groups", `{"items":[{"metricName":"COUNT","value":2,"dimensions":{"health":"PROTECTED"}},{"metricName":"COUNT","value":1,"dimensions":{"health":"WARNING"}}]}`, 2},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var collection oci_recovery.ProtectedDatabaseAnalyticsCollection
			if err := json.Unmarshal([]byte(tc.payload), &collection); err != nil {
				t.Fatal(err)
			}
			d := schema.TestResourceDataRaw(t, RecoveryProtectedDatabaseAnalyticsDataSource().Schema, map[string]interface{}{})
			crud := RecoveryProtectedDatabaseAnalyticsDataSourceCrud{D: d, Res: &oci_recovery.SummarizeProtectedDatabaseAnalyticsResponse{ProtectedDatabaseAnalyticsCollection: collection}}
			if err := crud.SetData(); err != nil {
				t.Fatal(err)
			}
			collections := d.Get("protected_database_analytics_collection").([]interface{})
			if len(collections) != 1 {
				t.Fatalf("collection count = %d, want 1", len(collections))
			}
			items := collections[0].(map[string]interface{})["items"].([]interface{})
			if len(items) != tc.count {
				t.Fatalf("item count = %d, want %d", len(items), tc.count)
			}
			for i, item := range items {
				got := item.(map[string]interface{})
				if got["metric_name"] != "COUNT" || got["value"] != float64(*collection.Items[i].Value) {
					t.Fatalf("unexpected aggregation: %#v", got)
				}
			}
		})
	}
}
