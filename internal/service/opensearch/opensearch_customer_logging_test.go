// Copyright (c) 2026, Oracle and/or its affiliates.
// Licensed under the Mozilla Public License v2.0

package opensearch

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"testing"

	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	"github.com/hashicorp/terraform-plugin-sdk/v2/terraform"
	"github.com/oracle/oci-go-sdk/v65/common"
	oci_opensearch "github.com/oracle/oci-go-sdk/v65/opensearch"
	"github.com/oracle/terraform-provider-oci/internal/tfresource"
)

func TestOpensearchCustomerLoggingUpdateRequests(t *testing.T) {
	const retention = "logging_config.0.open_search_logging_config.0.log_retention_days"
	for _, pipeline := range []bool{false, true} {
		name := "cluster"
		resourceSchema := OpensearchOpensearchClusterResource().Schema
		if pipeline {
			name = "pipeline"
			resourceSchema = OpensearchOpensearchClusterPipelineResource().Schema
		}
		t.Run(name, func(t *testing.T) {
			updates := []string{"unrelated", "retention", "disable"}
			if pipeline {
				updates = append(updates, "configuration")
			} else {
				updates = append(updates, "enable_secured")
			}
			for _, update := range updates {
				loggingChanged := update == "retention" || update == "disable" || update == "enable_secured"
				name := "unrelated_update_omits_logging"
				diff := map[string]*terraform.ResourceAttrDiff{"display_name": {Old: "before", New: "after"}}
				if loggingChanged {
					name = "retention_only_update_omits_unchanged_tags"
					diff = map[string]*terraform.ResourceAttrDiff{retention: {Old: "10", New: "11"}}
				}
				if update == "configuration" {
					name = "configuration_update_omits_logging"
					diff = map[string]*terraform.ResourceAttrDiff{"pipeline_configuration_body": {Old: "pipeline: {}", New: "updated-pipeline: {}"}}
				}
				if update == "disable" {
					name = "disable_sends_empty_sink_list"
					diff = map[string]*terraform.ResourceAttrDiff{
						"logging_config.0.open_search_logging_config.#": {Old: "1", New: "0"},
						retention: {Old: "10", NewRemoved: true},
					}
				}
				if update == "enable_secured" {
					name = "enable_logging_on_existing_secured_cluster"
					diff = map[string]*terraform.ResourceAttrDiff{
						"logging_config.0.open_search_logging_config.#": {Old: "0", New: "1"},
						retention: {New: "11"},
					}
				}
				t.Run(name, func(t *testing.T) {
					attributes := map[string]string{
						"display_name": "before", "logging_config.#": "1", "logging_config.0.open_search_logging_config.#": "1", retention: "10",
						"freeform_tags.%": "1", "freeform_tags.test": "value", "defined_tags.%": "1", "defined_tags.test.key": "value",
					}
					if update == "enable_secured" {
						delete(attributes, retention)
						attributes["logging_config.0.open_search_logging_config.#"] = "0"
						attributes["security_mode"] = "ENFORCING"
						attributes["software_version"] = "2.11.0"
						attributes["security_master_user_auth_details.#"] = "1"
						attributes["security_master_user_auth_details.0.user_details.#"] = "1"
						attributes["security_master_user_auth_details.0.user_details.0.username"] = "opensearch-admin"
						attributes["security_master_user_auth_details.0.user_details.0.password_details.#"] = "1"
						attributes["security_master_user_auth_details.0.user_details.0.password_details.0.source_type"] = "OCI_VAULT_SECRET"
						attributes["security_master_user_auth_details.0.user_details.0.password_details.0.vault_secret_id"] = "test-vault-secret"
					}
					if pipeline {
						for key, value := range map[string]string{
							"data_prepper_configuration_body": "source_coordination: {}",
							"pipeline_configuration_body":     "pipeline: {}",
							"memory_gb":                       "8", "node_count": "1", "ocpu_count": "1", "node_shape": "VM.Standard.A1.Flex",
							"nsg_id": "test-nsg", "subnet_id": "test-subnet", "subnet_compartment_id": "test-compartment",
							"vcn_id": "test-vcn", "vcn_compartment_id": "test-compartment",
						} {
							attributes[key] = value
						}
					}
					data, err := schema.InternalMap(resourceSchema).Data(&terraform.InstanceState{ID: "test-resource", Attributes: attributes}, &terraform.InstanceDiff{Attributes: diff})
					if err != nil {
						t.Fatal(err)
					}
					ctx, cancel := context.WithCancel(context.Background())
					defer cancel()
					var payload []byte
					base := common.BaseClient{Host: "https://example.invalid", UserAgent: "logging-unit-test", Interceptor: func(request *http.Request) error {
						if request.Method != http.MethodPut {
							t.Fatalf("unexpected method %s", request.Method)
						}
						payload, err = io.ReadAll(request.Body)
						if err != nil {
							t.Fatal(err)
						}
						cancel()
						return context.Canceled
					}}
					if pipeline {
						crud := OpensearchOpensearchClusterPipelineResourceCrud{BaseCrud: tfresource.BaseCrud{D: data}, Client: &oci_opensearch.OpensearchClusterPipelineClient{BaseClient: base}}
						err = crud.UpdateWithContext(ctx)
					} else {
						crud := OpensearchOpensearchClusterResourceCrud{BaseCrud: tfresource.BaseCrud{D: data}, Client: &oci_opensearch.OpensearchClusterClient{BaseClient: base}}
						if loggingChanged && !crud.UpdateConditionMet() {
							t.Fatal("retention-only change does not trigger a cluster update")
						}
						err = crud.UpdateWithContext(ctx)
					}
					if err == nil || len(payload) == 0 {
						t.Fatalf("expected intercepted update request; error=%v payload=%s", err, payload)
					}
					var body map[string]json.RawMessage
					if err := json.Unmarshal(payload, &body); err != nil {
						t.Fatal(err)
					}
					if pipeline {
						wantName, wantFields := `"before"`, 2
						if update == "unrelated" {
							wantName, wantFields = `"after"`, 1
						}
						if string(body["displayName"]) != wantName || len(body) != wantFields {
							t.Fatalf("pipeline update must contain its required name and only changed settings: %s", payload)
						}
					}
					if update == "enable_secured" && (string(body["displayName"]) != `"before"` || len(body) != 2) {
						t.Fatalf("secured cluster logging update must send only loggingConfig and the required displayName: %s", payload)
					}
					logging, hasLogging := body["loggingConfig"]
					if hasLogging != loggingChanged {
						t.Fatalf("loggingConfig presence=%t, want %t; body=%s", hasLogging, loggingChanged, payload)
					}
					if loggingChanged {
						var config oci_opensearch.LoggingConfig
						if err := json.Unmarshal(logging, &config); err != nil {
							t.Fatal(err)
						}
						if update == "disable" {
							var fields map[string]json.RawMessage
							if err := json.Unmarshal(logging, &fields); err != nil {
								t.Fatal(err)
							}
							if string(fields["openSearchLoggingConfig"]) != "[]" {
								t.Fatalf("disable must send an explicit empty sink list: %s", logging)
							}
						} else if len(config.OpenSearchLoggingConfig) != 1 || config.OpenSearchLoggingConfig[0].LogRetentionDays == nil || *config.OpenSearchLoggingConfig[0].LogRetentionDays != 11 {
							t.Fatalf("incorrect retention request: %s", logging)
						}
						for _, field := range []string{"definedTags", "freeformTags"} {
							if _, ok := body[field]; ok {
								t.Fatalf("logging-only request contains unchanged %s: %s", field, payload)
							}
						}
					}
				})
			}
		})
	}
}
