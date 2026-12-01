// Copyright (c) 2017, 2026, Oracle and/or its affiliates. All rights reserved.
// Licensed under the Mozilla Public License v2.0

package load_balancer

import (
	"context"
	"testing"

	"github.com/hashicorp/go-cty/cty"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	"github.com/hashicorp/terraform-plugin-sdk/v2/terraform"
	oci_load_balancer "github.com/oracle/oci-go-sdk/v65/loadbalancer"

	"github.com/oracle/terraform-provider-oci/internal/tfresource"
)

// Use the resource's actual health-check schema and validator without requiring
// an OCI client or unrelated backend-set configuration.
func backendSetHealthCheckerTestResource() *schema.Resource {
	r := LoadBalancerBackendSetResource()
	return &schema.Resource{
		Schema: map[string]*schema.Schema{
			"health_checker": r.Schema["health_checker"],
		},
		CustomizeDiff: r.CustomizeDiff,
	}
}

func TestUnitLoadBalancerBackendSetDynamicWeightPlanning(t *testing.T) {
	r := backendSetHealthCheckerTestResource()
	tests := []struct {
		name      string
		weight    cty.Value
		enabled   cty.Value
		wantError bool
	}{
		{"omitted", cty.NullVal(cty.Number), cty.NullVal(cty.Bool), false},
		{"refreshed zero with dynamic backend weight disabled", cty.NumberIntVal(0), cty.False, false},
		{"refreshed zero with dynamic backend weight enabled", cty.NumberIntVal(0), cty.True, false},
		{"positive weight with dynamic backend weight disabled", cty.NumberIntVal(10), cty.False, true},
		{"positive weight without enable flag", cty.NumberIntVal(10), cty.NullVal(cty.Bool), true},
		{"positive weight with dynamic backend weight enabled", cty.NumberIntVal(10), cty.True, false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			healthChecker := map[string]interface{}{"protocol": "TCP"}
			if !tt.weight.IsNull() {
				weight, _ := tt.weight.AsBigFloat().Int64()
				healthChecker["default_weight"] = int(weight)
			}
			if !tt.enabled.IsNull() {
				healthChecker["is_dynamic_backend_weight_enabled"] = tt.enabled.True()
			}
			config := terraform.NewResourceConfigRaw(map[string]interface{}{
				"health_checker": []interface{}{healthChecker},
			})
			// Terraform can copy refreshed Optional+Computed values into the
			// planning configuration when ignore_changes covers these fields.
			state := &terraform.InstanceState{
				ID: "existing-backend-set",
				Attributes: map[string]string{
					"health_checker.#":                                   "1",
					"health_checker.0.protocol":                          "TCP",
					"health_checker.0.default_weight":                    "0",
					"health_checker.0.is_dynamic_backend_weight_enabled": "false",
				},
				RawConfig: cty.ObjectVal(map[string]cty.Value{
					"health_checker": cty.ListVal([]cty.Value{cty.ObjectVal(map[string]cty.Value{
						"protocol":                          cty.StringVal("TCP"),
						"default_weight":                    tt.weight,
						"is_dynamic_backend_weight_enabled": tt.enabled,
					})}),
				}),
			}
			if _, err := r.Diff(context.Background(), state, config, nil); (err != nil) != tt.wantError {
				t.Fatalf("planning error = %v, want error = %t", err, tt.wantError)
			}
		})
	}
}

func TestUnitLoadBalancerBackendSetDynamicWeightConfigValidation(t *testing.T) {
	r := backendSetHealthCheckerTestResource()
	for _, weight := range []int{-1, 0, 1, 100, 101} {
		config := terraform.NewResourceConfigRaw(map[string]interface{}{
			"health_checker": []interface{}{map[string]interface{}{
				"protocol":                          "HTTP",
				"default_weight":                    weight,
				"is_dynamic_backend_weight_enabled": true,
			}},
		})
		wantError := weight < 1 || weight > 100
		if diags := r.Validate(config); diags.HasError() != wantError {
			t.Errorf("weight %d: diagnostics = %v, want error = %t", weight, diags, wantError)
		}
	}
}

func TestUnitLoadBalancerBackendSetDynamicWeightRefresh(t *testing.T) {
	r := backendSetHealthCheckerTestResource()
	d := schema.TestResourceDataRaw(t, r.Schema, map[string]interface{}{})
	d.SetId("existing-backend-set")
	// A legacy API response has nil dynamic backend weight fields. Refresh materializes
	// those omitted nested values as 0 and false in the legacy SDK state.
	protocol := "TCP"
	if err := d.Set("health_checker", []interface{}{HealthCheckerToMap(&oci_load_balancer.HealthChecker{
		Protocol: &protocol,
	})}); err != nil {
		t.Fatal(err)
	}
	state := d.State()
	if state.Attributes["health_checker.0.default_weight"] != "0" ||
		state.Attributes["health_checker.0.is_dynamic_backend_weight_enabled"] != "false" {
		t.Fatalf("unexpected refreshed health checker: %v", state.Attributes)
	}
	crud := LoadBalancerBackendSetResourceCrud{BaseCrud: tfresource.BaseCrud{D: d}}
	details, err := crud.mapToHealthCheckerDetails("health_checker.0.%s")
	if err != nil {
		t.Fatal(err)
	}
	if details.DefaultWeight != nil {
		t.Fatalf("refreshed unset weight must not be sent to the API: %d", *details.DefaultWeight)
	}
	if details.IsDynamicBackendWeightEnabled != nil && *details.IsDynamicBackendWeightEnabled {
		t.Fatal("refresh must not enable dynamic backend weight")
	}
}

func TestUnitLoadBalancerBackendSetDynamicWeightRequestMapping(t *testing.T) {
	for _, tt := range []struct {
		weight  int
		enabled bool
		wantSet bool
	}{
		{0, true, false},
		{10, true, true},
		{10, false, false},
	} {
		d := schema.TestResourceDataRaw(t, backendSetHealthCheckerTestResource().Schema, map[string]interface{}{
			"health_checker": []interface{}{map[string]interface{}{
				"protocol":                          "HTTP",
				"default_weight":                    tt.weight,
				"is_dynamic_backend_weight_enabled": tt.enabled,
			}},
		})
		crud := LoadBalancerBackendSetResourceCrud{BaseCrud: tfresource.BaseCrud{D: d}}
		details, err := crud.mapToHealthCheckerDetails("health_checker.0.%s")
		if err != nil {
			t.Fatal(err)
		}
		if (details.DefaultWeight != nil) != tt.wantSet {
			t.Fatalf("weight %d, enabled %t: unexpected DefaultWeight %v", tt.weight, tt.enabled, details.DefaultWeight)
		}
		if tt.wantSet && *details.DefaultWeight != tt.weight {
			t.Fatalf("weight = %d, want %d", *details.DefaultWeight, tt.weight)
		}
		if details.IsDynamicBackendWeightEnabled == nil || *details.IsDynamicBackendWeightEnabled != tt.enabled {
			t.Fatalf("explicit dynamic backend weight setting %t must be preserved", tt.enabled)
		}
	}
}
