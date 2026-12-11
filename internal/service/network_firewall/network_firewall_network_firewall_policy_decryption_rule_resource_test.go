// Copyright (c) 2026, Oracle and/or its affiliates. All rights reserved.
// Licensed under the Mozilla Public License v2.0

package network_firewall

import (
	"encoding/json"
	"reflect"
	"strings"
	"testing"

	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	"github.com/hashicorp/terraform-plugin-sdk/v2/terraform"
	"github.com/oracle/terraform-provider-oci/internal/tfresource"
)

func TestUnitDecryptionRuleAurlCriteriaClearing(t *testing.T) {
	for _, field := range []string{"predefined_url_category", "url", "services"} {
		for _, values := range [][]interface{}{nil, {}, {"first"}, {"first", "second"}} {
			t.Run(field+"/"+urlFilteringProfileRegressionJSON(t, values), func(t *testing.T) {
				r := NetworkFirewallNetworkFirewallPolicyDecryptionRuleResource()
				before := map[string]interface{}{
					"name": "rule", "network_firewall_policy_id": "policy-id", "action": "NO_DECRYPT",
					"condition": []interface{}{map[string]interface{}{field: []interface{}{"old"}}},
				}
				old := schema.TestResourceDataRaw(t, r.Schema, before)
				old.SetId("networkFirewallPolicies/policy-id/decryptionRules/rule")
				before["condition"] = []interface{}{map[string]interface{}{field: values}}
				expected := values
				if values == nil {
					// Optional+Computed preserves the refreshed value when the field is omitted.
					before["condition"] = []interface{}{map[string]interface{}{}}
					expected = []interface{}{"old"}
				}
				diff, err := r.Diff(urlFilteringProfileRegressionContext(t), old.State(), terraform.NewResourceConfigRaw(before), nil)
				if err != nil {
					t.Fatal(err)
				}
				d, err := schema.InternalMap(r.Schema).Data(old.State(), diff)
				if err != nil {
					t.Fatal(err)
				}
				crud := NetworkFirewallNetworkFirewallPolicyDecryptionRuleResourceCrud{BaseCrud: tfresource.BaseCrud{D: d}}
				criteria, err := crud.mapToDecryptionRuleMatchCriteria("condition.0.%s")
				if err != nil {
					t.Fatal(err)
				}
				encoded, err := json.Marshal(criteria)
				if err != nil {
					t.Fatal(err)
				}
				var body map[string]interface{}
				if err := json.Unmarshal(encoded, &body); err != nil {
					t.Fatal(err)
				}
				key := field
				if field == "predefined_url_category" {
					key = "predefinedUrlCategory"
				}
				got, exists := body[key]
				if !exists {
					t.Fatalf("criterion %q omitted from request: %s", key, encoded)
				}
				if len(expected) == 0 {
					if got != nil {
						t.Fatalf("empty criterion must be JSON null, got %s", encoded)
					}
				} else if !reflect.DeepEqual(got, expected) {
					t.Fatalf("criterion = %#v, want %#v", got, expected)
				}
				mapped := DecryptionRuleMatchCriteriaToMap(&criteria)
				if err := d.Set("condition", []interface{}{mapped}); err != nil {
					t.Fatal(err)
				}
				next, err := r.Diff(urlFilteringProfileRegressionContext(t), d.State(), terraform.NewResourceConfigRaw(before), nil)
				if err != nil {
					t.Fatal(err)
				}
				if next != nil {
					for key := range next.Attributes {
						if strings.HasPrefix(key, "condition.") {
							t.Fatalf("criterion refresh planned drift: %#v", next.Attributes)
						}
					}
				}
			})
		}
	}
}
