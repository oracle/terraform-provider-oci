// Copyright (c) 2026, Oracle and/or its affiliates. All rights reserved.
// Licensed under the Mozilla Public License v2.0

package capacity_management

import (
	"encoding/json"
	"reflect"
	"testing"

	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	oci "github.com/oracle/oci-go-sdk/v65/capacitymanagement"
	"github.com/oracle/oci-go-sdk/v65/common"
)

func TestUnitOccCustomerGroupConfigRoundTrip(t *testing.T) {
	raw := map[string]interface{}{"settings": `{"enabled":true,"limits":{"count":3},"names":["a","b"]}`}
	config, err := mapToOccCustomerGroupConfig(raw)
	if err != nil {
		t.Fatal(err)
	}
	// Verify that the SDK serializes an object rather than a quoted JSON string.
	encoded, err := json.Marshal(oci.UpdateOccCustomerGroupDetails{Config: config})
	if err != nil {
		t.Fatal(err)
	}
	var request map[string]interface{}
	if err := json.Unmarshal(encoded, &request); err != nil {
		t.Fatal(err)
	}
	if _, ok := request["config"].(map[string]interface{})["settings"].(map[string]interface{}); !ok {
		t.Fatalf("SDK request config must contain an object: %s", encoded)
	}
	resourceData := schema.TestResourceDataRaw(t, CapacityManagementOccCustomerGroupResource().Schema, nil)
	model := oci.OccCustomerGroup{Id: common.String("test-group"), Config: config}
	resourceCrud := &CapacityManagementOccCustomerGroupResourceCrud{Res: &model}
	resourceCrud.D = resourceData
	if err := resourceCrud.SetData(); err != nil {
		t.Fatal(err)
	}
	assertConfig := func(t *testing.T, value interface{}) {
		t.Helper()
		decoded, err := mapToOccCustomerGroupConfig(value.(map[string]interface{}))
		if err != nil {
			t.Fatal(err)
		}
		if !reflect.DeepEqual(config, decoded) {
			t.Fatalf("config changed during round trip: got %#v, want %#v", decoded, config)
		}
	}
	assertConfig(t, resourceData.Get("config"))
	data := schema.TestResourceDataRaw(t, CapacityManagementOccCustomerGroupDataSource().Schema, map[string]interface{}{"occ_customer_group_id": "test-group"})
	response := oci.GetOccCustomerGroupResponse{OccCustomerGroup: model}
	if err := (&CapacityManagementOccCustomerGroupDataSourceCrud{D: data, Res: &response}).SetData(); err != nil {
		t.Fatal(err)
	}
	assertConfig(t, data.Get("config"))
	assertConfig(t, OccCustomerGroupSummaryToMap(oci.OccCustomerGroupSummary{Config: config})["config"])
	if !tfConfigEquivalent(`{"a":1,"b":true}`, `{ "b":true, "a":1 }`) {
		t.Fatal("equivalent config objects should not cause a diff")
	}
}

func tfConfigEquivalent(old, next string) bool {
	return CapacityManagementOccCustomerGroupResource().Schema["config"].DiffSuppressFunc("config.settings", old, next, nil)
}

func TestUnitOccCustomerGroupConfigRejectsNonObjects(t *testing.T) {
	for _, value := range []interface{}{`not-json`, `[]`, `null`, `true`, `12`, `"text"`, `{} {}`, 12} {
		if _, err := mapToOccCustomerGroupConfig(map[string]interface{}{"settings": value}); err == nil {
			t.Errorf("accepted invalid object %#v", value)
		}
	}
	if got, err := mapToOccCustomerGroupConfig(map[string]interface{}{}); err != nil || len(got) != 0 {
		t.Fatalf("empty map: %#v, %v", got, err)
	}
}

func TestUnitOccCustomerGroupConfigPreservesNumbers(t *testing.T) {
	config, err := mapToOccCustomerGroupConfig(map[string]interface{}{"settings": `{"limit":9007199254740993}`})
	if err != nil {
		t.Fatal(err)
	}
	got := config["settings"].(map[string]interface{})["limit"].(json.Number).String()
	if got != "9007199254740993" {
		t.Fatalf("numeric config lost precision: %s", got)
	}
}
