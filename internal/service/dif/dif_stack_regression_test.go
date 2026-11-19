// Copyright (c) 2017, 2026, Oracle and/or its affiliates. All rights reserved.
// Licensed under the Mozilla Public License v2.0

package dif

import (
	"context"
	"encoding/json"
	"net/http"
	"reflect"
	"strings"
	"testing"

	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	"github.com/hashicorp/terraform-plugin-sdk/v2/terraform"
)

func difTestAdbPayload(instanceID, reference string) map[string]interface{} {
	payload := map[string]interface{}{"instance_id": instanceID, "admin_password_id": "secret", "data_storage_size_in_tbs": 1, "db_version": "19c", "db_workload": "DW", "ecpu": 2}
	if reference != "" {
		payload["external_data_lake"] = []interface{}{map[string]interface{}{"adb_id": reference}}
	}
	return payload
}

func TestDifAdbAdditionIsInPlace(t *testing.T) {
	for _, name := range []string{"first", "first_with_reference", "additional"} {
		t.Run(name, func(t *testing.T) {
			before := difTestConfiguration("", nil)
			reference := ""
			if name == "first_with_reference" {
				reference = "external-adb"
			}
			after := difTestConfiguration("adb", difTestAdbPayload("tfnew", reference))
			if name == "additional" {
				before = difTestConfiguration("adb", difTestAdbPayload("tfexisting", ""))
				after["adb"] = []interface{}{difTestAdbPayload("tfexisting", ""), difTestAdbPayload("tfnew", "")}
			}
			after["add_service_trigger"] = 1
			if diagnostics := DifStackResource().Validate(terraform.NewResourceConfigRaw(after)); diagnostics.HasError() {
				t.Fatalf("invalid ADB fixture: %v", diagnostics)
			}
			_, diff, err := difTestDiff(t, before, after)
			if err != nil {
				t.Fatal(err)
			}
			if diff == nil || diff.RequiresNew() {
				t.Fatal("ADB addition must preserve the existing Stack")
			}
		})
	}
}

func TestDifAdbExternalDataLakeImmutability(t *testing.T) {
	for _, name := range []string{"change_reference", "add_reference", "legacy_ecpu_update"} {
		t.Run(name, func(t *testing.T) {
			before := difTestAdbPayload("tfadb", "before")
			after := difTestAdbPayload("tfadb", "after")
			if name == "add_reference" {
				before = difTestAdbPayload("tfadb", "")
			}
			if name == "legacy_ecpu_update" {
				after = difTestAdbPayload("tfadb", "before")
				after["ecpu"] = 4
			}
			_, diff, err := difTestDiff(t, difTestConfiguration("adb", before), difTestConfiguration("adb", after))
			if name == "legacy_ecpu_update" {
				if err != nil || diff == nil || diff.RequiresNew() {
					t.Fatalf("legacy ADB update must remain in place: %v", err)
				}
			} else if err == nil || !strings.Contains(err.Error(), "external_data_lake") {
				t.Fatalf("existing ADB reference edit must be rejected: %v", err)
			}
		})
	}
}

func TestDifObjectStorageAdditionIsInPlace(t *testing.T) {
	before := difTestConfiguration("", nil)
	delete(before, "objectstorage")
	before["services"] = []interface{}{"AIDATAPLATFORM"}
	before["stack_templates"] = []interface{}{"AISERVICES"}
	before["aidataplatform"] = []interface{}{map[string]interface{}{"instance_id": "tfaidp", "default_workspace_name": "tfws"}}
	after := difTestConfiguration("objectstorage", map[string]interface{}{"instance_id": "tfarchive", "object_versioning": "Enabled", "storage_tier": "Standard"})
	after["aidataplatform"] = before["aidataplatform"]
	after["services"] = []interface{}{"AIDATAPLATFORM", "OBJECTSTORAGE"}
	after["stack_templates"] = []interface{}{"AISERVICES", "DATALAKE"}
	after["add_service_trigger"] = 1
	_, diff, err := difTestDiff(t, before, after)
	if err != nil {
		t.Fatal(err)
	}
	if diff == nil || diff.RequiresNew() {
		t.Fatalf("ObjectStorage addition must preserve the Stack: %#v", diff)
	}
}

func TestDifObjectStorageExternalDataLakeImmutable(t *testing.T) {
	payload := func(bucket string) map[string]interface{} {
		return map[string]interface{}{"instance_id": "tfarchive", "object_versioning": "Enabled", "storage_tier": "Standard", "external_data_lake": []interface{}{map[string]interface{}{"bucket": bucket, "bucket_id": "bucket-id"}}}
	}
	_, _, err := difTestDiff(t, difTestConfiguration("objectstorage", payload("before")), difTestConfiguration("objectstorage", payload("after")))
	if err == nil {
		t.Fatal("existing external data lake edit must be rejected")
	}
}

func TestDifEmptyAddServiceRejected(t *testing.T) {
	before := difTestConfiguration("", nil)
	delete(before, "objectstorage")
	after := difTestConfiguration("", nil)
	after["add_service_trigger"] = 1
	data, _, err := difTestDiff(t, before, after)
	if err != nil {
		t.Fatal(err)
	}
	crud := &DifStackResourceCrud{}
	crud.D = data
	crud.Client = difTestClient(t, func(_ *http.Request, _ map[string]interface{}) { t.Fatal("empty AddService reached API") })
	err = crud.AddServiceWithContext(context.Background())
	if err == nil || !strings.Contains(err.Error(), "no new service instances") {
		t.Fatalf("expected empty action rejection, got %v", err)
	}
}

func TestDifKafkaUpdateOmitsImmutableShapeFields(t *testing.T) {
	for _, field := range []string{"node_count", "ocpu_count", "storage_size_in_gbs"} {
		t.Run(field, func(t *testing.T) {
			shape := map[string]interface{}{"node_count": 3, "node_shape": "VM.Standard.A1.Flex", "ocpu_count": 2, "storage_size_in_gbs": 50}
			next := map[string]interface{}{}
			for key, value := range shape {
				next[key] = value
			}
			next[field] = shape[field].(int) + 1
			before := difTestConfiguration("managedkafka", map[string]interface{}{"instance_id": "tfkafka", "broker_shape": []interface{}{shape}})
			after := difTestConfiguration("managedkafka", map[string]interface{}{"instance_id": "tfkafka", "broker_shape": []interface{}{next}})
			data, _, err := difTestDiff(t, before, after)
			if err != nil {
				t.Fatal(err)
			}
			crud := &DifStackResourceCrud{}
			crud.D = data
			update, err := crud.mapToManagedKafkaUpdateDetail("managedkafka.0.%s")
			if err != nil {
				t.Fatal(err)
			}
			raw, _ := json.Marshal(update.BrokerShape)
			got := map[string]interface{}{}
			if err = json.Unmarshal(raw, &got); err != nil {
				t.Fatal(err)
			}
			for key, value := range got {
				if value == nil {
					delete(got, key)
				}
			}
			want := map[string]interface{}{"nodeCount": float64(next["node_count"].(int)), "ocpuCount": float64(next["ocpu_count"].(int)), "storageSizeInGbs": float64(next["storage_size_in_gbs"].(int))}
			if !reflect.DeepEqual(got, want) {
				t.Fatalf("unexpected update JSON: %s", raw)
			}
			create, err := crud.mapToKafkaBrokerShape("managedkafka.0.broker_shape.0.%s")
			if err != nil || create.NodeShape == nil {
				t.Fatal("create shape must retain nodeShape")
			}
		})
	}
}

func TestDifScalingOmitsUnsetThresholds(t *testing.T) {
	for _, field := range []string{"target_cpu_threshold", "target_memory_threshold", "target_concurrency_threshold", "target_rps_threshold"} {
		t.Run(field, func(t *testing.T) {
			mode := map[string]string{"target_cpu_threshold": "CPU", "target_memory_threshold": "MEMORY", "target_concurrency_threshold": "CONCURRENCY", "target_rps_threshold": "REQUESTS_PER_SECOND"}[field]
			config := difTestConfiguration("enterpriseai", map[string]interface{}{"instance_id": "tfeai", "application": []interface{}{map[string]interface{}{"scaling_config": []interface{}{map[string]interface{}{"scaling_type": mode, "min_replica": 1, "max_replica": 1, field: 75}}}}})
			crud := &DifStackResourceCrud{}
			crud.D = schema.TestResourceDataRaw(t, DifStackResource().Schema, config)
			value, err := crud.mapToEnterpriseAiScalingConfig("enterpriseai.0.application.0.scaling_config.0.%s")
			if err != nil {
				t.Fatal(err)
			}
			raw, _ := json.Marshal(value)
			got := map[string]interface{}{}
			if err = json.Unmarshal(raw, &got); err != nil {
				t.Fatal(err)
			}
			thresholds := 0
			for key, value := range got {
				if strings.HasPrefix(key, "target") && value != nil {
					thresholds++
				}
			}
			if thresholds != 1 {
				t.Fatalf("unused thresholds in JSON: %s", raw)
			}
		})
	}
}
