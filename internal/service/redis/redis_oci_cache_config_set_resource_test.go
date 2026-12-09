// Copyright (c) 2026, Oracle and/or its affiliates.
// Licensed under the Mozilla Public License v2.0

package redis

import (
	"context"
	"reflect"
	"testing"

	ctyjson "github.com/hashicorp/go-cty/cty/json"
	"github.com/hashicorp/go-cty/cty/msgpack"
	"github.com/hashicorp/terraform-plugin-go/tfprotov5"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	"github.com/hashicorp/terraform-plugin-sdk/v2/terraform"
	oci_common "github.com/oracle/oci-go-sdk/v65/common"
	oci_redis "github.com/oracle/oci-go-sdk/v65/redis"

	"github.com/oracle/terraform-provider-oci/internal/tfresource"
)

func TestRedisOciCacheConfigSetItemsDiff(t *testing.T) {
	first := redisConfigSetTestItem("notify-keyspace-events", "KEA")
	second := redisConfigSetTestItem("maxmemory-policy", "allkeys-lru")
	tests := []struct {
		name        string
		items       []interface{}
		displayName string
		wantChange  bool
		wantNew     bool
	}{
		{name: "unchanged", items: []interface{}{first, second}},
		{name: "reordered", items: []interface{}{second, first}},
		{name: "value changed", items: []interface{}{first, redisConfigSetTestItem("maxmemory-policy", "volatile-lru")}, wantChange: true, wantNew: true},
		{name: "key changed", items: []interface{}{first, redisConfigSetTestItem("databases", "16")}, wantChange: true, wantNew: true},
		{name: "item added", items: []interface{}{first, second, redisConfigSetTestItem("databases", "16")}, wantChange: true, wantNew: true},
		{name: "item removed", items: []interface{}{first}, wantChange: true, wantNew: true},
		{name: "metadata changed with reordered items", items: []interface{}{second, first}, displayName: "renamed", wantChange: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			r := RedisOciCacheConfigSetResource()
			d := redisConfigSetTestData(t, r, redisConfigSetTestConfig(first, second))
			config := redisConfigSetTestConfig(tt.items...)
			if tt.displayName != "" {
				config["display_name"] = tt.displayName
			}
			diff, err := r.Diff(context.Background(), d.State(), terraform.NewResourceConfigRaw(config), nil)
			if err != nil {
				t.Fatal(err)
			}
			if changed := !diff.Empty(); changed != tt.wantChange {
				t.Fatalf("changed = %t, want %t; diff: %#v", changed, tt.wantChange, diff)
			}
			if replacement := diff.RequiresNew(); replacement != tt.wantNew {
				t.Fatalf("replacement = %t, want %t; diff: %#v", replacement, tt.wantNew, diff)
			}
		})
	}
}

func TestRedisOciCacheConfigSetItemsExpandAndRead(t *testing.T) {
	config := redisConfigSetTestConfig(
		redisConfigSetTestItem("notify-keyspace-events", "KEA"),
		redisConfigSetTestItem("maxmemory-policy", "allkeys-lru"),
	)
	r := RedisOciCacheConfigSetResource()
	d := redisConfigSetTestData(t, r, config)
	crud := RedisOciCacheConfigSetResourceCrud{BaseCrud: tfresource.BaseCrud{D: d}}
	details, err := crud.mapToConfigurationDetails("configuration_details.0.%s")
	if err != nil {
		t.Fatal(err)
	}
	want := map[string]string{"notify-keyspace-events": "KEA", "maxmemory-policy": "allkeys-lru"}
	got := map[string]string{}
	for _, item := range details.Items {
		if item.ConfigKey == nil || item.ConfigValue == nil {
			t.Fatalf("incomplete API request item: %#v", item)
		}
		got[*item.ConfigKey] = *item.ConfigValue
	}
	if len(details.Items) != len(want) || !reflect.DeepEqual(got, want) {
		t.Fatalf("API request items = %#v, want %#v", got, want)
	}

	// Simulate Read returning items in the opposite order to the HCL.
	crud.Res = &oci_redis.OciCacheConfigSet{
		CompartmentId:   oci_common.String("compartment-test-id"),
		DisplayName:     oci_common.String("config-set-test"),
		SoftwareVersion: oci_redis.OciCacheConfigSetSoftwareVersionRedis70,
		LifecycleState:  oci_redis.OciCacheConfigSetLifecycleStateActive,
		ConfigurationDetails: &oci_redis.ConfigurationDetails{Items: []oci_redis.ConfigurationInfo{
			{ConfigKey: oci_common.String("maxmemory-policy"), ConfigValue: oci_common.String("allkeys-lru")},
			{ConfigKey: oci_common.String("notify-keyspace-events"), ConfigValue: oci_common.String("KEA")},
		}},
	}
	if err := crud.SetData(); err != nil {
		t.Fatal(err)
	}
	if _, ok := d.Get("configuration_details.0.items").(*schema.Set); !ok {
		t.Fatal("items must be stored as a set")
	}
	diff, err := r.Diff(context.Background(), d.State(), terraform.NewResourceConfigRaw(config), nil)
	if err != nil {
		t.Fatal(err)
	}
	if !diff.Empty() {
		t.Fatalf("API response reordering caused a diff: %#v", diff)
	}
	if d.Id() != "config-set-test-id" {
		t.Fatalf("Read changed the config set ID: %s", d.Id())
	}
}

func TestRedisOciCacheConfigSetItemsListStateUpgrade(t *testing.T) {
	first := redisConfigSetTestItem("notify-keyspace-events", "KEA")
	second := redisConfigSetTestItem("maxmemory-policy", "allkeys-lru")
	for _, tt := range []struct {
		name  string
		items []interface{}
	}{
		{name: "configuration order", items: []interface{}{first, second}},
		{name: "API order", items: []interface{}{second, first}},
	} {
		t.Run(tt.name, func(t *testing.T) {
			oldResource := RedisOciCacheConfigSetResource()
			oldResource.Schema["configuration_details"].Elem.(*schema.Resource).Schema["items"].Type = schema.TypeList
			oldData := redisConfigSetTestData(t, oldResource, redisConfigSetTestConfig(tt.items...))
			oldType := oldResource.CoreConfigSchema().ImpliedType()
			oldValue, err := oldData.State().AttrsAsObjectValue(oldType)
			if err != nil {
				t.Fatal(err)
			}
			raw, err := ctyjson.Marshal(oldValue, oldType)
			if err != nil {
				t.Fatal(err)
			}

			r := RedisOciCacheConfigSetResource()
			p := &schema.Provider{ResourcesMap: map[string]*schema.Resource{"oci_redis_oci_cache_config_set": r}}
			response, err := p.GRPCProvider().UpgradeResourceState(context.Background(), &tfprotov5.UpgradeResourceStateRequest{
				TypeName: "oci_redis_oci_cache_config_set",
				Version:  int64(oldResource.SchemaVersion),
				RawState: &tfprotov5.RawState{JSON: raw},
			})
			if err != nil {
				t.Fatal(err)
			}
			for _, diagnostic := range response.Diagnostics {
				if diagnostic.Severity == tfprotov5.DiagnosticSeverityError {
					t.Fatalf("state upgrade failed: %s: %s", diagnostic.Summary, diagnostic.Detail)
				}
			}
			if response.UpgradedState == nil {
				t.Fatal("state upgrade returned no state")
			}
			value, err := msgpack.Unmarshal(response.UpgradedState.MsgPack, r.CoreConfigSchema().ImpliedType())
			if err != nil {
				t.Fatal(err)
			}
			state, err := r.ShimInstanceStateFromValue(value)
			if err != nil {
				t.Fatal(err)
			}
			if state.ID != oldData.Id() {
				t.Fatalf("state upgrade changed ID: got %s, want %s", state.ID, oldData.Id())
			}
			diff, err := r.Diff(context.Background(), state, terraform.NewResourceConfigRaw(redisConfigSetTestConfig(first, second)), nil)
			if err != nil {
				t.Fatal(err)
			}
			if !diff.Empty() {
				t.Fatalf("upgrading list state caused a diff: %#v", diff)
			}
		})
	}
}

func TestRedisOciCacheConfigSetItemsSchema(t *testing.T) {
	for name, tt := range map[string]struct {
		resource  *schema.Resource
		itemsType schema.ValueType
	}{
		"resource": {RedisOciCacheConfigSetResource(), schema.TypeSet},
		// The shared data-source converter intentionally preserves its list interface.
		"data source": {RedisOciCacheConfigSetDataSource(), schema.TypeList},
	} {
		t.Run(name, func(t *testing.T) {
			r := tt.resource
			if err := r.InternalValidate(nil, name == "resource"); err != nil {
				t.Fatal(err)
			}
			details := r.Schema["configuration_details"]
			if details.Type != schema.TypeList || details.Elem.(*schema.Resource).Schema["items"].Type != tt.itemsType {
				t.Fatalf("expected configuration_details to remain a list with items type %s", tt.itemsType)
			}
		})
	}
}

func redisConfigSetTestData(t *testing.T, r *schema.Resource, config map[string]interface{}) *schema.ResourceData {
	t.Helper()
	d := schema.TestResourceDataRaw(t, r.Schema, config)
	d.SetId("config-set-test-id")
	// Read populates these maps; leaving them unset would introduce unrelated
	// computed-value diffs in the synthetic state used by these unit tests.
	for _, key := range []string{"defined_tags", "freeform_tags", "system_tags"} {
		if err := d.Set(key, map[string]interface{}{}); err != nil {
			t.Fatal(err)
		}
	}
	return d
}

func redisConfigSetTestItem(key, value string) interface{} {
	return map[string]interface{}{"config_key": key, "config_value": value}
}

func redisConfigSetTestConfig(items ...interface{}) map[string]interface{} {
	return map[string]interface{}{
		"compartment_id": "compartment-test-id", "display_name": "config-set-test", "software_version": "REDIS_7_0",
		"configuration_details": []interface{}{map[string]interface{}{"items": items}},
	}
}
