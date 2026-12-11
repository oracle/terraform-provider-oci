// Copyright (c) 2026, Oracle and/or its affiliates. All rights reserved.
// Licensed under the Mozilla Public License v2.0

package network_firewall

import (
	"net/http"
	"reflect"
	"strings"
	"testing"

	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	"github.com/hashicorp/terraform-plugin-sdk/v2/terraform"
	"github.com/oracle/terraform-provider-oci/internal/tfresource"
)

func TestUnitSecurityRuleAurlProfileUpdates(t *testing.T) {
	for _, operation := range []string{"attach", "swap", "clear", "omit"} {
		t.Run(operation, func(t *testing.T) {
			r := NetworkFirewallNetworkFirewallPolicySecurityRuleResource()
			field := r.Schema["inspection_profiles"]
			if field.ConfigMode != schema.SchemaConfigModeAttr || field.MinItems != 0 || field.MaxItems != 1 {
				t.Fatalf("inspection_profiles must accept an explicit empty attribute and at most one profile: %#v", field)
			}
			before := map[string]interface{}{
				"name": "rule", "network_firewall_policy_id": "policy-id", "action": "ALLOW",
				"condition": []interface{}{map[string]interface{}{}},
			}
			if operation != "attach" {
				before["inspection_profiles"] = []interface{}{map[string]interface{}{"url_filtering_profile_name": "old-profile"}}
			}
			old := schema.TestResourceDataRaw(t, r.Schema, before)
			old.SetId("networkFirewallPolicies/policy-id/securityRules/rule")
			after := map[string]interface{}{}
			for key, value := range before {
				after[key] = value
			}
			want := interface{}(map[string]interface{}{"urlFilteringProfileName": "new-profile"})
			after["inspection_profiles"] = []interface{}{map[string]interface{}{"url_filtering_profile_name": "new-profile"}}
			switch operation {
			case "clear":
				after["inspection_profiles"] = []interface{}{}
				want = nil
			case "omit":
				delete(after, "inspection_profiles")
				want = map[string]interface{}{"urlFilteringProfileName": "old-profile"}
			}
			after["description"] = "updated description"
			diff, err := r.Diff(urlFilteringProfileRegressionContext(t), old.State(), terraform.NewResourceConfigRaw(after), nil)
			if err != nil {
				t.Fatal(err)
			}
			d, err := schema.InternalMap(r.Schema).Data(old.State(), diff)
			if err != nil {
				t.Fatal(err)
			}
			calls := 0
			crud := NetworkFirewallNetworkFirewallPolicySecurityRuleResourceCrud{
				BaseCrud: tfresource.BaseCrud{D: d},
				Client: urlFilteringProfileTestClient(func(req *http.Request) (*http.Response, error) {
					calls++
					body := urlFilteringProfileRegressionDecode(t, req)
					if got := body["inspectionProfiles"]; !reflect.DeepEqual(got, want) {
						t.Errorf("inspectionProfiles = %#v, want %#v (body=%#v)", got, want, body)
					}
					body["name"] = "rule"
					body["parentResourceId"] = "policy-id"
					return urlFilteringProfileTestResponse(req, http.StatusOK, urlFilteringProfileRegressionJSON(t, body)), nil
				}),
			}
			if err := crud.Update(); err != nil {
				t.Fatal(err)
			}
			if calls != 1 {
				t.Fatalf("SDK calls=%d, want 1", calls)
			}
			if err := crud.SetData(); err != nil {
				t.Fatal(err)
			}
			next, err := r.Diff(urlFilteringProfileRegressionContext(t), d.State(), terraform.NewResourceConfigRaw(after), nil)
			if err != nil {
				t.Fatal(err)
			}
			if next != nil {
				for key := range next.Attributes {
					if strings.HasPrefix(key, "inspection_profiles.") {
						t.Fatalf("profile refresh planned drift: %#v", next.Attributes)
					}
				}
			}
		})
	}
}
