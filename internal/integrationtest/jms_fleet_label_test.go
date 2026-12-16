// Copyright (c) 2017, 2024, Oracle and/or its affiliates. All rights reserved.
// Licensed under the Mozilla Public License v2.0

package integrationtest

import (
	"context"
	"fmt"
	"strconv"
	"testing"

	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/terraform"
	"github.com/oracle/oci-go-sdk/v65/common"
	oci_jms "github.com/oracle/oci-go-sdk/v65/jms"

	"github.com/oracle/terraform-provider-oci/httpreplay"
	"github.com/oracle/terraform-provider-oci/internal/acctest"
	tf_client "github.com/oracle/terraform-provider-oci/internal/client"
	"github.com/oracle/terraform-provider-oci/internal/resourcediscovery"
	"github.com/oracle/terraform-provider-oci/internal/tfresource"
	"github.com/oracle/terraform-provider-oci/internal/utils"
)

var (
	JmsFleetLabelRequiredOnlyResource = JmsFleetLabelResourceDependencies +
		acctest.GenerateResourceFromRepresentationMap("oci_jms_fleet_label", "test_fleet_label", acctest.Required, acctest.Create, JmsFleetLabelRepresentation)

	JmsFleetLabelResourceConfig = JmsFleetLabelResourceDependencies +
		acctest.GenerateResourceFromRepresentationMap("oci_jms_fleet_label", "test_fleet_label", acctest.Optional, acctest.Update, JmsFleetLabelRepresentation)

	JmsFleetLabelSingularDataSourceRepresentation = map[string]interface{}{
		"fleet_id":  acctest.Representation{RepType: acctest.Required, Create: `${oci_jms_fleet.test_fleet.id}`},
		"label_key": acctest.Representation{RepType: acctest.Required, Create: `${oci_jms_fleet_label.test_fleet_label.label_key}`},
	}

	JmsFleetLabelDataSourceRepresentation = map[string]interface{}{
		"fleet_id":              acctest.Representation{RepType: acctest.Required, Create: `${oci_jms_fleet.test_fleet.id}`},
		"compartment_id":        acctest.Representation{RepType: acctest.Optional, Create: `${var.compartment_id}`},
		"display_name":          acctest.Representation{RepType: acctest.Optional, Create: `displayName`, Update: `displayName2`},
		"display_name_contains": acctest.Representation{RepType: acctest.Optional, Create: `displayName`},
		"filter":                acctest.RepresentationGroup{RepType: acctest.Required, Group: JmsFleetLabelDataSourceFilterRepresentation}}
	JmsFleetLabelDataSourceFilterRepresentation = map[string]interface{}{
		"name":   acctest.Representation{RepType: acctest.Required, Create: `label_key`},
		"values": acctest.Representation{RepType: acctest.Required, Create: []string{`${oci_jms_fleet_label.test_fleet_label.label_key}`}},
	}

	JmsFleetLabelRepresentation = map[string]interface{}{
		"display_name": acctest.Representation{RepType: acctest.Required, Create: `displayName`, Update: `displayName2`},
		"fleet_id":     acctest.Representation{RepType: acctest.Required, Create: `${oci_jms_fleet.test_fleet.id}`},
		"rule_sets":    acctest.RepresentationGroup{RepType: acctest.Optional, Group: JmsFleetLabelRuleSetsRepresentation},
		"description":  acctest.Representation{RepType: acctest.Optional, Create: `description`, Update: `description2`},
	}
	JmsFleetLabelRuleSetsRepresentation = map[string]interface{}{
		"rules": acctest.RepresentationGroup{RepType: acctest.Required, Group: JmsFleetLabelRuleSetsRulesRepresentation},
	}
	JmsFleetLabelRuleSetsRulesRepresentation = map[string]interface{}{
		"attribute": acctest.Representation{RepType: acctest.Required, Create: `NAME`},
		"operator":  acctest.Representation{RepType: acctest.Required, Create: `EQUALS`, Update: `STARTS_WITH`},
		"value":     acctest.Representation{RepType: acctest.Required, Create: `value`, Update: `value2`},
	}

	JmsFleetLabelResourceDependencies = acctest.GenerateResourceFromRepresentationMap("oci_jms_fleet", "test_fleet", acctest.Required, acctest.Create, JmsFleetRepresentation)
)

// issue-routing-tag: jms/default
func TestJmsFleetLabelsDataSource_basic(t *testing.T) {
	httpreplay.SetScenario("TestJmsFleetLabelsDataSource_basic")
	defer httpreplay.SaveScenario()

	config := acctest.ProviderTestConfig()
	datasourceName := "data.oci_jms_fleet_labels.test_fleet_labels"
	resourceName := "oci_jms_fleet_label.test_fleet_label"

	acctest.ResourceTest(t, testAccCheckJmsFleetLabelDestroy, []resource.TestStep{
		// Verify the datasource returns the label created by this test.
		{
			Config: config + JmsFleetLabelRequiredOnlyResource +
				acctest.GenerateDataSourceFromRepresentationMap(
					"oci_jms_fleet_labels",
					"test_fleet_labels",
					acctest.Required,
					acctest.Create,
					JmsFleetLabelDataSourceRepresentation,
				),
			Check: acctest.ComposeAggregateTestCheckFuncWrapper(
				resource.TestCheckResourceAttrPair(datasourceName, "fleet_id", "oci_jms_fleet.test_fleet", "id"),
				resource.TestCheckResourceAttr(datasourceName, "label_collection.#", "1"),
				resource.TestCheckResourceAttr(datasourceName, "label_collection.0.items.#", "1"),
				resource.TestCheckResourceAttrPair(datasourceName, "label_collection.0.items.0.label_key", resourceName, "label_key"),
				resource.TestCheckResourceAttrPair(datasourceName, "label_collection.0.items.0.display_name", resourceName, "display_name"),
			),
		},
	})
}

// issue-routing-tag: jms/default
func TestJmsFleetLabelResource_basic(t *testing.T) {
	httpreplay.SetScenario("TestJmsFleetLabelResource_basic")
	defer httpreplay.SaveScenario()

	config := acctest.ProviderTestConfig()

	compartmentId := JmsCreateCompartmentId
	compartmentIdVariableStr := fmt.Sprintf("variable \"compartment_id\" { default = \"%s\" }\n", compartmentId)

	resourceName := "oci_jms_fleet_label.test_fleet_label"
	datasourceName := "data.oci_jms_fleet_labels.test_fleet_labels"
	singularDatasourceName := "data.oci_jms_fleet_label.test_fleet_label"

	var resId, resId2 string
	// Save TF content to Create resource with optional properties. This has to be exactly the same as the config part in the "create with optionals" step in the test.
	acctest.SaveConfigContent(config+compartmentIdVariableStr+JmsFleetLabelResourceDependencies+
		acctest.GenerateResourceFromRepresentationMap("oci_jms_fleet_label", "test_fleet_label", acctest.Optional, acctest.Create, JmsFleetLabelRepresentation), "jms", "fleetLabel", t)

	acctest.ResourceTest(t, testAccCheckJmsFleetLabelDestroy, []resource.TestStep{
		// Verify a manually assigned label can be created without rule sets.
		{
			Config: config + compartmentIdVariableStr + JmsFleetLabelResourceDependencies +
				acctest.GenerateResourceFromRepresentationMap("oci_jms_fleet_label", "test_fleet_label", acctest.Required, acctest.Create, JmsFleetLabelRepresentation),
			Check: acctest.ComposeAggregateTestCheckFuncWrapper(
				resource.TestCheckResourceAttr(resourceName, "display_name", "displayName"),
				resource.TestCheckResourceAttrSet(resourceName, "fleet_id"),
				resource.TestCheckResourceAttr(resourceName, "rule_sets.#", "0"),

				func(s *terraform.State) (err error) {
					resId, err = acctest.FromInstanceState(s, resourceName, "id")
					return err
				},
			),
		},

		// delete before next Create
		{
			Config: config + compartmentIdVariableStr + JmsFleetLabelResourceDependencies,
		},
		// verify Create with optionals
		{
			Config: config + compartmentIdVariableStr + JmsFleetLabelResourceDependencies +
				acctest.GenerateResourceFromRepresentationMap("oci_jms_fleet_label", "test_fleet_label", acctest.Optional, acctest.Create, JmsFleetLabelRepresentation),
			Check: acctest.ComposeAggregateTestCheckFuncWrapper(
				resource.TestCheckResourceAttr(resourceName, "description", "description"),
				resource.TestCheckResourceAttr(resourceName, "display_name", "displayName"),
				resource.TestCheckResourceAttrSet(resourceName, "fleet_id"),
				resource.TestCheckResourceAttrSet(resourceName, "label_key"),
				resource.TestCheckResourceAttr(resourceName, "rule_sets.#", "1"),
				resource.TestCheckResourceAttr(resourceName, "rule_sets.0.rules.#", "1"),
				resource.TestCheckResourceAttr(resourceName, "rule_sets.0.rules.0.attribute", "NAME"),
				resource.TestCheckResourceAttr(resourceName, "rule_sets.0.rules.0.operator", "EQUALS"),
				resource.TestCheckResourceAttr(resourceName, "rule_sets.0.rules.0.value", "value"),
				resource.TestCheckResourceAttrSet(resourceName, "time_created"),
				resource.TestCheckResourceAttrSet(resourceName, "time_last_modified"),

				func(s *terraform.State) (err error) {
					resId, err = acctest.FromInstanceState(s, resourceName, "id")
					if isEnableExportCompartment, _ := strconv.ParseBool(utils.GetEnvSettingWithDefault("enable_export_compartment", "true")); isEnableExportCompartment {
						if errExport := resourcediscovery.TestExportCompartmentWithResourceName(&resId, &compartmentId, resourceName); errExport != nil {
							return errExport
						}
					}
					return err
				},
			),
		},

		// verify updates to updatable parameters
		{
			Config: config + compartmentIdVariableStr + JmsFleetLabelResourceDependencies +
				acctest.GenerateResourceFromRepresentationMap("oci_jms_fleet_label", "test_fleet_label", acctest.Optional, acctest.Update, JmsFleetLabelRepresentation),
			Check: acctest.ComposeAggregateTestCheckFuncWrapper(
				resource.TestCheckResourceAttr(resourceName, "description", "description2"),
				resource.TestCheckResourceAttr(resourceName, "display_name", "displayName2"),
				resource.TestCheckResourceAttrSet(resourceName, "fleet_id"),
				resource.TestCheckResourceAttrSet(resourceName, "label_key"),
				resource.TestCheckResourceAttr(resourceName, "rule_sets.#", "1"),
				resource.TestCheckResourceAttr(resourceName, "rule_sets.0.rules.#", "1"),
				resource.TestCheckResourceAttr(resourceName, "rule_sets.0.rules.0.attribute", "NAME"),
				resource.TestCheckResourceAttr(resourceName, "rule_sets.0.rules.0.operator", "STARTS_WITH"),
				resource.TestCheckResourceAttr(resourceName, "rule_sets.0.rules.0.value", "value2"),
				resource.TestCheckResourceAttrSet(resourceName, "time_created"),
				resource.TestCheckResourceAttrSet(resourceName, "time_last_modified"),

				func(s *terraform.State) (err error) {
					resId2, err = acctest.FromInstanceState(s, resourceName, "id")
					if resId != resId2 {
						return fmt.Errorf("Resource recreated when it was supposed to be updated.")
					}
					return err
				},
			),
		},
		// verify datasource
		{
			Config: config +
				acctest.GenerateDataSourceFromRepresentationMap("oci_jms_fleet_labels", "test_fleet_labels", acctest.Optional, acctest.Update, JmsFleetLabelDataSourceRepresentation) +
				compartmentIdVariableStr + JmsFleetLabelResourceDependencies +
				acctest.GenerateResourceFromRepresentationMap("oci_jms_fleet_label", "test_fleet_label", acctest.Optional, acctest.Update, JmsFleetLabelRepresentation),
			Check: acctest.ComposeAggregateTestCheckFuncWrapper(
				resource.TestCheckResourceAttr(datasourceName, "compartment_id", compartmentId),
				resource.TestCheckResourceAttr(datasourceName, "display_name", "displayName2"),
				resource.TestCheckResourceAttr(datasourceName, "display_name_contains", "displayName"),
				resource.TestCheckResourceAttrSet(datasourceName, "fleet_id"),

				resource.TestCheckResourceAttr(datasourceName, "label_collection.#", "1"),
				resource.TestCheckResourceAttr(datasourceName, "label_collection.0.items.#", "1"),
				resource.TestCheckResourceAttrPair(datasourceName, "label_collection.0.items.0.label_key", resourceName, "label_key"),
				resource.TestCheckResourceAttr(datasourceName, "label_collection.0.items.0.display_name", "displayName2"),
			),
		},
		// verify singular datasource
		{
			Config: config +
				acctest.GenerateDataSourceFromRepresentationMap("oci_jms_fleet_label", "test_fleet_label", acctest.Required, acctest.Create, JmsFleetLabelSingularDataSourceRepresentation) +
				compartmentIdVariableStr + JmsFleetLabelResourceConfig,
			Check: acctest.ComposeAggregateTestCheckFuncWrapper(
				resource.TestCheckResourceAttrSet(singularDatasourceName, "fleet_id"),
				resource.TestCheckResourceAttrSet(singularDatasourceName, "label_key"),

				resource.TestCheckResourceAttrSet(singularDatasourceName, "assigned_application_count"),
				resource.TestCheckResourceAttrSet(singularDatasourceName, "assigned_deployed_application_count"),
				resource.TestCheckResourceAttr(singularDatasourceName, "description", "description2"),
				resource.TestCheckResourceAttr(singularDatasourceName, "display_name", "displayName2"),
				resource.TestCheckResourceAttrSet(singularDatasourceName, "label_key"),
				resource.TestCheckResourceAttr(singularDatasourceName, "rule_sets.#", "1"),
				resource.TestCheckResourceAttr(singularDatasourceName, "rule_sets.0.rules.#", "1"),
				resource.TestCheckResourceAttr(singularDatasourceName, "rule_sets.0.rules.0.attribute", "NAME"),
				resource.TestCheckResourceAttr(singularDatasourceName, "rule_sets.0.rules.0.operator", "STARTS_WITH"),
				resource.TestCheckResourceAttr(singularDatasourceName, "rule_sets.0.rules.0.value", "value2"),
				resource.TestCheckResourceAttrSet(singularDatasourceName, "time_created"),
				resource.TestCheckResourceAttrSet(singularDatasourceName, "time_last_modified"),
			),
		},
		// verify resource import
		{
			Config:                  config + JmsFleetLabelRequiredOnlyResource,
			ImportState:             true,
			ImportStateVerify:       true,
			ImportStateVerifyIgnore: []string{},
			ResourceName:            resourceName,
		},
	})
}

func testAccCheckJmsFleetLabelDestroy(s *terraform.State) error {
	noResourceFound := true
	client := acctest.TestAccProvider.Meta().(*tf_client.OracleClients).JavaManagementServiceClient()
	for _, rs := range s.RootModule().Resources {
		if rs.Type == "oci_jms_fleet_label" {
			noResourceFound = false
			request := oci_jms.GetLabelRequest{}

			if value, ok := rs.Primary.Attributes["fleet_id"]; ok {
				request.FleetId = &value
			}

			if value, ok := rs.Primary.Attributes["label_key"]; ok {
				request.LabelKey = &value
			}

			request.RequestMetadata.RetryPolicy = tfresource.GetRetryPolicy(true, "jms")

			_, err := client.GetLabel(context.Background(), request)

			if err == nil {
				return fmt.Errorf("resource still exists")
			}

			//Verify that exception is for '404 not found'.
			if failure, isServiceError := common.IsServiceError(err); !isServiceError || failure.GetHTTPStatusCode() != 404 {
				return err
			}
		}
	}
	if noResourceFound {
		return fmt.Errorf("at least one resource was expected from the state file, but could not be found")
	}

	return nil
}
