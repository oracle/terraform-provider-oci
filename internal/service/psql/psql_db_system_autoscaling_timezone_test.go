// Copyright (c) 2026, Oracle and/or its affiliates. All rights reserved.
// Licensed under the Mozilla Public License v2.0

package psql

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"strings"
	"testing"

	"github.com/hashicorp/go-cty/cty"
	ctyjson "github.com/hashicorp/go-cty/cty/json"
	"github.com/hashicorp/terraform-plugin-sdk/v2/diag"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	"github.com/hashicorp/terraform-plugin-sdk/v2/terraform"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	oci_psql "github.com/oracle/oci-go-sdk/v65/psql"

	"github.com/oracle/terraform-provider-oci/internal/tfresource"
)

func psqlTestScheduledPolicy(name, timezone string) map[string]interface{} {
	schedule := map[string]interface{}{"expression": "0 0 14 ? * MON-FRI *"}
	if timezone != "" {
		schedule["timezone"] = timezone
	}
	policy := map[string]interface{}{"policy_type": "SCHEDULED", "is_enabled": true, "target_capacity": 2, "execution_schedule": []interface{}{schedule}}
	if name != "" {
		policy["display_name"] = name
	}
	return policy
}

func psqlTestRawTimezoneConfig(t *testing.T, r *schema.Resource, config map[string]interface{}) cty.Value {
	t.Helper()
	encoded, err := json.Marshal(config)
	if err != nil {
		t.Fatal(err)
	}
	var raw ctyjson.SimpleJSONValue
	if err := json.Unmarshal(encoded, &raw); err != nil {
		t.Fatal(err)
	}
	value, err := r.CoreConfigSchema().CoerceValue(raw.Value)
	if err != nil {
		t.Fatal(err)
	}
	return value
}

func TestPsqlDbSystemAutoscalingTimezoneDiff(t *testing.T) {
	a := func() map[string]interface{} { return psqlTestScheduledPolicy("first", "America/New_York") }
	b := func(zone string) map[string]interface{} { return psqlTestScheduledPolicy("second", zone) }
	zeroAndFalse := b("")
	zeroAndFalse["is_enabled"] = false
	zeroAndFalse["target_capacity"] = 0
	for _, tc := range []struct {
		name      string
		old, next []interface{}
		want      []string
		wantError bool
	}{
		{name: "remove first", old: []interface{}{a(), b("UTC")}, next: []interface{}{b("")}, want: []string{"UTC"}},
		{name: "insert first", old: []interface{}{b("UTC")}, next: []interface{}{a(), b("")}, want: []string{"America/New_York", "UTC"}},
		{name: "reorder", old: []interface{}{a(), b("UTC")}, next: []interface{}{b(""), psqlTestScheduledPolicy("first", "")}, want: []string{"UTC", "America/New_York"}},
		{name: "zero and false preserved", old: []interface{}{a(), b("UTC")}, next: []interface{}{zeroAndFalse}, want: []string{"UTC"}},
		{name: "explicit override", old: []interface{}{a(), b("UTC")}, next: []interface{}{b("Europe/London")}, want: []string{"Europe/London"}},
		{name: "imported custom timezone omitted", old: []interface{}{b("America/New_York")}, next: []interface{}{b("")}, want: []string{"America/New_York"}},
		{name: "rename needs timezone", old: []interface{}{a()}, next: []interface{}{b("")}, wantError: true},
		{name: "rename with explicit timezone", old: []interface{}{a()}, next: []interface{}{b("UTC")}, want: []string{"UTC"}},
		{name: "missing name", old: []interface{}{a(), b("UTC")}, next: []interface{}{psqlTestScheduledPolicy("", "")}, wantError: true},
		{name: "duplicate old names", old: []interface{}{b("UTC"), b("America/New_York")}, next: []interface{}{b("")}, wantError: true},
		{name: "duplicate new names", old: []interface{}{a(), b("UTC")}, next: []interface{}{b(""), b("UTC")}, wantError: true},
		{name: "new policy needs explicit timezone", old: []interface{}{a()}, next: []interface{}{a(), b("")}, wantError: true},
		{name: "remove all", old: []interface{}{a()}, next: []interface{}{}, want: []string{}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			r := PsqlDbSystemResource()
			old := schema.TestResourceDataRaw(t, r.Schema, psqlTestAutoscalingConfig(tc.old, 5))
			old.SetId(psqlTestDbSystemID)
			state := old.State()
			config := psqlTestAutoscalingConfig(tc.next, 5)
			state.RawConfig = psqlTestRawTimezoneConfig(t, r, config)
			diff, err := r.Diff(context.Background(), state, terraform.NewResourceConfigRaw(config), nil)
			if tc.wantError {
				if err == nil || !strings.Contains(err.Error(), "set timezone explicitly") {
					t.Fatalf("expected actionable timezone error, got %v", err)
				}
				return
			}
			if err != nil {
				t.Fatal(err)
			}
			data, err := schema.InternalMap(r.Schema).Data(state, diff)
			if err != nil {
				t.Fatal(err)
			}
			crud := &PsqlDbSystemResourceCrud{BaseCrud: tfresource.BaseCrud{D: data}}
			request, err := crud.mapToManagementPolicyDetails("management_policy.0.%s")
			if err != nil {
				t.Fatal(err)
			}
			target := request.AutoscalingPolicy.Targets[0].(oci_psql.ReadReplicasAutoscalingTarget)
			if len(target.Policies) != len(tc.want) {
				t.Fatalf("got %d policies, want %d", len(target.Policies), len(tc.want))
			}
			for i, want := range tc.want {
				mapped := target.Policies[i].(oci_psql.ScheduledAutoscalingPolicy)
				configured := tc.next[i].(map[string]interface{})
				if mapped.IsEnabled == nil || *mapped.IsEnabled != configured["is_enabled"].(bool) || mapped.TargetCapacity == nil || *mapped.TargetCapacity != configured["target_capacity"].(int) {
					t.Fatalf("policy %d lost configured enabled/capacity values: %v", i, mapped)
				}
				schedule := mapped.ExecutionSchedule
				if schedule.Timezone == nil || *schedule.Timezone != want {
					t.Errorf("policy %d timezone = %v, want %s", i, schedule, want)
				}
			}
		})
	}
}

func psqlTestScheduleBlock(name, timezone string) string {
	tz := ""
	if timezone != "" {
		tz = fmt.Sprintf("timezone = %q", timezone)
	}
	return fmt.Sprintf(`policies {
policy_type = "SCHEDULED"
display_name = %q
is_enabled = true
target_capacity = 2
execution_schedule {
expression = "0 0 14 ? * MON-FRI *"
%s
}
}`, name, tz)
}
func psqlTestTimezoneConfig(policies string) string {
	return fmt.Sprintf(`resource "oci_psql_db_system" "test" {
compartment_id = "ocid1.compartment.oc1..example"
db_version = "16"
display_name = "example"
shape = "VM.Standard.E4.Flex"
instance_count = 2
network_details {
subnet_id = "ocid1.subnet.oc1..example"
is_reader_endpoint_enabled = true
}
storage_details {
system_type = "OCI_OPTIMIZED_STORAGE"
is_regionally_durable = true
}
management_policy {
autoscaling_policy {
is_enabled = false
targets {
scaling_target = "READ_REPLICAS"
capacity {
minimum_count = 0
maximum_count = 5
}
%s
}
}
}
}`, policies)
}
func TestPsqlDbSystemAutoscalingTimezoneTerraform(t *testing.T) {
	if os.Getenv("TF_ACC_TERRAFORM_PATH") == "" {
		path, err := exec.LookPath("terraform")
		if err != nil {
			t.Skip("Terraform CLI is required for the planning regression test")
		}
		t.Setenv("TF_ACC_TERRAFORM_PATH", path)
	}
	var live *oci_psql.ManagementPolicy
	read := func(_ context.Context, d *schema.ResourceData, _ interface{}) diag.Diagnostics {
		for k, v := range map[string]interface{}{"management_policy": []interface{}{ManagementPolicyToMap(live)}, "instance_count": 2, "freeform_tags": map[string]interface{}{}, "system_tags": map[string]interface{}{}, "instances": []interface{}{}} {
			if err := d.Set(k, v); err != nil {
				return diag.FromErr(err)
			}
		}
		return nil
	}
	write := func(ctx context.Context, d *schema.ResourceData, _ interface{}) diag.Diagnostics {
		crud := &PsqlDbSystemResourceCrud{BaseCrud: tfresource.BaseCrud{D: d}}
		mapped, err := crud.mapToManagementPolicyDetails("management_policy.0.%s")
		if err != nil {
			return diag.FromErr(err)
		}
		for _, raw := range mapped.AutoscalingPolicy.Targets {
			target := raw.(oci_psql.ReadReplicasAutoscalingTarget)
			for _, item := range target.Policies {
				p := item.(oci_psql.ScheduledAutoscalingPolicy)
				if p.ExecutionSchedule.Timezone == nil {
					utc := "UTC"
					p.ExecutionSchedule.Timezone = &utc
				}
				t.Logf("saved policy %s with timezone %s", *p.DisplayName, *p.ExecutionSchedule.Timezone)
			}
		}
		live = &oci_psql.ManagementPolicy{AutoscalingPolicy: mapped.AutoscalingPolicy, BackupPolicy: mapped.BackupPolicy, MaintenanceWindowStart: mapped.MaintenanceWindowStart}
		d.SetId(psqlTestDbSystemID)
		return read(ctx, d, nil)
	}
	factory := func() (*schema.Provider, error) {
		r := PsqlDbSystemResource()
		r.CreateContext = write
		r.ReadContext = read
		r.UpdateContext = write
		r.DeleteContext = func(_ context.Context, d *schema.ResourceData, _ interface{}) diag.Diagnostics {
			d.SetId("")
			return nil
		}
		value := &schema.Resource{
			Schema: map[string]*schema.Schema{"input": {Type: schema.TypeString, Required: true, ForceNew: true}, "output": {Type: schema.TypeString, Computed: true}},
			CreateContext: func(_ context.Context, d *schema.ResourceData, _ interface{}) diag.Diagnostics {
				d.SetId("value")
				return diag.FromErr(d.Set("output", d.Get("input")))
			},
			ReadContext: func(context.Context, *schema.ResourceData, interface{}) diag.Diagnostics { return nil },
			DeleteContext: func(_ context.Context, d *schema.ResourceData, _ interface{}) diag.Diagnostics {
				d.SetId("")
				return nil
			},
		}
		return &schema.Provider{ResourcesMap: map[string]*schema.Resource{"oci_psql_db_system": r, "oci_test_value": value}}, nil
	}
	const timezoneKey = "management_policy.0.autoscaling_policy.0.targets.0.policies.0.execution_schedule.0.timezone"
	unknownConfig := psqlTestTimezoneConfig(psqlTestScheduleBlock("keep-me", ""))
	unknownConfig = strings.Replace(unknownConfig, `display_name = "keep-me"`, `display_name = oci_test_value.name.output`, 1)
	unknownConfig += `
resource "oci_test_value" "name" {
 input = "keep-me"
}
`
	unknownTimezone := psqlTestTimezoneConfig(psqlTestScheduleBlock("keep-me", "Europe/London"))
	unknownTimezone = strings.Replace(unknownTimezone, `timezone = "Europe/London"`, `timezone = oci_test_value.name.output`, 1)
	unknownTimezone += "\nresource \"oci_test_value\" \"name\" { input = \"Europe/London\" }\n"
	unknownCapacity := psqlTestTimezoneConfig(psqlTestScheduleBlock("new-policy", "UTC") + "\n" + psqlTestScheduleBlock("keep-me", ""))
	unknownCapacity = strings.Replace(unknownCapacity, "maximum_count = 5", "maximum_count = tonumber(oci_test_value.name.output)", 1)
	unknownCapacity += "\nresource \"oci_test_value\" \"name\" { input = \"4\" }\n"
	unknownBackup := psqlTestTimezoneConfig(psqlTestScheduleBlock("keep-me", ""))
	unknownBackup = strings.Replace(unknownBackup, "management_policy {", `management_policy {
 backup_policy {
  kind = "DAILY"
  backup_start = "02:00"
  retention_days = tonumber(oci_test_value.name.output)
 }`, 1)
	unknownBackup += "\nresource \"oci_test_value\" \"name\" { input = \"7\" }\n"
	resource.UnitTest(t, resource.TestCase{ProviderFactories: map[string]func() (*schema.Provider, error){"oci": factory}, Steps: []resource.TestStep{
		{Config: psqlTestTimezoneConfig(psqlTestScheduleBlock("remove-me", "America/New_York") + "\n" + psqlTestScheduleBlock("keep-me", "")), Check: resource.TestCheckResourceAttr("oci_psql_db_system.test", "management_policy.0.autoscaling_policy.0.targets.0.policies.1.execution_schedule.0.timezone", "UTC")},
		{Config: psqlTestTimezoneConfig(psqlTestScheduleBlock("keep-me", "")), Check: resource.TestCheckResourceAttr("oci_psql_db_system.test", "management_policy.0.autoscaling_policy.0.targets.0.policies.0.execution_schedule.0.timezone", "UTC")},
		{Config: psqlTestTimezoneConfig(psqlTestScheduleBlock("keep-me", "America/New_York")), Check: resource.TestCheckResourceAttr("oci_psql_db_system.test", timezoneKey, "America/New_York")},
		{Config: psqlTestTimezoneConfig(psqlTestScheduleBlock("keep-me", "")), Check: resource.TestCheckResourceAttr("oci_psql_db_system.test", timezoneKey, "America/New_York")},
		{Config: psqlTestTimezoneConfig(psqlTestScheduleBlock("new-policy", "UTC") + "\n" + psqlTestScheduleBlock("keep-me", "")), Check: resource.TestCheckResourceAttr("oci_psql_db_system.test", "management_policy.0.autoscaling_policy.0.targets.0.policies.1.execution_schedule.0.timezone", "America/New_York")},
		{Config: psqlTestTimezoneConfig(psqlTestScheduleBlock("keep-me", "") + "\n" + psqlTestScheduleBlock("new-policy", "UTC")), Check: resource.TestCheckResourceAttr("oci_psql_db_system.test", timezoneKey, "America/New_York")},
		{Config: psqlTestTimezoneConfig(psqlTestScheduleBlock("new-policy", "UTC") + "\n" + psqlTestScheduleBlock("keep-me", "")), Check: resource.TestCheckResourceAttr("oci_psql_db_system.test", "management_policy.0.autoscaling_policy.0.targets.0.policies.1.execution_schedule.0.timezone", "America/New_York")},
		{Config: unknownConfig, Check: resource.TestCheckResourceAttr("oci_psql_db_system.test", timezoneKey, "America/New_York")},
		{Config: unknownTimezone, Check: resource.TestCheckResourceAttr("oci_psql_db_system.test", timezoneKey, "Europe/London")},
		{Config: unknownCapacity, Check: resource.ComposeTestCheckFunc(
			resource.TestCheckResourceAttr("oci_psql_db_system.test", "management_policy.0.autoscaling_policy.0.targets.0.policies.1.execution_schedule.0.timezone", "Europe/London"),
			resource.TestCheckResourceAttr("oci_psql_db_system.test", "management_policy.0.autoscaling_policy.0.targets.0.capacity.0.maximum_count", "4"))},
		{Config: unknownBackup, Check: resource.ComposeTestCheckFunc(
			resource.TestCheckResourceAttr("oci_psql_db_system.test", timezoneKey, "Europe/London"),
			resource.TestCheckResourceAttr("oci_psql_db_system.test", "management_policy.0.backup_policy.0.retention_days", "7"))},
	}})
}

func TestPsqlDbSystemAutoscalingTimezonePreservesBackupDefaults(t *testing.T) {
	r := PsqlDbSystemResource()
	old := schema.TestResourceDataRaw(t, r.Schema, psqlTestAutoscalingConfig([]interface{}{psqlTestScheduledPolicy("first", "UTC"), psqlTestScheduledPolicy("second", "America/New_York")}, 5))
	old.SetId(psqlTestDbSystemID)
	state := old.State()
	config := psqlTestAutoscalingConfig([]interface{}{psqlTestScheduledPolicy("second", "")}, 5)
	config["management_policy"].([]interface{})[0].(map[string]interface{})["backup_policy"] = []interface{}{map[string]interface{}{"kind": "DAILY", "backup_start": "02:00"}}
	state.RawConfig = psqlTestRawTimezoneConfig(t, r, config)
	diff, err := r.Diff(context.Background(), state, terraform.NewResourceConfigRaw(config), nil)
	if err != nil {
		t.Fatal(err)
	}
	key := "management_policy.0.backup_policy.0.retention_days"
	if attr := diff.Attributes[key]; attr != nil && !attr.NewComputed {
		t.Fatalf("unspecified backup retention must not become a known zero: %+v", attr)
	}
	data, err := schema.InternalMap(r.Schema).Data(state, diff)
	if err != nil {
		t.Fatal(err)
	}
	if value, exists := data.GetOkExists(key); exists {
		t.Fatalf("unspecified backup retention was populated with %v", value)
	}
}
