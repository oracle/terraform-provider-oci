// Copyright (c) 2017, 2024, Oracle and/or its affiliates. All rights reserved.
// Licensed under the Mozilla Public License v2.0

package integrationtest

import (
	"fmt"
	"strconv"
	"testing"

	"github.com/oracle/terraform-provider-oci/internal/acctest"
	"github.com/oracle/terraform-provider-oci/internal/resourcediscovery"
	"github.com/oracle/terraform-provider-oci/internal/utils"

	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/terraform"

	"github.com/oracle/terraform-provider-oci/httpreplay"
)

var (
	BdsautoScalingConfigurationRequiredOnlyResource = BdsautoScalingConfigurationResourceDependencies +
		acctest.GenerateResourceFromRepresentationMap("oci_bds_auto_scaling_configuration", "test_auto_scaling_configuration", acctest.Required, acctest.Create, BdsautoScalingConfigurationRepresentation)

	BdsautoScalingConfigurationResourceConfig = BdsautoScalingConfigurationResourceDependencies +
		acctest.GenerateResourceFromRepresentationMap("oci_bds_auto_scaling_configuration", "test_auto_scaling_configuration", acctest.Optional, acctest.Update, BdsautoScalingConfigurationRepresentation)

	BdsBdsautoScalingConfigurationSingularDataSourceRepresentation = map[string]interface{}{
		"auto_scaling_configuration_id": acctest.Representation{RepType: acctest.Required, Create: `${oci_bds_auto_scaling_configuration.test_auto_scaling_configuration.id}`},
		"bds_instance_id":               acctest.Representation{RepType: acctest.Required, Create: `${oci_bds_bds_instance.test_bds_instance.id}`},
	}

	BdsBdsautoScalingConfigurationDataSourceRepresentation = map[string]interface{}{
		"bds_instance_id": acctest.Representation{RepType: acctest.Required, Create: `${oci_bds_bds_instance.test_bds_instance.id}`},
		"compartment_id":  acctest.Representation{RepType: acctest.Required, Create: `${var.compartment_id}`},
		"display_name":    acctest.Representation{RepType: acctest.Optional, Create: `displayName`, Update: `displayName2`},
		"state":           acctest.Representation{RepType: acctest.Optional, Create: `ACTIVE`},
		"filter":          acctest.RepresentationGroup{RepType: acctest.Required, Group: BdsautoScalingConfigurationDataSourceFilterRepresentation}}
	BdsautoScalingConfigurationDataSourceFilterRepresentation = map[string]interface{}{
		"name":   acctest.Representation{RepType: acctest.Required, Create: `id`},
		"values": acctest.Representation{RepType: acctest.Required, Create: []string{`${oci_bds_auto_scaling_configuration.test_auto_scaling_configuration.id}`}},
	}

	BdsautoScalingConfigurationRepresentation = map[string]interface{}{
		"bds_instance_id":        acctest.Representation{RepType: acctest.Required, Create: `${oci_bds_bds_instance.test_bds_instance.id}`},
		"cluster_admin_password": acctest.Representation{RepType: acctest.Required, Create: `V2VsY29tZTE=`},
		"is_enabled":             acctest.Representation{RepType: acctest.Required, Create: `true`},
		"node_type":              acctest.Representation{RepType: acctest.Required, Create: `WORKER`},
		"policy":                 acctest.RepresentationGroup{RepType: acctest.Required, Group: BdsautoScalingConfigurationPolicyRepresentation},
		"display_name":           acctest.Representation{RepType: acctest.Optional, Create: `displayName`, Update: `displayName2`},
	}

	BdsautoScalingConfigurationPolicyRepresentation = map[string]interface{}{
		"policy_type": acctest.Representation{RepType: acctest.Required, Create: `THRESHOLD_BASED`, Update: `THRESHOLD_BASED`},
		"rules":       []acctest.RepresentationGroup{{RepType: acctest.Required, Group: BdsautoScalingConfigurationPolicyScaleUpRulesRepresentation}, {RepType: acctest.Required, Group: BdsautoScalingConfigurationPolicyScaleDownRulesRepresentation}},
	}
	BdsautoScalingConfigurationPolicyScaleUpRulesRepresentation = map[string]interface{}{
		"action": acctest.Representation{RepType: acctest.Required, Create: `CHANGE_SHAPE_SCALE_UP`, Update: `CHANGE_SHAPE_SCALE_UP`},
		"metric": acctest.RepresentationGroup{RepType: acctest.Required, Group: BdsautoScalingConfigurationPolicyScaleUpRulesMetricRepresentation},
	}
	BdsautoScalingConfigurationPolicyDetailsRepresentation = map[string]interface{}{
		"policy_type":       acctest.Representation{RepType: acctest.Required, Create: `METRIC_BASED_VERTICAL_SCALING_POLICY`},
		"scale_up_config":   acctest.RepresentationGroup{RepType: acctest.Required, Group: BdsautoScalingConfigurationScaleUpConfigRepresentation},
		"scale_down_config": acctest.RepresentationGroup{RepType: acctest.Required, Group: BdsautoScalingConfigurationScaleDownConfigRepresentation},
	}
	BdsautoScalingConfigurationScaleUpConfigRepresentation = map[string]interface{}{
		"max_ocpus_per_node":  acctest.Representation{RepType: acctest.Required, Create: `6`},
		"max_memory_per_node": acctest.Representation{RepType: acctest.Required, Create: `32`},
		"ocpu_step_size":      acctest.Representation{RepType: acctest.Required, Create: `2`},
		"memory_step_size":    acctest.Representation{RepType: acctest.Required, Create: `2`},
		"metric":              acctest.RepresentationGroup{RepType: acctest.Required, Group: BdsautoScalingConfigurationPolicyScaleUpRulesMetricRepresentation},
	}
	BdsautoScalingConfigurationScaleDownConfigRepresentation = map[string]interface{}{
		"min_ocpus_per_node":  acctest.Representation{RepType: acctest.Required, Create: `1`},
		"min_memory_per_node": acctest.Representation{RepType: acctest.Required, Create: `16`},
		"ocpu_step_size":      acctest.Representation{RepType: acctest.Required, Create: `2`},
		"memory_step_size":    acctest.Representation{RepType: acctest.Required, Create: `2`},
		"metric":              acctest.RepresentationGroup{RepType: acctest.Required, Group: BdsautoScalingConfigurationPolicyScaleDownRulesMetricRepresentation},
	}
	BdsautoScalingConfigurationPolicyScaleUpRulesMetricRepresentation = map[string]interface{}{
		"metric_type": acctest.Representation{RepType: acctest.Required, Create: `CPU_UTILIZATION`, Update: `CPU_UTILIZATION`},
		"threshold":   acctest.RepresentationGroup{RepType: acctest.Required, Group: BdsautoScalingConfigurationPolicyScaleUpRulesMetricThresholdRepresentation},
	}
	BdsautoScalingConfigurationPolicyScaleUpRulesMetricThresholdRepresentation = map[string]interface{}{
		"duration_in_minutes": acctest.Representation{RepType: acctest.Required, Create: `25`, Update: `50`},
		"operator":            acctest.Representation{RepType: acctest.Required, Create: `GT`, Update: `GT`},
		"value":               acctest.Representation{RepType: acctest.Required, Create: `80`, Update: `90`},
	}
	BdsautoScalingConfigurationPolicyScaleDownRulesRepresentation = map[string]interface{}{
		"action": acctest.Representation{RepType: acctest.Required, Create: `CHANGE_SHAPE_SCALE_DOWN`, Update: `CHANGE_SHAPE_SCALE_DOWN`},
		"metric": acctest.RepresentationGroup{RepType: acctest.Required, Group: BdsautoScalingConfigurationPolicyScaleDownRulesMetricRepresentation},
	}
	BdsautoScalingConfigurationPolicyScaleDownRulesMetricRepresentation = map[string]interface{}{
		"metric_type": acctest.Representation{RepType: acctest.Required, Create: `CPU_UTILIZATION`, Update: `CPU_UTILIZATION`},
		"threshold":   acctest.RepresentationGroup{RepType: acctest.Required, Group: BdsautoScalingConfigurationPolicyScaleDownRulesMetricThresholdRepresentation},
	}
	BdsautoScalingConfigurationPolicyScaleDownRulesMetricThresholdRepresentation = map[string]interface{}{
		"duration_in_minutes": acctest.Representation{RepType: acctest.Required, Create: `25`, Update: `50`},
		"operator":            acctest.Representation{RepType: acctest.Required, Create: `LT`, Update: `LT`},
		"value":               acctest.Representation{RepType: acctest.Required, Create: `15`, Update: `20`},
	}

	BdsautoScalingConfigurationResourceDependencies = acctest.GenerateResourceFromRepresentationMap("oci_bds_bds_instance", "test_bds_instance", acctest.Required, acctest.Create, acctest.GetMultipleUpdatedRepresenationCopy(
		[]string{"master_node.subnet_id", "util_node.subnet_id", "worker_node.subnet_id"},
		[]interface{}{
			acctest.Representation{RepType: acctest.Required, Create: `${oci_core_subnet.test_subnet.id}`},
			acctest.Representation{RepType: acctest.Required, Create: `${oci_core_subnet.test_subnet.id}`},
			acctest.Representation{RepType: acctest.Required, Create: `${oci_core_subnet.test_subnet.id}`},
		}, bdsInstanceRepresentation)) +
		acctest.GenerateResourceFromRepresentationMap("oci_core_subnet", "test_subnet", acctest.Required, acctest.Create, CoreSubnetRepresentation) +
		acctest.GenerateResourceFromRepresentationMap("oci_core_vcn", "test_vcn", acctest.Required, acctest.Create, CoreVcnRepresentation)
)

// issue-routing-tag: bds/default
func TestBdsAutoScalingConfigurationResource_basic(t *testing.T) {
	httpreplay.SetScenario("TestBdsAutoScalingConfigurationResource_basic")
	defer httpreplay.SaveScenario()

	config := acctest.ProviderTestConfig()

	compartmentId := utils.GetEnvSettingWithBlankDefault("compartment_ocid")
	compartmentIdVariableStr := fmt.Sprintf("variable \"compartment_id\" { default = \"%s\" }\n", compartmentId)

	representation := acctest.RepresentationCopyWithNewProperties(
		acctest.RepresentationCopyWithRemovedProperties(BdsautoScalingConfigurationRepresentation, []string{"policy"}),
		map[string]interface{}{
			"cluster_admin_password": acctest.Representation{RepType: acctest.Required, Create: `${oci_bds_bds_instance.test_bds_instance.cluster_admin_password}`},
			"display_name":           acctest.Representation{RepType: acctest.Required, Create: `displayName`, Update: `displayName2`},
			"policy_details":         acctest.RepresentationGroup{RepType: acctest.Required, Group: BdsautoScalingConfigurationPolicyDetailsRepresentation},
			"shape":                  acctest.Representation{RepType: acctest.Optional, Create: `DEFAULT`, Update: `VM.Standard.Generic`},
		})

	resourceName := "oci_bds_auto_scaling_configuration.test_auto_scaling_configuration"
	datasourceName := "data.oci_bds_auto_scaling_configurations.test_auto_scaling_configuration"
	singularDatasourceName := "data.oci_bds_auto_scaling_configuration.test_auto_scaling_configuration"

	var resId, resId2 string
	// Save TF content to Create resource with optional properties. This has to be exactly the same as the config part in the "Create with optionals" step in the test.
	acctest.SaveConfigContent(config+compartmentIdVariableStr+BdsautoScalingConfigurationResourceDependencies+
		acctest.GenerateResourceFromRepresentationMap("oci_bds_auto_scaling_configuration", "test_auto_scaling_configuration", acctest.Optional, acctest.Create, representation), "bds", "autoScalingConfiguration", t)

	acctest.ResourceTest(t, nil, []resource.TestStep{
		// verify Create
		{
			Config: config + compartmentIdVariableStr + BdsautoScalingConfigurationResourceDependencies +
				acctest.GenerateResourceFromRepresentationMap("oci_bds_auto_scaling_configuration", "test_auto_scaling_configuration", acctest.Required, acctest.Create, representation),
			Check: acctest.ComposeAggregateTestCheckFuncWrapper(
				resource.TestCheckResourceAttrSet(resourceName, "bds_instance_id"),
				resource.TestCheckResourceAttrPair(resourceName, "cluster_admin_password", "oci_bds_bds_instance.test_bds_instance", "cluster_admin_password"),
				resource.TestCheckResourceAttr(resourceName, "is_enabled", "true"),
				resource.TestCheckResourceAttr(resourceName, "node_type", "WORKER"),
				resource.TestCheckResourceAttr(resourceName, "policy_details.#", "1"),
				resource.TestCheckResourceAttr(resourceName, "policy_details.0.policy_type", "METRIC_BASED_VERTICAL_SCALING_POLICY"),
				resource.TestCheckResourceAttr(resourceName, "policy_details.0.scale_up_config.0.metric.0.metric_type", "CPU_UTILIZATION"),
				resource.TestCheckResourceAttr(resourceName, "policy_details.0.scale_up_config.0.metric.0.threshold.0.duration_in_minutes", "25"),
				resource.TestCheckResourceAttr(resourceName, "policy_details.0.scale_up_config.0.metric.0.threshold.0.operator", "GT"),
				resource.TestCheckResourceAttr(resourceName, "policy_details.0.scale_up_config.0.metric.0.threshold.0.value", "80"),
				resource.TestCheckResourceAttr(resourceName, "policy_details.0.scale_down_config.0.metric.0.metric_type", "CPU_UTILIZATION"),
				resource.TestCheckResourceAttr(resourceName, "policy_details.0.scale_down_config.0.metric.0.threshold.0.duration_in_minutes", "25"),
				resource.TestCheckResourceAttr(resourceName, "policy_details.0.scale_down_config.0.metric.0.threshold.0.operator", "LT"),
				resource.TestCheckResourceAttr(resourceName, "policy_details.0.scale_down_config.0.metric.0.threshold.0.value", "15"),

				func(s *terraform.State) (err error) {
					resId, err = acctest.FromInstanceState(s, resourceName, "id")
					return err
				},
			),
		},

		// delete before next Create
		{
			Config: config + compartmentIdVariableStr + BdsautoScalingConfigurationResourceDependencies,
		},
		// verify Create with optionals
		{
			Config: config + compartmentIdVariableStr + BdsautoScalingConfigurationResourceDependencies +
				acctest.GenerateResourceFromRepresentationMap("oci_bds_auto_scaling_configuration", "test_auto_scaling_configuration", acctest.Optional, acctest.Create, representation),
			Check: acctest.ComposeAggregateTestCheckFuncWrapper(
				resource.TestCheckResourceAttrSet(resourceName, "bds_instance_id"),
				resource.TestCheckResourceAttrPair(resourceName, "cluster_admin_password", "oci_bds_bds_instance.test_bds_instance", "cluster_admin_password"),
				resource.TestCheckResourceAttr(resourceName, "display_name", "displayName"),
				resource.TestCheckResourceAttr(resourceName, "shape", "DEFAULT"),
				resource.TestCheckResourceAttrSet(resourceName, "id"),
				resource.TestCheckResourceAttr(resourceName, "is_enabled", "true"),
				resource.TestCheckResourceAttr(resourceName, "node_type", "WORKER"),
				resource.TestCheckResourceAttr(resourceName, "policy_details.#", "1"),
				resource.TestCheckResourceAttr(resourceName, "policy_details.0.policy_type", "METRIC_BASED_VERTICAL_SCALING_POLICY"),
				resource.TestCheckResourceAttr(resourceName, "policy_details.0.scale_up_config.0.metric.0.metric_type", "CPU_UTILIZATION"),
				resource.TestCheckResourceAttr(resourceName, "policy_details.0.scale_up_config.0.metric.0.threshold.0.duration_in_minutes", "25"),
				resource.TestCheckResourceAttr(resourceName, "policy_details.0.scale_up_config.0.metric.0.threshold.0.operator", "GT"),
				resource.TestCheckResourceAttr(resourceName, "policy_details.0.scale_up_config.0.metric.0.threshold.0.value", "80"),
				resource.TestCheckResourceAttr(resourceName, "policy_details.0.scale_down_config.0.metric.0.metric_type", "CPU_UTILIZATION"),
				resource.TestCheckResourceAttr(resourceName, "policy_details.0.scale_down_config.0.metric.0.threshold.0.duration_in_minutes", "25"),
				resource.TestCheckResourceAttr(resourceName, "policy_details.0.scale_down_config.0.metric.0.threshold.0.operator", "LT"),
				resource.TestCheckResourceAttr(resourceName, "policy_details.0.scale_down_config.0.metric.0.threshold.0.value", "15"),
				resource.TestCheckResourceAttrSet(resourceName, "state"),
				resource.TestCheckResourceAttrSet(resourceName, "time_created"),
				resource.TestCheckResourceAttrSet(resourceName, "time_updated"),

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
			Config: config + compartmentIdVariableStr + BdsautoScalingConfigurationResourceDependencies +
				acctest.GenerateResourceFromRepresentationMap("oci_bds_auto_scaling_configuration", "test_auto_scaling_configuration", acctest.Optional, acctest.Update, representation),
			Check: acctest.ComposeAggregateTestCheckFuncWrapper(
				resource.TestCheckResourceAttrSet(resourceName, "bds_instance_id"),
				resource.TestCheckResourceAttrPair(resourceName, "cluster_admin_password", "oci_bds_bds_instance.test_bds_instance", "cluster_admin_password"),
				resource.TestCheckResourceAttr(resourceName, "display_name", "displayName2"),
				resource.TestCheckResourceAttr(resourceName, "shape", "VM.Standard.Generic"),
				resource.TestCheckResourceAttrSet(resourceName, "id"),
				resource.TestCheckResourceAttr(resourceName, "is_enabled", "true"),
				resource.TestCheckResourceAttr(resourceName, "node_type", "WORKER"),
				resource.TestCheckResourceAttr(resourceName, "policy_details.#", "1"),
				resource.TestCheckResourceAttr(resourceName, "policy_details.0.policy_type", "METRIC_BASED_VERTICAL_SCALING_POLICY"),
				resource.TestCheckResourceAttr(resourceName, "policy_details.0.scale_up_config.0.metric.0.metric_type", "CPU_UTILIZATION"),
				resource.TestCheckResourceAttr(resourceName, "policy_details.0.scale_up_config.0.metric.0.threshold.0.duration_in_minutes", "50"),
				resource.TestCheckResourceAttr(resourceName, "policy_details.0.scale_up_config.0.metric.0.threshold.0.operator", "GT"),
				resource.TestCheckResourceAttr(resourceName, "policy_details.0.scale_up_config.0.metric.0.threshold.0.value", "90"),
				resource.TestCheckResourceAttr(resourceName, "policy_details.0.scale_down_config.0.metric.0.metric_type", "CPU_UTILIZATION"),
				resource.TestCheckResourceAttr(resourceName, "policy_details.0.scale_down_config.0.metric.0.threshold.0.duration_in_minutes", "50"),
				resource.TestCheckResourceAttr(resourceName, "policy_details.0.scale_down_config.0.metric.0.threshold.0.operator", "LT"),
				resource.TestCheckResourceAttr(resourceName, "policy_details.0.scale_down_config.0.metric.0.threshold.0.value", "20"),
				resource.TestCheckResourceAttrSet(resourceName, "state"),
				resource.TestCheckResourceAttrSet(resourceName, "time_created"),
				resource.TestCheckResourceAttrSet(resourceName, "time_updated"),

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
				acctest.GenerateDataSourceFromRepresentationMap("oci_bds_auto_scaling_configurations", "test_auto_scaling_configuration", acctest.Optional, acctest.Update, BdsBdsautoScalingConfigurationDataSourceRepresentation) +
				compartmentIdVariableStr + BdsautoScalingConfigurationResourceDependencies +
				acctest.GenerateResourceFromRepresentationMap("oci_bds_auto_scaling_configuration", "test_auto_scaling_configuration", acctest.Optional, acctest.Update, representation),
			Check: acctest.ComposeAggregateTestCheckFuncWrapper(
				resource.TestCheckResourceAttr(datasourceName, "display_name", "displayName2"),
				resource.TestCheckResourceAttr(datasourceName, "state", "ACTIVE"),

				resource.TestCheckResourceAttr(datasourceName, "auto_scaling_configurations.#", "1"),
				resource.TestCheckResourceAttr(datasourceName, "auto_scaling_configurations.0.display_name", "displayName2"),
				resource.TestCheckResourceAttrSet(datasourceName, "auto_scaling_configurations.0.id"),
				resource.TestCheckResourceAttr(datasourceName, "auto_scaling_configurations.0.node_type", "WORKER"),
				resource.TestCheckResourceAttr(datasourceName, "auto_scaling_configurations.0.shape", "VM.Standard.Generic"),
				resource.TestCheckResourceAttrSet(datasourceName, "auto_scaling_configurations.0.state"),
				resource.TestCheckResourceAttrSet(datasourceName, "auto_scaling_configurations.0.time_created"),
				resource.TestCheckResourceAttrSet(datasourceName, "auto_scaling_configurations.0.time_updated"),
			),
		},
		// verify singular datasource
		{
			Config: config +
				acctest.GenerateDataSourceFromRepresentationMap("oci_bds_auto_scaling_configuration", "test_auto_scaling_configuration", acctest.Required, acctest.Create, BdsBdsautoScalingConfigurationSingularDataSourceRepresentation) +
				compartmentIdVariableStr + BdsautoScalingConfigurationResourceDependencies +
				acctest.GenerateResourceFromRepresentationMap("oci_bds_auto_scaling_configuration", "test_auto_scaling_configuration", acctest.Optional, acctest.Update, representation),
			Check: acctest.ComposeAggregateTestCheckFuncWrapper(
				resource.TestCheckResourceAttrSet(singularDatasourceName, "auto_scaling_configuration_id"),
				resource.TestCheckResourceAttrSet(singularDatasourceName, "bds_instance_id"),

				resource.TestCheckResourceAttr(singularDatasourceName, "display_name", "displayName2"),
				resource.TestCheckResourceAttr(singularDatasourceName, "shape", "VM.Standard.Generic"),
				resource.TestCheckResourceAttrSet(singularDatasourceName, "id"),
				resource.TestCheckResourceAttr(singularDatasourceName, "node_type", "WORKER"),
				resource.TestCheckResourceAttr(singularDatasourceName, "policy_details.#", "1"),
				resource.TestCheckResourceAttr(singularDatasourceName, "policy_details.0.policy_type", "METRIC_BASED_VERTICAL_SCALING_POLICY"),
				resource.TestCheckResourceAttr(singularDatasourceName, "policy_details.0.scale_up_config.0.metric.0.metric_type", "CPU_UTILIZATION"),
				resource.TestCheckResourceAttr(singularDatasourceName, "policy_details.0.scale_up_config.0.metric.0.threshold.0.duration_in_minutes", "50"),
				resource.TestCheckResourceAttr(singularDatasourceName, "policy_details.0.scale_up_config.0.metric.0.threshold.0.operator", "GT"),
				resource.TestCheckResourceAttr(singularDatasourceName, "policy_details.0.scale_up_config.0.metric.0.threshold.0.value", "90"),
				resource.TestCheckResourceAttr(singularDatasourceName, "policy_details.0.scale_down_config.0.metric.0.metric_type", "CPU_UTILIZATION"),
				resource.TestCheckResourceAttr(singularDatasourceName, "policy_details.0.scale_down_config.0.metric.0.threshold.0.duration_in_minutes", "50"),
				resource.TestCheckResourceAttr(singularDatasourceName, "policy_details.0.scale_down_config.0.metric.0.threshold.0.operator", "LT"),
				resource.TestCheckResourceAttr(singularDatasourceName, "policy_details.0.scale_down_config.0.metric.0.threshold.0.value", "20"),
				resource.TestCheckResourceAttrSet(singularDatasourceName, "state"),
				resource.TestCheckResourceAttrSet(singularDatasourceName, "time_created"),
				resource.TestCheckResourceAttrSet(singularDatasourceName, "time_updated"),
			),
		},
		// verify the shape can return to DEFAULT without recreating the configuration
		{
			Config: config + compartmentIdVariableStr + BdsautoScalingConfigurationResourceDependencies +
				acctest.GenerateResourceFromRepresentationMap("oci_bds_auto_scaling_configuration", "test_auto_scaling_configuration", acctest.Optional, acctest.Update,
					acctest.RepresentationCopyWithNewProperties(representation, map[string]interface{}{
						"shape": acctest.Representation{RepType: acctest.Optional, Create: "DEFAULT", Update: "DEFAULT"},
					})) +
				acctest.GenerateDataSourceFromRepresentationMap("oci_bds_auto_scaling_configurations", "test_auto_scaling_configuration", acctest.Optional, acctest.Update, BdsBdsautoScalingConfigurationDataSourceRepresentation) +
				acctest.GenerateDataSourceFromRepresentationMap("oci_bds_auto_scaling_configuration", "test_auto_scaling_configuration", acctest.Required, acctest.Create, BdsBdsautoScalingConfigurationSingularDataSourceRepresentation),
			Check: acctest.ComposeAggregateTestCheckFuncWrapper(
				resource.TestCheckResourceAttr(resourceName, "shape", "DEFAULT"),
				resource.TestCheckResourceAttr(singularDatasourceName, "shape", "DEFAULT"),
				resource.TestCheckResourceAttr(datasourceName, "auto_scaling_configurations.0.shape", "DEFAULT"),
				func(s *terraform.State) (err error) {
					resId2, err = acctest.FromInstanceState(s, resourceName, "id")
					if err != nil {
						return err
					}
					if resId != resId2 {
						return fmt.Errorf("resource recreated when it was supposed to be updated")
					}
					return nil
				},
			),
		},
		// verify resource import
		{
			Config: config + compartmentIdVariableStr + BdsautoScalingConfigurationResourceDependencies +
				acctest.GenerateResourceFromRepresentationMap("oci_bds_auto_scaling_configuration", "test_auto_scaling_configuration", acctest.Required, acctest.Create, representation),
			ImportState:       true,
			ImportStateIdFunc: getBdsAutoScalingConfigurationCompositeId(resourceName),
			ImportStateVerify: true,
			ImportStateVerifyIgnore: []string{
				"cluster_admin_password",
				"is_enabled",
				"time_updated",
			},
			ResourceName: resourceName,
		},
	})
}

func getBdsAutoScalingConfigurationCompositeId(resourceName string) resource.ImportStateIdFunc {
	return func(s *terraform.State) (string, error) {
		rs, ok := s.RootModule().Resources[resourceName]
		if !ok {
			return "", fmt.Errorf("not found: %s", resourceName)
		}

		return fmt.Sprintf("bdsInstances/%s/autoScalingConfiguration/%s", rs.Primary.Attributes["bds_instance_id"], rs.Primary.Attributes["id"]), nil
	}
}
