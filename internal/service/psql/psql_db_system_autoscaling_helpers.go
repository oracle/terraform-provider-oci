// Copyright (c) 2026, Oracle and/or its affiliates. All rights reserved.
// Licensed under the Mozilla Public License v2.0

package psql

import (
	"fmt"
	"strings"

	"github.com/hashicorp/go-cty/cty"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
)

// Optional+Computed fields in a TypeList inherit state by position. A schedule
// must retain its own timezone when another policy is inserted or removed.
func psqlDbSystemAutoscalingTimezoneDiff(d *schema.ResourceDiff) error {
	// On creation there is no prior policy to inherit from; let the service
	// supply its UTC default. This also covers replacement plans.
	if d.Id() == "" || !d.HasChange("management_policy") {
		return nil
	}
	config := d.GetRawConfig()
	if config.IsNull() || !config.IsKnown() || !config.Type().HasAttribute("management_policy") {
		return nil
	}
	management := config.GetAttr("management_policy")
	if management.IsNull() || !management.IsKnown() || management.LengthInt() == 0 {
		return nil
	}
	autoscaling := management.Index(cty.NumberIntVal(0)).GetAttr("autoscaling_policy")
	if autoscaling.IsNull() || (autoscaling.IsKnown() && autoscaling.LengthInt() == 0) {
		return nil
	}
	// The SDK can only replace the whole top-level list. Defer that block
	// until apply when configuration contains unknown values, rather than
	// copying the zero values returned by ResourceDiff.Get over them.
	if !management.IsWhollyKnown() {
		return d.SetNewComputed("management_policy")
	}

	_, planned := d.GetChange("management_policy")
	plannedManagement, _ := psqlDbSystemKnownManagementValues(d, "management_policy", planned).([]interface{})
	if len(plannedManagement) == 0 {
		return nil
	}
	plannedAutoscaling, _ := plannedManagement[0].(map[string]interface{})["autoscaling_policy"].([]interface{})
	if len(plannedAutoscaling) == 0 {
		return nil
	}
	plannedTargets, _ := plannedAutoscaling[0].(map[string]interface{})["targets"].([]interface{})
	targets := autoscaling.Index(cty.NumberIntVal(0)).GetAttr("targets")
	if targets.IsNull() {
		return nil
	}
	changed := false
	for targetIndex, target := range targets.AsValueSlice() {
		key := fmt.Sprintf("management_policy.0.autoscaling_policy.0.targets.%d.policies", targetIndex)
		if targetIndex >= len(plannedTargets) || !d.HasChange(key) {
			continue
		}
		previous, _ := d.GetChange(key)
		oldPolicies, _ := previous.([]interface{})
		if len(oldPolicies) == 0 {
			continue
		}
		policies := target.GetAttr("policies")
		if policies.IsNull() {
			continue
		}
		plannedPolicies := plannedTargets[targetIndex].(map[string]interface{})["policies"].([]interface{})
		for policyIndex, policy := range policies.AsValueSlice() {
			if !strings.EqualFold(policy.GetAttr("policy_type").AsString(), "SCHEDULED") {
				continue
			}
			schedules := policy.GetAttr("execution_schedule")
			if schedules.IsNull() || schedules.LengthInt() == 0 {
				continue
			}
			if !schedules.Index(cty.NumberIntVal(0)).GetAttr("timezone").IsNull() {
				continue
			}
			timezone, matched := psqlDbSystemPreviousTimezone(policy, policies, oldPolicies)
			if !matched {
				return fmt.Errorf("%s.%d.execution_schedule.0.timezone: set timezone explicitly when adding, renaming, or reordering policies that cannot be uniquely matched to prior state by policy_type and display_name", key, policyIndex)
			}
			schedule := plannedPolicies[policyIndex].(map[string]interface{})["execution_schedule"].([]interface{})[0].(map[string]interface{})
			if schedule["timezone"] != timezone {
				schedule["timezone"] = timezone
				changed = true
			}
		}
	}
	if !changed {
		return nil
	}
	return d.SetNew("management_policy", plannedManagement)
}

// ResourceDiff.Get represents absent and unknown children as zero values. Omit
// those children from the replacement so the SDK continues to compute them.
// The raw configuration is wholly known before this helper is called.
func psqlDbSystemKnownManagementValues(d *schema.ResourceDiff, key string, value interface{}) interface{} {
	switch value := value.(type) {
	case map[string]interface{}:
		result := make(map[string]interface{}, len(value))
		for field, child := range value {
			path := key + "." + field
			if _, exists := d.GetOkExists(path); exists {
				result[field] = psqlDbSystemKnownManagementValues(d, path, child)
			}
		}
		return result
	case []interface{}:
		result := make([]interface{}, len(value))
		for i, child := range value {
			result[i] = psqlDbSystemKnownManagementValues(d, fmt.Sprintf("%s.%d", key, i), child)
		}
		return result
	default:
		return value
	}
}

func psqlDbSystemPreviousTimezone(policy, policies cty.Value, previous []interface{}) (string, bool) {
	name := policy.GetAttr("display_name")
	if name.IsNull() || name.AsString() == "" {
		return "", false
	}
	// Display names are not guaranteed unique. Never use the first match when
	// more than one scheduled policy has the same name in either list.
	count := 0
	for _, candidate := range policies.AsValueSlice() {
		if strings.EqualFold(candidate.GetAttr("policy_type").AsString(), "SCHEDULED") && candidate.GetAttr("display_name").RawEquals(name) {
			count++
		}
	}
	if count != 1 {
		return "", false
	}
	count = 0
	timezone := "UTC"
	for _, raw := range previous {
		candidate := raw.(map[string]interface{})
		if !strings.EqualFold(candidate["policy_type"].(string), "SCHEDULED") || candidate["display_name"] != name.AsString() {
			continue
		}
		count++
		schedules, _ := candidate["execution_schedule"].([]interface{})
		if len(schedules) > 0 {
			if value, ok := schedules[0].(map[string]interface{})["timezone"].(string); ok && value != "" {
				timezone = value
			}
		}
	}
	return timezone, count == 1
}
