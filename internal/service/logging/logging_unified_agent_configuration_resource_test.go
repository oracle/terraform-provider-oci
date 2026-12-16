// Copyright (c) 2026, Oracle and/or its affiliates. All rights reserved.
// Licensed under the Mozilla Public License v2.0

package logging

import (
	"context"
	"reflect"
	"testing"

	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	"github.com/hashicorp/terraform-plugin-sdk/v2/terraform"
	"github.com/oracle/oci-go-sdk/v65/common"
	oci_logging "github.com/oracle/oci-go-sdk/v65/logging"

	"github.com/oracle/terraform-provider-oci/internal/tfresource"
)

func TestUnitUnifiedAgentWindowsSourceUpdate(t *testing.T) {
	for _, tc := range []struct {
		name     string
		channels []string
	}{
		{name: "rename with unchanged channels", channels: []string{"System"}},
		{name: "rename with changed channels", channels: []string{"System", "Application"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			resource := LoggingUnifiedAgentConfigurationResource()
			config := func(name string, channels []string) map[string]interface{} {
				channelValues := make([]interface{}, len(channels))
				for i, channel := range channels {
					channelValues[i] = channel
				}
				return map[string]interface{}{
					"compartment_id": "test-compartment", "description": "test", "display_name": "test", "is_enabled": true,
					"service_configuration": []interface{}{map[string]interface{}{
						"configuration_type": "LOGGING",
						"destination":        []interface{}{map[string]interface{}{"log_object_id": "test-log"}},
						"sources": []interface{}{map[string]interface{}{
							"source_type": "WINDOWS_EVENT_LOG", "name": name, "channels": channelValues,
						}},
					}},
				}
			}
			prior := schema.TestResourceDataRaw(t, resource.Schema, config("original", []string{"System"}))
			prior.SetId("test-config")
			state := prior.State()
			diff, err := resource.Diff(context.Background(), state, terraform.NewResourceConfigRaw(config("renamed", tc.channels)), nil)
			if err != nil {
				t.Fatal(err)
			}
			if diff == nil || diff.Empty() {
				t.Fatal("expected a source update")
			}
			if diff.RequiresNew() {
				t.Fatal("Windows source update must not replace the configuration")
			}
			data, err := schema.InternalMap(resource.Schema).Data(state, diff)
			if err != nil {
				t.Fatal(err)
			}
			if data.HasChange("service_configuration.0.sources.0.channels") != (len(tc.channels) > 1) {
				t.Fatal("unexpected channels diff")
			}
			crud := LoggingUnifiedAgentConfigurationResourceCrud{BaseCrud: tfresource.BaseCrud{D: data}}
			configuration, err := crud.mapToUnifiedAgentServiceConfigurationDetails("service_configuration.0.%s")
			if err != nil {
				t.Fatal(err)
			}
			source := configuration.(oci_logging.UnifiedAgentLoggingConfiguration).Sources[0].(oci_logging.UnifiedAgentWindowsEventSource)
			if source.Name == nil || *source.Name != "renamed" || !reflect.DeepEqual(source.Channels, tc.channels) {
				t.Fatalf("unexpected Windows source: %+v", source)
			}
			request := oci_logging.UpdateUnifiedAgentConfigurationRequest{
				UnifiedAgentConfigurationId:            common.String("test-config"),
				UpdateUnifiedAgentConfigurationDetails: oci_logging.UpdateUnifiedAgentConfigurationDetails{ServiceConfiguration: configuration},
			}
			if _, err := request.HTTPRequest("PUT", "/unifiedAgentConfigurations/{unifiedAgentConfigurationId}", nil, nil); err != nil {
				t.Fatalf("cannot build update request: %v", err)
			}
		})
	}
}

func TestUnitUnifiedAgentConfigurationSystemTags(t *testing.T) {
	tags := map[string]map[string]interface{}{"orcl-cloud": {"free-tier-retained": "true"}}
	want := map[string]interface{}{"orcl-cloud.free-tier-retained": "true"}
	configuration := oci_logging.UnifiedAgentConfiguration{Id: common.String("test-config"), SystemTags: tags}

	t.Run("resource", func(t *testing.T) {
		data := schema.TestResourceDataRaw(t, LoggingUnifiedAgentConfigurationResource().Schema, nil)
		crud := LoggingUnifiedAgentConfigurationResourceCrud{
			BaseCrud: tfresource.BaseCrud{D: data}, Res: &configuration,
		}
		if err := crud.SetData(); err != nil {
			t.Fatal(err)
		}
		if got := data.Get("system_tags"); !reflect.DeepEqual(got, want) {
			t.Fatalf("system tags lost from resource state: got %#v, want %#v", got, want)
		}
	})

	t.Run("singular data source", func(t *testing.T) {
		data := schema.TestResourceDataRaw(t, LoggingUnifiedAgentConfigurationDataSource().Schema, nil)
		crud := LoggingUnifiedAgentConfigurationDataSourceCrud{
			D: data, Res: &oci_logging.GetUnifiedAgentConfigurationResponse{UnifiedAgentConfiguration: configuration},
		}
		if err := crud.SetData(); err != nil {
			t.Fatal(err)
		}
		if got := data.Get("system_tags"); !reflect.DeepEqual(got, want) {
			t.Fatalf("system tags lost from data source state: got %#v, want %#v", got, want)
		}
	})

	t.Run("list data source", func(t *testing.T) {
		data := schema.TestResourceDataRaw(t, LoggingUnifiedAgentConfigurationsDataSource().Schema, nil)
		crud := LoggingUnifiedAgentConfigurationsDataSourceCrud{
			D: data, Res: &oci_logging.ListUnifiedAgentConfigurationsResponse{
				UnifiedAgentConfigurationCollection: oci_logging.UnifiedAgentConfigurationCollection{
					Items: []oci_logging.UnifiedAgentConfigurationSummary{{Id: common.String("test-config"), SystemTags: tags}},
				},
			},
		}
		if err := crud.SetData(); err != nil {
			t.Fatal(err)
		}
		if got := data.Get("unified_agent_configuration_collection.0.items.0.system_tags"); !reflect.DeepEqual(got, want) {
			t.Fatalf("system tags lost from collection state: got %#v, want %#v", got, want)
		}
	})
}
