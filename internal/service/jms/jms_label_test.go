// Copyright (c) 2017, 2026, Oracle and/or its affiliates. All rights reserved.
// Licensed under the Mozilla Public License v2.0

package jms

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	"github.com/oracle/oci-go-sdk/v65/common"
	oci_jms "github.com/oracle/oci-go-sdk/v65/jms"
)

// Check the provider and SDK together: omitted rules represent a manual label,
// while configured rules must survive both create and update requests.
func TestFleetLabelOptionalRulesRequests(t *testing.T) {
	for _, withRules := range []bool{false, true} {
		name := "manual"
		if withRules {
			name = "rule based"
		}
		t.Run(name, func(t *testing.T) {
			requests := 0
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				requests++
				if r.Method != http.MethodPost && r.Method != http.MethodPut {
					t.Errorf("unexpected method: %s", r.Method)
				}
				var body oci_jms.CreateLabelDetails
				if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
					t.Error(err)
				}
				if body.DisplayName == nil || *body.DisplayName != "Production" {
					t.Errorf("unexpected display name: %v", body.DisplayName)
				}
				if body.Description != nil && *body.Description == "" {
					t.Error("an omitted description must not be sent as blank")
				}
				if withRules {
					if len(body.RuleSets) != 1 || len(body.RuleSets[0].Rules) != 1 || body.RuleSets[0].Rules[0].Value == nil || *body.RuleSets[0].Rules[0].Value != "production*" {
						t.Errorf("configured rules were not preserved: %#v", body.RuleSets)
					}
				} else if len(body.RuleSets) != 0 {
					t.Errorf("manual label received rules: %#v", body.RuleSets)
				}
				w.Header().Set("Content-Type", "application/json")
				if err := json.NewEncoder(w).Encode(map[string]interface{}{"labelKey": "label-key", "displayName": "Production", "ruleSets": body.RuleSets}); err != nil {
					t.Error(err)
				}
			}))
			defer server.Close()
			base := common.DefaultBaseClientWithSigner(analysisResultsTestSigner{})
			base.Host, base.BasePath, base.HTTPClient = server.URL, "/20210610", server.Client()
			attributes := map[string]interface{}{"fleet_id": "fleet-id", "display_name": "Production"}
			if withRules {
				attributes["rule_sets"] = []interface{}{map[string]interface{}{"rules": []interface{}{map[string]interface{}{"attribute": "NAME", "operator": "GLOB", "value": "production*"}}}}
			}
			d := schema.TestResourceDataRaw(t, JmsFleetLabelResource().Schema, attributes)
			crud := &JmsFleetLabelResourceCrud{Client: &oci_jms.JavaManagementServiceClient{BaseClient: base}}
			crud.D = d
			if err := crud.CreateWithContext(context.Background()); err != nil {
				t.Fatal(err)
			}
			if err := crud.SetData(); err != nil {
				t.Fatal(err)
			}
			if err := crud.UpdateWithContext(context.Background()); err != nil {
				t.Fatal(err)
			}
			if requests != 2 {
				t.Errorf("got %d requests, want create and update", requests)
			}
		})
	}
}

func TestFleetLabelIDUsesCreateResponse(t *testing.T) {
	d := schema.TestResourceDataRaw(t, JmsFleetLabelResource().Schema, map[string]interface{}{
		"fleet_id": "fleet-id",
	})
	key := "application/production"
	crud := &JmsFleetLabelResourceCrud{
		Res: &oci_jms.Label{LabelKey: &key},
	}
	crud.D = d

	want := GetFleetLabelCompositeId("fleet-id", key)
	if got := crud.ID(); got != want {
		t.Fatalf("ID() = %q, want %q", got, want)
	}
}

func TestFleetLabelCompositeIDRoundTrip(t *testing.T) {
	fleetID, labelKey := "fleet/with spaces", "key/with spaces"
	gotFleetID, gotLabelKey, err := parseFleetLabelCompositeId(GetFleetLabelCompositeId(fleetID, labelKey))
	if err != nil {
		t.Fatal(err)
	}
	if gotFleetID != fleetID || gotLabelKey != labelKey {
		t.Fatalf("round trip = (%q, %q), want (%q, %q)", gotFleetID, gotLabelKey, fleetID, labelKey)
	}
}

func TestFleetLabelsDataSourceFiltersByLabelKey(t *testing.T) {
	d := schema.TestResourceDataRaw(t, JmsFleetLabelsDataSource().Schema, map[string]interface{}{
		"fleet_id": "fleet-id",
		"filter": []interface{}{map[string]interface{}{
			"name":   "label_key",
			"values": []interface{}{"wanted"},
		}},
	})
	wanted, other := "wanted", "other"
	wantedName, otherName := "Production", "Development"
	crud := &JmsFleetLabelsDataSourceCrud{
		D: d,
		Res: &oci_jms.ListLabelsResponse{LabelCollection: oci_jms.LabelCollection{
			Items: []oci_jms.LabelSummary{
				{LabelKey: &wanted, DisplayName: &wantedName},
				{LabelKey: &other, DisplayName: &otherName},
			},
		}},
	}
	if err := crud.SetData(); err != nil {
		t.Fatal(err)
	}
	if got := d.Get("label_collection.0.items.#"); got != 1 {
		t.Fatalf("item count = %#v, want 1", got)
	}
	if got := d.Get("label_collection.0.items.0.label_key"); got != wanted {
		t.Fatalf("label key = %#v, want %q", got, wanted)
	}
}
