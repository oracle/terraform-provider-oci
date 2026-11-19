// Copyright (c) 2017, 2026, Oracle and/or its affiliates. All rights reserved.
// Licensed under the Mozilla Public License v2.0

package dif

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"reflect"
	"strings"
	"testing"

	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	"github.com/hashicorp/terraform-plugin-sdk/v2/terraform"
	oci_common "github.com/oracle/oci-go-sdk/v65/common"
	oci_dif "github.com/oracle/oci-go-sdk/v65/dif"
)

func difTestConfiguration(block string, payload map[string]interface{}) map[string]interface{} {
	result := map[string]interface{}{"compartment_id": "compartment", "display_name": "tfstack",
		"services": []interface{}{"OBJECTSTORAGE"}, "stack_templates": []interface{}{"DATALAKE"},
		"objectstorage": []interface{}{map[string]interface{}{"instance_id": "base", "object_versioning": "Enabled", "storage_tier": "Standard"}}}
	if block != "" {
		result[block] = []interface{}{payload}
		if block != "objectstorage" {
			result["services"] = []interface{}{"OBJECTSTORAGE", difBlockToService[block]}
		}
		template := difServiceToTemplate[difBlockToService[block]]
		if template != "DATALAKE" {
			result["stack_templates"] = []interface{}{"DATALAKE", template}
		}
	}
	return result
}

func difTestDiff(t *testing.T, before, after map[string]interface{}) (*schema.ResourceData, *terraform.InstanceDiff, error) {
	t.Helper()
	resource := DifStackResource()
	data := schema.TestResourceDataRaw(t, resource.Schema, before)
	data.SetId("tfstack")
	state := data.State()
	diff, err := resource.Diff(context.Background(), state, terraform.NewResourceConfigRaw(after), nil)
	if err != nil {
		return nil, diff, err
	}
	data, err = schema.InternalMap(resource.Schema).Data(state, diff)
	return data, diff, err
}

func TestDifNewServiceAdditionsAreInPlace(t *testing.T) {
	for _, block := range []string{"cache", "dataintegration", "enterpriseai", "managedkafka", "opensearch", "postgresql"} {
		t.Run(block, func(t *testing.T) {
			payload := map[string]interface{}{"instance_id": "tfnew"}
			if block == "cache" {
				payload = map[string]interface{}{"clusters": []interface{}{map[string]interface{}{"instance_id": "tfnew", "subnet_id": "subnet"}}}
			}
			after := difTestConfiguration(block, payload)
			after["add_service_trigger"] = 1
			_, diff, err := difTestDiff(t, difTestConfiguration("", nil), after)
			if err != nil {
				t.Fatal(err)
			}
			if diff == nil || diff.RequiresNew() {
				t.Fatalf("%s addition must be an in-place Stack change: %#v", block, diff)
			}
		})
	}
}

func TestDifNewServiceImmutableChangesRejected(t *testing.T) {
	for _, test := range []struct {
		block, field string
		old, next    interface{}
	}{
		{"dataintegration", "subnet_id", "subnet1", "subnet2"},
		{"managedkafka", "kafka_version", "3.7", "3.8"},
		{"opensearch", "subnet_id", "subnet1", "subnet2"},
		{"postgresql", "db_version", "16", "17"},
	} {
		t.Run(test.block, func(t *testing.T) {
			before := difTestConfiguration(test.block, map[string]interface{}{"instance_id": "tfexisting", test.field: test.old})
			after := difTestConfiguration(test.block, map[string]interface{}{"instance_id": "tfexisting", test.field: test.next})
			_, _, err := difTestDiff(t, before, after)
			if err == nil {
				t.Fatal("immutable edit was accepted")
			}
		})
	}
}

type difTestDispatcher func(*http.Request) (*http.Response, error)

func (f difTestDispatcher) Do(request *http.Request) (*http.Response, error) { return f(request) }

type difTestSigner struct{}

func (difTestSigner) Sign(*http.Request) error { return nil }

func difTestClient(t *testing.T, capture func(*http.Request, map[string]interface{}), stacks ...string) *oci_dif.StackClient {
	t.Helper()
	return &oci_dif.StackClient{BaseClient: oci_common.BaseClient{
		Host: "https://dif.example.invalid", BasePath: "20250830", Signer: difTestSigner{}, UserAgent: "terraform-provider-oci-test",
		HTTPClient: difTestDispatcher(func(request *http.Request) (*http.Response, error) {
			response := &http.Response{StatusCode: 400, Header: http.Header{"Content-Type": []string{"application/json"}}, Request: request}
			if request.Method == http.MethodGet {
				response.StatusCode = 200
				if len(stacks) > 0 {
					response.Body = io.NopCloser(strings.NewReader(stacks[0]))
					return response, nil
				}
				response.Body = io.NopCloser(strings.NewReader("{\"id\":\"tfstack\",\"lifecycleState\":\"ACTIVE\",\"services\":[\"OBJECTSTORAGE\"],\"stackTemplates\":[\"DATALAKE\"],\"serviceDetails\":[{\"instanceId\":\"base\",\"serviceType\":\"OBJECTSTORAGE\"}]}"))
				return response, nil
			}
			var body map[string]interface{}
			if err := json.NewDecoder(request.Body).Decode(&body); err != nil {
				t.Fatal(err)
			}
			capture(request, body)
			response.Body = io.NopCloser(strings.NewReader("{\"code\":\"InvalidParameter\",\"message\":\"test request boundary\"}"))
			return response, nil
		}),
	}}
}

func TestDifArtifactRoutingAndPayloads(t *testing.T) {
	tests := []struct {
		block, key string
		payload    map[string]interface{}
	}{
		{"aidataplatform", "manifestObjectStoragePath", difTestPayload(t, `{"manifest_object_storage_path":"oci://bucket@namespace/manifest.json","workspaces":[{"name":"workspace","action":"CREATE","env_configs_object_storage_path":"oci://bucket@namespace/env.json","workspace_details":[{"default_catalog_name":"catalog","network":[{"subnet_id":"subnet","nsg_ids":["nsg"],"scan_details":[{"fqdn":"db.example","port":"1521"}]}]}]}],"catalogs":[{"catalog_name":"catalog","action":"CREATE","catalog_type":"EXTERNAL","source_type":"ALH","connection_details":[{"connection_properties":[{"db_user_name":"appuser","db_password_secret_id":"secret","private_workspace_name":"workspace"}],"dif_dependency":[{"service_type":"ADB","service_instance_id":"adb"}]}]}]}`)},
		{"dataintegration", "importRequest", difTestPayload(t, `{"import_request":[{"identifier":"APP","object_type":"APPLICATION","bucket_name":"bucket","file_name":"app.zip","import_conflict_resolution":[{"import_conflict_resolution_type":"DUPLICATE","duplicate_prefix":"TF","duplicate_suffix":"COPY"}],"are_data_asset_references_included":true,"backup_bucket_id":"backup"}],"update_task_schedules":[{"identifier":"APP","task_schedule_identifier":"SCHEDULE","params":[{"param_name":"input","param_value":"value","dif_dependency":[{"service_type":"OBJECTSTORAGE","service_instance_id":"base"}]}]}],"data_assets":[{"adb":[{"identifier":"ADB","type":"ADW","wallet_id":"wallet","wallet_password_id":"password","default_connection":"CONNECTION","connections":[{"connection_identifier":"CONNECTION","username":"app","password_id":"password","tns_alias":"high"}],"dif_dependencies":[{"service_type":"ADB","service_instance_id":"adb","service_id":"database"}]}],"objectstorage":[{"identifier":"BUCKET","connection_identifier":"OBJECTCONNECTION"}]}]}`)},
		{"enterpriseai", "application", map[string]interface{}{"artifact_application": []interface{}{map[string]interface{}{"container_uri": "image", "tag": "v1"}}}},
		{"managedkafka", "artifactObjectStoragePath", map[string]interface{}{"artifact_object_storage_path": "oci://bucket@namespace/topics.zip"}},
	}
	for _, test := range tests {
		t.Run(test.block, func(t *testing.T) {
			before := difTestConfiguration(test.block, map[string]interface{}{"instance_id": "tfservice"})
			payload := map[string]interface{}{"instance_id": "tfservice"}
			for key, value := range test.payload {
				payload[key] = value
			}
			after := difTestConfiguration(test.block, payload)
			after["deploy_artifacts_trigger"] = 1
			data, diff, err := difTestDiff(t, before, after)
			if err != nil {
				t.Fatal(err)
			}
			if diff.RequiresNew() {
				t.Fatal("artifact deployment must not replace Stack")
			}
			called := false
			crud := &DifStackResourceCrud{}
			crud.D = data
			crud.Client = difTestClient(t, func(request *http.Request, body map[string]interface{}) {
				called = true
				if !strings.HasSuffix(request.URL.Path, "/actions/deployArtifacts") {
					t.Fatalf("wrong action: %s", request.URL.Path)
				}
				services := body["services"].([]interface{})
				if len(services) != 1 || services[0] != difBlockToService[test.block] {
					t.Fatalf("unrelated service in artifact request: %#v", services)
				}
				entries := body[test.block].([]interface{})
				if len(entries) != 1 || entries[0].(map[string]interface{})[test.key] == nil {
					t.Fatalf("missing artifact payload: %#v", body)
				}
				difAssertPayload(t, payload, entries[0])
			})
			if err := crud.DeployArtifactsWithContext(context.Background()); err == nil {
				t.Fatal("expected request-boundary error")
			}
			if !called {
				t.Fatal("artifact request was silently skipped")
			}
		})
	}
}

func difTestPayload(t *testing.T, input string) map[string]interface{} {
	t.Helper()
	var result map[string]interface{}
	if err := json.Unmarshal([]byte(input), &result); err != nil {
		t.Fatal(err)
	}
	return result
}

func difAssertPayload(t *testing.T, wanted, actual interface{}) {
	t.Helper()
	switch want := wanted.(type) {
	case map[string]interface{}:
		got, ok := actual.(map[string]interface{})
		if !ok {
			t.Errorf("expected object, got %#v", actual)
			return
		}
		for key, value := range want {
			parts := strings.Split(key, "_")
			mapped := parts[0]
			for _, part := range parts[1:] {
				mapped += strings.ToUpper(part[:1]) + part[1:]
			}
			if key == "artifact_application" {
				mapped = "application"
			}
			if blocks, ok := value.([]interface{}); ok && len(blocks) == 1 {
				// Singleton nested structs are objects in the SDK JSON; lists remain lists.
				if _, object := got[mapped].(map[string]interface{}); object {
					difAssertPayload(t, blocks[0], got[mapped])
					continue
				}
			}
			difAssertPayload(t, value, got[mapped])
		}
	case []interface{}:
		got, ok := actual.([]interface{})
		if !ok || len(got) != len(want) {
			t.Errorf("list mismatch want=%#v got=%#v", want, actual)
			return
		}
		for i := range want {
			difAssertPayload(t, want[i], got[i])
		}
	default:
		if !reflect.DeepEqual(wanted, actual) {
			t.Errorf("payload value mismatch want=%#v got=%#v", wanted, actual)
			return
		}
	}
}

func difCachePayload(subnet string, users ...string) map[string]interface{} {
	children := []interface{}{}
	for _, user := range users {
		children = append(children, map[string]interface{}{"instance_id": user, "acl_string": "~* +@read", "authentication_mode": []interface{}{map[string]interface{}{"type": "IAM"}}, "status": "ON"})
	}
	return map[string]interface{}{"clusters": []interface{}{map[string]interface{}{"instance_id": "tfcache", "cluster_mode": "NONSHARDED", "subnet_id": subnet, "node_count": 1, "node_memory_in_gbs": 2.0, "software_version": "VALKEY_8_1"}}, "users": children}
}

func TestDifCacheNestedLifecycle(t *testing.T) {
	before := difTestConfiguration("cache", difCachePayload("subnet", "olduser"))
	after := difTestConfiguration("cache", difCachePayload("subnet", "olduser", "newuser"))
	after["add_service_trigger"] = 1
	data, diff, err := difTestDiff(t, before, after)
	if err != nil {
		t.Fatal(err)
	}
	if diff.RequiresNew() {
		t.Fatal("adding nested Cache user must not replace Stack")
	}
	add, remove, _ := scanStackChanges(data)
	if !add || remove {
		t.Fatalf("wrong Cache change classification add=%t remove=%t", add, remove)
	}
	called := false
	crud := &DifStackResourceCrud{}
	crud.D = data
	crud.Client = difTestClient(t, func(request *http.Request, body map[string]interface{}) {
		called = true
		if !strings.HasSuffix(request.URL.Path, "/actions/addService") {
			t.Fatal(request.URL.Path)
		}
		value := body["cache"].([]interface{})[0].(map[string]interface{})
		users := value["users"].([]interface{})
		if len(users) != 1 || users[0].(map[string]interface{})["instanceId"] != "newuser" {
			t.Fatalf("existing users resubmitted: %#v", users)
		}
		if clusters, ok := value["clusters"].([]interface{}); ok && len(clusters) > 0 {
			t.Fatal("existing cluster resubmitted")
		}
	}, `{"id":"tfstack","lifecycleState":"ACTIVE","services":["CACHE"],"stackTemplates":["DATALAKE"],"serviceDetails":[{"instanceId":"tfcache","serviceType":"CACHE","additionalDetails":{"usersAttached":[{"instanceId":"olduser"}]}}]}`)
	if err := crud.AddServiceWithContext(context.Background()); err == nil {
		t.Fatal("expected boundary error")
	}
	if !called {
		t.Fatal("Cache Add Service silently skipped")
	}
	immutable := difTestConfiguration("cache", difCachePayload("newsubnet", "olduser"))
	if _, _, err := difTestDiff(t, before, immutable); err == nil {
		t.Fatal("Cache immutable subnet change accepted")
	}
}

func TestDifInstanceRenameRejected(t *testing.T) {
	for _, block := range []string{"dataintegration", "enterpriseai", "managedkafka", "opensearch", "postgresql"} {
		t.Run(block, func(t *testing.T) {
			before := difTestConfiguration(block, map[string]interface{}{"instance_id": "old"})
			after := difTestConfiguration(block, map[string]interface{}{"instance_id": "new"})
			if _, _, err := difTestDiff(t, before, after); err == nil {
				t.Fatal("rename accepted without remote operation")
			}
		})
	}
}

func TestDifNewServiceIdentityIncludesServiceType(t *testing.T) {
	before := difTestConfiguration("", nil)
	after := difTestConfiguration("dataintegration", map[string]interface{}{"instance_id": "base", "is_private_network_enabled": false})
	after["add_service_trigger"] = 1
	data, _, err := difTestDiff(t, before, after)
	if err != nil {
		t.Fatal(err)
	}
	called := false
	crud := &DifStackResourceCrud{}
	crud.D = data
	crud.Client = difTestClient(t, func(request *http.Request, body map[string]interface{}) {
		called = true
		items, ok := body["dataintegration"].([]interface{})
		if !ok || len(items) != 1 || items[0].(map[string]interface{})["instanceId"] != "base" {
			t.Errorf("new service incorrectly treated as existing: %#v", body)
		}
	})
	if err := crud.AddServiceWithContext(context.Background()); err == nil {
		t.Fatal("expected boundary error")
	}
	if !called {
		t.Fatal("new service with same logical id as other service skipped")
	}
}

func TestDifEnterpriseAiRequiredUpdateFields(t *testing.T) {
	payload := func(value, storage string) map[string]interface{} {
		return map[string]interface{}{"instance_id": "tfeai", "application": []interface{}{map[string]interface{}{"environment_variables": []interface{}{map[string]interface{}{"name": "ENV", "type": "PLAINTEXT", "value": value}}, "storage_configs": []interface{}{map[string]interface{}{"environment_variable_key": "DATA", "storage_id": storage}}}}}
	}
	data, _, err := difTestDiff(t, difTestConfiguration("enterpriseai", payload("old", "oldstorage")), difTestConfiguration("enterpriseai", payload("new", "newstorage")))
	if err != nil {
		t.Fatal(err)
	}
	called := false
	crud := &DifStackResourceCrud{}
	crud.D = data
	crud.Client = difTestClient(t, func(request *http.Request, body map[string]interface{}) {
		called = true
		value := body["enterpriseai"].([]interface{})[0].(map[string]interface{})["application"].(map[string]interface{})
		env := value["environmentVariables"].([]interface{})[0].(map[string]interface{})
		storage := value["storageConfigs"].([]interface{})[0].(map[string]interface{})
		if env["name"] != "ENV" || env["type"] != "PLAINTEXT" || env["value"] != "new" {
			t.Fatalf("required environment context lost: %#v", env)
		}
		if storage["environmentVariableKey"] != "DATA" || storage["storageId"] != "newstorage" {
			t.Fatalf("required storage context lost: %#v", storage)
		}
	})
	if err := crud.UpdateWithContext(context.Background()); err == nil {
		t.Fatal("expected boundary error")
	}
	if !called {
		t.Fatal("EAI update skipped")
	}
}

func TestDifLegacyInstanceUpdateIsolation(t *testing.T) {
	before := difTestConfiguration("adb", map[string]interface{}{"instance_id": "first", "ecpu": 1})
	before["adb"] = []interface{}{map[string]interface{}{"instance_id": "first", "ecpu": 1}, map[string]interface{}{"instance_id": "second", "ecpu": 1}}
	after := difTestConfiguration("adb", map[string]interface{}{"instance_id": "first", "ecpu": 2})
	after["adb"] = []interface{}{map[string]interface{}{"instance_id": "first", "ecpu": 2}, map[string]interface{}{"instance_id": "second", "ecpu": 1}}
	data, _, err := difTestDiff(t, before, after)
	if err != nil {
		t.Fatal(err)
	}
	called := false
	crud := &DifStackResourceCrud{}
	crud.D = data
	crud.Client = difTestClient(t, func(request *http.Request, body map[string]interface{}) {
		called = true
		items := body["adb"].([]interface{})
		if len(items) != 1 || items[0].(map[string]interface{})["instanceId"] != "first" {
			t.Errorf("unchanged instance included: %#v", items)
		}
	})
	if err := crud.UpdateWithContext(context.Background()); err == nil {
		t.Fatal("expected boundary error")
	}
	if !called {
		t.Fatal("update skipped")
	}
	artifact := difTestConfiguration("adb", map[string]interface{}{"instance_id": "first", "ecpu": 1, "artifact_object_storage_path": "oci://bucket@namespace/artifact.zip"})
	artifact["adb"] = []interface{}{map[string]interface{}{"instance_id": "first", "ecpu": 1, "artifact_object_storage_path": "oci://bucket@namespace/artifact.zip"}, map[string]interface{}{"instance_id": "second", "ecpu": 1}}
	artifact["deploy_artifacts_trigger"] = 1
	data, _, err = difTestDiff(t, before, artifact)
	if err != nil {
		t.Fatal(err)
	}
	crud.D = data
	called = false
	if err := crud.UpdateWithContext(context.Background()); err != nil {
		t.Fatal(err)
	}
	if called {
		t.Fatal("artifact-only diff invoked UpdateStack")
	}
}

func TestDifCacheRefreshDropsAbsentChildren(t *testing.T) {
	payload := difCachePayload("subnet", "olduser", "absentuser")
	payload["clusters"] = append(payload["clusters"].([]interface{}), map[string]interface{}{"instance_id": "absentcluster", "cluster_mode": "NONSHARDED", "subnet_id": "subnet", "node_count": 1, "node_memory_in_gbs": 2.0, "software_version": "VALKEY_8_1"})
	data := schema.TestResourceDataRaw(t, DifStackResource().Schema, difTestConfiguration("cache", payload))
	cluster, user, service := "tfcache", "olduser", "CACHE"
	crud := &DifStackResourceCrud{InRefresh: true, Res: &oci_dif.Stack{ServiceDetails: []oci_dif.ServiceDetailResponse{{InstanceId: &cluster, ServiceType: &service, AdditionalDetails: &oci_dif.AdditionalDetails{UsersAttached: []oci_dif.CacheUserAttachmentDetails{{InstanceId: &user}}}}}}}
	crud.D = data
	if err := crud.SetData(); err != nil {
		t.Fatal(err)
	}
	children := cacheIdentityBlocks(data.Get("cache"))
	if len(children) != 2 || children["clusters#tfcache"] == nil || children["users#olduser"] == nil {
		t.Fatalf("refresh retained absent children or lost existing config: %#v", children)
	}
	if children["users#olduser"]["acl_string"] != "~* +@read" {
		t.Fatal("refresh discarded saved ACL")
	}
}

func TestDifClusterCreateBranches(t *testing.T) {
	for _, test := range []struct {
		block   string
		payload map[string]interface{}
		invalid bool
	}{
		{"oke", map[string]interface{}{"instance_id": "tfoke", "namespace_name": "ns", "cluster_id": "cluster"}, false},
		{"oke", map[string]interface{}{"instance_id": "tfoke", "namespace_name": "ns", "new_oke_details": []interface{}{map[string]interface{}{"vcn_id": "vcn", "kubernetes_version": "v1.34"}}}, false},
		{"omk", map[string]interface{}{"instance_id": "tfomk", "namespace_name": "ns", "cluster_id": "cluster", "cluster_namespace_id": "namespace"}, false},
		{"omk", map[string]interface{}{"instance_id": "tfomk", "new_omk_details": []interface{}{map[string]interface{}{"cluster_namespace_profile_version_id": "profile", "namespace_annotations": []interface{}{map[string]interface{}{"key": "key", "value": "value"}}}}}, false},
		{"oke", map[string]interface{}{"instance_id": "tfoke", "namespace_name": "ns"}, true},
		{"omk", map[string]interface{}{"instance_id": "tfomk"}, true},
	} {
		config := difTestConfiguration(test.block, test.payload)
		resource := DifStackResource()
		diagnostics := resource.Validate(terraform.NewResourceConfigRaw(config))
		if diagnostics.HasError() && !test.invalid {
			t.Fatalf("%s valid branch failed schema validation: %#v", test.block, diagnostics)
		}
		_, err := resource.Diff(context.Background(), nil, terraform.NewResourceConfigRaw(config), nil)
		if (err != nil) != test.invalid {
			t.Fatalf("%s branch invalid=%t error=%v", test.block, test.invalid, err)
		}
		if !test.invalid {
			config["add_service_trigger"] = 1
			_, addition, err := difTestDiff(t, difTestConfiguration("", nil), config)
			if err != nil {
				t.Fatal(err)
			}
			if addition.RequiresNew() {
				t.Fatalf("%s Add Service cluster branch replaces Stack", test.block)
			}
		}
	}
}

func TestDifOkeHelmDeploymentAndNodePoolSelector(t *testing.T) {
	before := difTestConfiguration("oke", map[string]interface{}{"instance_id": "tfoke", "namespace_name": "ns", "cluster_id": "cluster"})
	after := difTestConfiguration("oke", map[string]interface{}{"instance_id": "tfoke", "namespace_name": "ns", "cluster_id": "cluster", "action": "CREATE", "helm_chart_details": []interface{}{map[string]interface{}{"release_name": "release", "image_url": "oci://registry/chart:1"}}})
	after["deploy_artifacts_trigger"] = 1
	data, diff, err := difTestDiff(t, before, after)
	if err != nil {
		t.Fatal(err)
	}
	if diff.RequiresNew() {
		t.Fatal("Helm deploy replaces Stack")
	}
	called := false
	crud := &DifStackResourceCrud{}
	crud.D = data
	crud.Client = difTestClient(t, func(request *http.Request, body map[string]interface{}) {
		called = true
		entry := body["oke"].([]interface{})[0].(map[string]interface{})
		if entry["action"] != "CREATE" || entry["helmChartDetails"].([]interface{})[0].(map[string]interface{})["releaseName"] != "release" {
			t.Errorf("Helm payload lost: %#v", entry)
		}
	})
	if err := crud.DeployArtifactsWithContext(context.Background()); err == nil {
		t.Fatal("expected boundary error")
	}
	if !called {
		t.Fatal("Helm-only deploy skipped")
	}
	oldPool := difTestConfiguration("oke", map[string]interface{}{"instance_id": "tfoke", "namespace_name": "ns", "new_oke_details": []interface{}{map[string]interface{}{"vcn_id": "vcn", "kubernetes_version": "v1.34", "node_pools": []interface{}{map[string]interface{}{"node_pool_name": "pool", "size": 1}}}}})
	newPool := difTestConfiguration("oke", map[string]interface{}{"instance_id": "tfoke", "namespace_name": "ns", "new_oke_details": []interface{}{map[string]interface{}{"vcn_id": "vcn", "kubernetes_version": "v1.34", "node_pools": []interface{}{map[string]interface{}{"node_pool_name": "pool", "size": 2}}}}})
	data, _, err = difTestDiff(t, oldPool, newPool)
	if err != nil {
		t.Fatal(err)
	}
	crud.D = data
	update, err := crud.mapToOkeNodePoolUpdateDetails("oke.0.new_oke_details.0.node_pools.0.%s")
	if err != nil {
		t.Fatal(err)
	}
	if update.NodePoolName == nil || *update.NodePoolName != "pool" || update.Size == nil || *update.Size != 2 {
		t.Fatalf("node-pool selector lost: %#v", update)
	}
}

func TestDifPostgresqlUnknownComputedField(t *testing.T) {
	before := difTestConfiguration("postgresql", map[string]interface{}{"instance_id": "tfpg", "db_version": "17", "config_id": "config", "network_details": []interface{}{map[string]interface{}{"subnet_id": "subnet", "is_reader_endpoint_enabled": false}}})
	// Terraform SDK's hcl2shim unknown-value sentinel.
	after := difTestConfiguration("postgresql", map[string]interface{}{"instance_id": "tfpg", "db_version": "17", "config_id": "74D93920-ED26-11E3-AC10-0800200C9A66", "network_details": []interface{}{map[string]interface{}{"subnet_id": "subnet", "is_reader_endpoint_enabled": true}}})
	if _, _, err := difTestDiff(t, before, after); err != nil {
		t.Fatalf("unknown computed config_id must be deferred until known: %v", err)
	}
}
