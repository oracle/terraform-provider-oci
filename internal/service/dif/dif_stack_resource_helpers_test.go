// Copyright (c) 2017, 2024, Oracle and/or its affiliates. All rights reserved.
// Licensed under the Mozilla Public License v2.0

package dif

import (
	"maps"
	"reflect"
	"testing"

	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	oci_dif "github.com/oracle/oci-go-sdk/v65/dif"
)

func TestDifAllServicesPreserveConfiguredStateOnRefresh(t *testing.T) {
	for block, service := range difBlockToService {
		t.Run(block, func(t *testing.T) {
			payload := map[string]interface{}{"instance_id": "tfservice"}
			if block == "cache" {
				payload = map[string]interface{}{"users": []interface{}{map[string]interface{}{"instance_id": "tfuser", "acl_string": "~* +@read", "status": "ON"}}}
			}
			data := schema.TestResourceDataRaw(t, DifStackResource().Schema, map[string]interface{}{block: []interface{}{payload}})
			before := data.Get(block)
			id := "tfservice"
			user := "tfuser"
			crud := &DifStackResourceCrud{Res: &oci_dif.Stack{ServiceDetails: []oci_dif.ServiceDetailResponse{{InstanceId: &id, ServiceType: &service, AdditionalDetails: &oci_dif.AdditionalDetails{UsersAttached: []oci_dif.CacheUserAttachmentDetails{{InstanceId: &user}}}}}}, InRefresh: true}
			crud.D = data
			if err := crud.SetData(); err != nil {
				t.Fatal(err)
			}
			if !reflect.DeepEqual(before, data.Get(block)) {
				t.Fatalf("%s configuration changed during refresh: before=%#v after=%#v", block, before, data.Get(block))
			}
		})
	}
}

func TestDifAllServicesHaveTemplateMapping(t *testing.T) {
	for block, service := range difBlockToService {
		if difServiceToTemplate[service] == "" {
			t.Errorf("%s has no template", block)
		}
	}
}

func TestDifResourceSchemaValid(t *testing.T) {
	if err := DifStackResource().InternalValidate(nil, true); err != nil {
		t.Fatal(err)
	}
}

func TestDifLegacyNamespaceSchema(t *testing.T) {
	for _, block := range []string{"oke", "omk"} {
		fields := DifStackResource().Schema[block].Elem.(*schema.Resource).Schema
		if fields["namespace_name"] == nil || fields["namespace"] != nil {
			t.Errorf("%s must retain namespace_name", block)
		}
	}
}

func TestHasPostgresqlArtifactDeployment(t *testing.T) {
	tests := []struct {
		name string
		item map[string]interface{}
		want bool
	}{
		{name: "empty", item: map[string]interface{}{}, want: false},
		{name: "empty path", item: map[string]interface{}{"artifact_object_storage_path": ""}, want: false},
		{name: "path", item: map[string]interface{}{"artifact_object_storage_path": "oci://bucket@namespace/artifact.zip"}, want: true},
		{name: "credentials", item: map[string]interface{}{"db_credentials": []interface{}{map[string]interface{}{"user_name": "admin"}}}, want: true},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			if got := hasPostgresqlArtifactDeployment(test.item); got != test.want {
				t.Fatalf("hasPostgresqlArtifactDeployment() = %t, want %t", got, test.want)
			}
		})
	}
}

func TestPostgresqlArtifactSubnetID(t *testing.T) {
	postgresql := []interface{}{map[string]interface{}{
		"artifact_object_storage_path": "oci://bucket@namespace/artifact.zip",
		"network_details": []interface{}{map[string]interface{}{
			"subnet_id": "ocid1.subnet.test",
		}},
	}}
	got := postgresqlArtifactSubnetID(postgresql)
	if got == nil || *got != "ocid1.subnet.test" {
		t.Fatalf("postgresqlArtifactSubnetID() = %v, want ocid1.subnet.test", got)
	}

	postgresql[0].(map[string]interface{})["artifact_object_storage_path"] = ""
	if got := postgresqlArtifactSubnetID(postgresql); got != nil {
		t.Fatalf("postgresqlArtifactSubnetID() without artifact = %q, want nil", *got)
	}
}

func TestDifStackPostgresqlArtifactSchema(t *testing.T) {
	resource := DifStackResource()
	postgresql := resource.Schema["postgresql"].Elem.(*schema.Resource)
	if postgresql.Schema["artifact_object_storage_path"] == nil {
		t.Fatal("postgresql artifact_object_storage_path is not exposed")
	}
	if postgresql.Schema["db_credentials"] == nil {
		t.Fatal("postgresql db_credentials is not exposed")
	}
	for _, field := range []string{"credentials", "db_version", "network_details", "config_id", "node_count", "node_details"} {
		if postgresql.Schema[field].ForceNew {
			t.Fatalf("postgresql %s must allow Add Service without replacing the Stack", field)
		}
	}
}

func TestTerraformCollectionList(t *testing.T) {
	set := schema.NewSet(schema.HashString, []interface{}{"CACHE", "POSTGRESQL"})
	if got := terraformCollectionList(set); len(got) != 2 {
		t.Fatalf("terraformCollectionList(set) returned %d items, want 2", len(got))
	}

	slice := []interface{}{"DATALAKE"}
	if got := terraformCollectionList(slice); len(got) != 1 {
		t.Fatalf("terraformCollectionList(slice) returned %d items, want 1", len(got))
	}
}

func TestSetDataPreservesCacheAndPostgresqlWhenGetOmitsPayloads(t *testing.T) {
	data := schema.TestResourceDataRaw(t, DifStackResource().Schema, map[string]interface{}{
		"cache": []interface{}{map[string]interface{}{
			"clusters": []interface{}{map[string]interface{}{"instance_id": "tfcache"}},
			"users":    []interface{}{map[string]interface{}{"instance_id": "tfuser"}},
		}},
		"postgresql": []interface{}{map[string]interface{}{
			"instance_id": "tfpg",
		}},
	})
	crud := &DifStackResourceCrud{Res: &oci_dif.Stack{}}
	crud.D = data

	if err := crud.SetData(); err != nil {
		t.Fatalf("SetData() error: %v", err)
	}
	if got := data.Get("cache").([]interface{}); len(got) != 1 {
		t.Fatalf("cache block count = %d, want 1", len(got))
	}
	if got := data.Get("postgresql").([]interface{}); len(got) != 1 {
		t.Fatalf("postgresql block count = %d, want 1", len(got))
	}
}

func TestShouldIncludeCacheShardCount(t *testing.T) {
	tests := []struct {
		name       string
		mode       string
		shardCount int
		want       bool
	}{
		{name: "nonsharded computed zero", mode: "NONSHARDED", shardCount: 0, want: false},
		{name: "nonsharded positive", mode: "NONSHARDED", shardCount: 2, want: false},
		{name: "sharded zero", mode: "SHARDED", shardCount: 0, want: false},
		{name: "sharded positive", mode: "SHARDED", shardCount: 2, want: true},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			if got := shouldIncludeCacheShardCount(test.mode, test.shardCount); got != test.want {
				t.Fatalf("shouldIncludeCacheShardCount(%q, %d) = %t, want %t", test.mode, test.shardCount, got, test.want)
			}
		})
	}
}

func TestPostgresqlImmutableChange(t *testing.T) {
	base := map[string]interface{}{
		"credentials":  []interface{}{map[string]interface{}{"username": "aips_admin", "secret_id": "secret"}},
		"db_version":   "17",
		"config_id":    "config",
		"node_count":   1,
		"node_details": []interface{}{},
		"network_details": []interface{}{map[string]interface{}{
			"subnet_id":                      "subnet",
			"primary_db_endpoint_private_ip": "",
			"is_reader_endpoint_enabled":     false,
		}},
	}
	readerUpdate := maps.Clone(base)
	readerUpdate["network_details"] = []interface{}{map[string]interface{}{
		"subnet_id":                      "subnet",
		"primary_db_endpoint_private_ip": "",
		"is_reader_endpoint_enabled":     true,
	}}
	if field := postgresqlImmutableChange(base, readerUpdate); field != "" {
		t.Fatalf("reader endpoint update reported immutable field %s", field)
	}
	versionUpdate := maps.Clone(base)
	versionUpdate["db_version"] = "16"
	if field := postgresqlImmutableChange(base, versionUpdate); field != "db_version" {
		t.Fatalf("immutable field = %q, want db_version", field)
	}
}
