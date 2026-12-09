// Copyright (c) 2026, Oracle and/or its affiliates. All rights reserved.
// Licensed under the Mozilla Public License v2.0

package psql

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"reflect"
	"strings"
	"testing"

	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	"github.com/hashicorp/terraform-plugin-sdk/v2/terraform"
	oci_psql "github.com/oracle/oci-go-sdk/v65/psql"

	"github.com/oracle/terraform-provider-oci/internal/tfresource"
)

func TestPsqlDbSystemAutoscalingPolicyRoundTrip(t *testing.T) {
	for _, policyType := range []string{"SCHEDULED", "THRESHOLD"} {
		for _, enabled := range []bool{true, false} {
			t.Run(fmt.Sprintf("%s/enabled=%t", policyType, enabled), func(t *testing.T) {
				policyJSON := fmt.Sprintf(`{"policyType":%q,"displayName":"reader-policy","isEnabled":%t,`, policyType, enabled)
				if policyType == "SCHEDULED" {
					policyJSON += `"targetCapacity":3,"executionSchedule":{"expression":"0 0 14 ? * MON-FRI *","timezone":"UTC"}}`
				} else {
					policyJSON += `"metric":{"source":"PREDEFINED","name":"CPU_UTILIZATION"},"rules":[{"direction":"SCALE_OUT","operator":"GTE","threshold":70,"adjustmentCount":1,"evaluationWindowInSeconds":180,"coolDownInSeconds":300}]}`
				}
				var managementPolicy oci_psql.ManagementPolicy
				if err := json.Unmarshal([]byte(`{"autoscalingPolicy":{"isEnabled":true,"targets":[{"scalingTarget":"READ_REPLICAS","capacity":{"minimumCount":1,"maximumCount":5},"policies":[`+policyJSON+`]}]}}`), &managementPolicy); err != nil {
					t.Fatal(err)
				}

				// Read into an empty state, as on import, then serialize an update.
				data := schema.TestResourceDataRaw(t, PsqlDbSystemResource().Schema, nil)
				if err := data.Set("management_policy", []interface{}{ManagementPolicyToMap(&managementPolicy)}); err != nil {
					t.Fatal(err)
				}
				policyKey := "management_policy.0.autoscaling_policy.0.targets.0.policies.0."
				if got, exists := data.GetOkExists(policyKey + "display_name"); !exists || got != "reader-policy" {
					t.Errorf("display_name = %v (exists=%t), want reader-policy", got, exists)
				}
				if got, exists := data.GetOkExists(policyKey + "is_enabled"); !exists || got != enabled {
					t.Errorf("is_enabled = %v (exists=%t), want %t", got, exists, enabled)
				}
				crud := &PsqlDbSystemResourceCrud{BaseCrud: tfresource.BaseCrud{D: data}}
				update, err := crud.mapToManagementPolicyDetails("management_policy.0.%s")
				if err != nil {
					t.Fatal(err)
				}
				if !reflect.DeepEqual(update.AutoscalingPolicy, managementPolicy.AutoscalingPolicy) {
					t.Errorf("autoscaling policy changed during import/update: got %v, want %v", update.AutoscalingPolicy, managementPolicy.AutoscalingPolicy)
				}

				// A refresh must not plan to restore the configured name or enabled flag.
				config := psqlTestConfig("16")
				configuredPolicy := ManagementPolicyToMap(&managementPolicy)
				autoscaling := configuredPolicy["autoscaling_policy"].([]interface{})[0].(map[string]interface{})
				target := autoscaling["targets"].([]interface{})[0].(map[string]interface{})
				policy := target["policies"].([]interface{})[0].(map[string]interface{})
				policy["display_name"] = "reader-policy"
				policy["is_enabled"] = enabled
				config["management_policy"] = []interface{}{configuredPolicy}
				resource := PsqlDbSystemResource()
				configuredData := schema.TestResourceDataRaw(t, resource.Schema, config)
				configuredData.SetId(psqlTestDbSystemID)
				if err := configuredData.Set("management_policy", []interface{}{ManagementPolicyToMap(&managementPolicy)}); err != nil {
					t.Fatal(err)
				}
				diff, err := resource.Diff(context.Background(), configuredData.State(), terraform.NewResourceConfigRaw(config), nil)
				if err != nil {
					t.Fatal(err)
				}
				if diff != nil {
					for key, attribute := range diff.Attributes {
						if strings.HasPrefix(key, "management_policy.") {
							t.Errorf("unchanged autoscaling policy produced a diff for %s: %+v", key, attribute)
						}
					}
				}
			})
		}
	}
}

func TestPsqlDbSystemAutoscalingPolicyAbsentCommonFields(t *testing.T) {
	for _, policy := range []oci_psql.AutoscalingPolicyDetails{
		oci_psql.ScheduledAutoscalingPolicy{},
		oci_psql.ThresholdAutoscalingPolicy{},
	} {
		result := AutoscalingPolicyDetailsToMap(policy)
		for _, field := range []string{"display_name", "is_enabled"} {
			if _, exists := result[field]; exists {
				t.Errorf("%T: absent %s should remain absent", policy, field)
			}
		}
	}
}

func psqlTestAutoscalingConfig(policies []interface{}, maximum int) map[string]interface{} {
	target := map[string]interface{}{
		"scaling_target": "READ_REPLICAS",
		"capacity":       []interface{}{map[string]interface{}{"minimum_count": 0, "maximum_count": maximum}},
	}
	if policies != nil {
		target["policies"] = policies
	}
	config := psqlTestConfig("16")
	config["management_policy"] = []interface{}{map[string]interface{}{
		"autoscaling_policy": []interface{}{map[string]interface{}{
			"is_enabled": true,
			"targets":    []interface{}{target},
		}},
	}}
	return config
}

func TestPsqlDbSystemAutoscalingEmptyPolicies(t *testing.T) {
	resource := PsqlDbSystemResource()
	policiesBlock := resource.CoreConfigSchema().BlockTypes["management_policy"].BlockTypes["autoscaling_policy"].BlockTypes["targets"].BlockTypes["policies"]
	if policiesBlock.MinItems != 0 {
		t.Fatal("Terraform must allow a target with no policies blocks")
	}
	for _, explicitEmpty := range []bool{false, true} {
		for _, prior := range []string{"create", "remove last policy", "update empty target"} {
			t.Run(fmt.Sprintf("%s/explicit_empty=%t", prior, explicitEmpty), func(t *testing.T) {
				var policies []interface{}
				if explicitEmpty {
					policies = []interface{}{}
				}
				config := psqlTestAutoscalingConfig(policies, 3)
				if diagnostics := resource.Validate(terraform.NewResourceConfigRaw(config)); diagnostics.HasError() {
					t.Fatalf("empty policies rejected: %v", diagnostics)
				}
				var state *terraform.InstanceState
				if prior != "create" {
					previousPolicies := []interface{}{}
					if prior == "remove last policy" {
						previousPolicies = []interface{}{map[string]interface{}{
							"policy_type": "SCHEDULED", "display_name": "weekday-readers", "is_enabled": false,
							"target_capacity":    1,
							"execution_schedule": []interface{}{map[string]interface{}{"expression": "0 0 14 ? * MON-FRI *", "timezone": "UTC"}},
						}}
					}
					previous := schema.TestResourceDataRaw(t, resource.Schema, psqlTestAutoscalingConfig(previousPolicies, 2))
					previous.SetId(psqlTestDbSystemID)
					state = previous.State()
				}
				diff, err := resource.Diff(context.Background(), state, terraform.NewResourceConfigRaw(config), nil)
				if err != nil {
					t.Fatal(err)
				}
				data, err := schema.InternalMap(resource.Schema).Data(state, diff)
				if err != nil {
					t.Fatal(err)
				}
				if prior == "remove last policy" && !data.HasChange("management_policy.0.autoscaling_policy.0.targets.0.policies") {
					t.Fatal("removing the last policy must produce a policy update")
				}
				crud := &PsqlDbSystemResourceCrud{BaseCrud: tfresource.BaseCrud{D: data}}
				managementPolicy, err := crud.mapToManagementPolicyDetails("management_policy.0.%s")
				if err != nil {
					t.Fatal(err)
				}
				targetJSON, err := json.Marshal(managementPolicy.AutoscalingPolicy.Targets[0])
				if err != nil {
					t.Fatal(err)
				}
				var target map[string]json.RawMessage
				if err := json.Unmarshal(targetJSON, &target); err != nil {
					t.Fatal(err)
				}
				if string(target["policies"]) != "[]" {
					t.Fatalf("policies must serialize as [], got %s", target["policies"])
				}

				readPolicy := oci_psql.ManagementPolicy{AutoscalingPolicy: managementPolicy.AutoscalingPolicy}
				if prior == "remove last policy" {
					updates := 0
					crud.Client = psqlTestClient(func(request *http.Request) (*http.Response, error) {
						switch request.Method + " " + request.URL.Path {
						case "PUT /20220915/dbSystems/" + psqlTestDbSystemID:
							updates++
							var body struct {
								ManagementPolicy struct {
									AutoscalingPolicy struct {
										Targets []map[string]json.RawMessage `json:"targets"`
									} `json:"autoscalingPolicy"`
								} `json:"managementPolicy"`
							}
							if err := json.NewDecoder(request.Body).Decode(&body); err != nil {
								return nil, err
							}
							if targets := body.ManagementPolicy.AutoscalingPolicy.Targets; len(targets) != 1 || string(targets[0]["policies"]) != "[]" {
								return nil, fmt.Errorf("update did not send an empty policy array: %+v", body)
							}
							return psqlTestResponse(request, http.StatusAccepted, "", "upgrade-work"), nil
						case "GET /20220915/workRequests/upgrade-work":
							return psqlTestResponse(request, http.StatusOK, psqlTestWorkRequest("SUCCEEDED"), ""), nil
						case "GET /20220915/dbSystems/" + psqlTestDbSystemID:
							body, err := json.Marshal(map[string]interface{}{"id": psqlTestDbSystemID, "managementPolicy": readPolicy})
							return psqlTestResponse(request, http.StatusOK, string(body), ""), err
						default:
							return nil, fmt.Errorf("unexpected request: %s %s", request.Method, request.URL.Path)
						}
					})
					if err := crud.UpdateWithContext(context.Background()); err != nil {
						t.Fatal(err)
					}
					if updates != 1 {
						t.Fatalf("got %d update requests, want 1", updates)
					}
					readPolicy = *crud.Res.ManagementPolicy
				}
				if err := data.Set("management_policy", []interface{}{ManagementPolicyToMap(&readPolicy)}); err != nil {
					t.Fatal(err)
				}
				data.SetId(psqlTestDbSystemID)
				nextDiff, err := resource.Diff(context.Background(), data.State(), terraform.NewResourceConfigRaw(config), nil)
				if err != nil {
					t.Fatal(err)
				}
				if nextDiff != nil {
					for key, attribute := range nextDiff.Attributes {
						if strings.HasPrefix(key, "management_policy.") {
							t.Errorf("empty policies produced a recurring diff for %s: %+v", key, attribute)
						}
					}
				}
			})
		}
	}
}

func TestPsqlDbSystemAutoscalingUnconfiguredPolicyPreserved(t *testing.T) {
	for _, updateBackupPolicy := range []bool{false, true} {
		t.Run(fmt.Sprintf("update_backup_policy=%t", updateBackupPolicy), func(t *testing.T) {
			resource := PsqlDbSystemResource()
			previous := schema.TestResourceDataRaw(t, resource.Schema, psqlTestAutoscalingConfig([]interface{}{map[string]interface{}{
				"policy_type": "SCHEDULED", "display_name": "weekday-readers", "is_enabled": false,
				"target_capacity":    1,
				"execution_schedule": []interface{}{map[string]interface{}{"expression": "0 0 14 ? * MON-FRI *", "timezone": "America/New_York"}},
			}}, 2))
			previous.SetId(psqlTestDbSystemID)
			config := psqlTestConfig("16")
			if updateBackupPolicy {
				config["management_policy"] = []interface{}{map[string]interface{}{
					"backup_policy": []interface{}{map[string]interface{}{"kind": "DAILY", "backup_start": "02:00", "retention_days": 7}},
				}}
			}
			state := previous.State()
			state.RawConfig = psqlTestRawTimezoneConfig(t, resource, config)
			diff, err := resource.Diff(context.Background(), state, terraform.NewResourceConfigRaw(config), nil)
			if err != nil {
				t.Fatal(err)
			}
			data, err := schema.InternalMap(resource.Schema).Data(previous.State(), diff)
			if err != nil {
				t.Fatal(err)
			}
			crud := &PsqlDbSystemResourceCrud{BaseCrud: tfresource.BaseCrud{D: data}}
			managementPolicy, err := crud.mapToManagementPolicyDetails("management_policy.0.%s")
			if err != nil {
				t.Fatal(err)
			}
			if managementPolicy.AutoscalingPolicy == nil || len(managementPolicy.AutoscalingPolicy.Targets) != 1 {
				t.Fatal("unconfigured autoscaling settings must be preserved from state")
			}
			target := managementPolicy.AutoscalingPolicy.Targets[0].(oci_psql.ReadReplicasAutoscalingTarget)
			if len(target.Policies) != 1 || *target.Policies[0].GetDisplayName() != "weekday-readers" {
				t.Fatalf("unconfigured autoscaling policies were changed: %v", target.Policies)
			}
			schedule := target.Policies[0].(oci_psql.ScheduledAutoscalingPolicy).ExecutionSchedule
			if schedule.Timezone == nil || *schedule.Timezone != "America/New_York" {
				t.Fatalf("unconfigured policy timezone was changed: %v", schedule)
			}
		})
	}
}
