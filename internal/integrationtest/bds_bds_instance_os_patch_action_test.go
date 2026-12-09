// Copyright (c) 2017, 2024, Oracle and/or its affiliates. All rights reserved.
// Licensed under the Mozilla Public License v2.0

package integrationtest

import (
	"fmt"
	"testing"

	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/terraform"
	"github.com/oracle/terraform-provider-oci/httpreplay"
	"github.com/oracle/terraform-provider-oci/internal/acctest"

	"github.com/oracle/terraform-provider-oci/internal/utils"
)

// issue-routing-tag: bds/default
func TestBdsBdsInstanceOSPatchActionResource_basic(t *testing.T) {
	httpreplay.SetScenario("TestBdsBdsInstanceOSPatchActionResource_basic")
	defer httpreplay.SaveScenario()

	config := acctest.ProviderTestConfig()

	compartmentId := utils.GetEnvSettingWithBlankDefault("compartment_ocid")
	compartmentIdVariableStr := fmt.Sprintf("variable \"compartment_id\" { default = \"%s\" }\n", compartmentId)
	osPatchVersion := utils.GetEnvSettingWithBlankDefault("os_patch_version")
	osPatchVersionVariableStr := fmt.Sprintf("variable \"os_patch_version\" { default = %q }\n", osPatchVersion)

	// Passing patching configs strategy & parameters in this representation
	BdsBdsInstanceOSPatchConfigRepresentation := map[string]interface{}{
		"patching_config_strategy":           acctest.Representation{RepType: acctest.Required, Create: "DOMAIN_BASED"},
		"batch_size":                         acctest.Representation{RepType: acctest.Required, Create: "3"},
		"wait_time_between_batch_in_seconds": acctest.Representation{RepType: acctest.Required, Create: "600"},
		"tolerance_threshold_per_batch":      acctest.Representation{RepType: acctest.Required, Create: "1"},

		"wait_time_between_domain_in_seconds": acctest.Representation{RepType: acctest.Required, Create: "120"},
		"tolerance_threshold_per_domain":      acctest.Representation{RepType: acctest.Required, Create: "1"},
	}

	// Passing timeout representation since OS patching may take more time then default values
	PatchTimeoutsRepresentation := map[string]interface{}{
		"create": acctest.Representation{RepType: acctest.Required, Create: `12h`},
		"update": acctest.Representation{RepType: acctest.Required, Create: `12h`},
		"delete": acctest.Representation{RepType: acctest.Required, Create: `12h`},
	}

	var (
		BdsBdsInstanceOSPatchActionRepresentation = map[string]interface{}{
			"bds_instance_id":        acctest.Representation{RepType: acctest.Required, Create: `${var.bds_instance_id}`},
			"cluster_admin_password": acctest.Representation{RepType: acctest.Required, Create: `T3JhY2xlVGVhbVVTQSExMjM=`},
			"is_dry_run":             acctest.Representation{RepType: acctest.Required, Create: "true"},
			"os_patch_version":       acctest.Representation{RepType: acctest.Required, Create: "ol8.10-x86_64-2.2.0.999-0.0"},
			"patching_configs":       acctest.RepresentationGroup{RepType: acctest.Required, Group: BdsBdsInstanceOSPatchConfigRepresentation},
			"timeouts":               acctest.RepresentationGroup{RepType: acctest.Required, Group: PatchTimeoutsRepresentation},
		}

		BdsBdsInstanceOSPatchActionResourceDependencies = acctest.GenerateResourceFromRepresentationMap("oci_bds_bds_instance", "test_bds_instance", acctest.Required, acctest.Create, acctest.GetMultipleUpdatedRepresenationCopy(
			[]string{"master_node.subnet_id", "util_node.subnet_id", "worker_node.subnet_id"},
			[]interface{}{
				acctest.Representation{RepType: acctest.Required, Create: `${oci_core_subnet.test_subnet.id}`},
				acctest.Representation{RepType: acctest.Required, Create: `${oci_core_subnet.test_subnet.id}`},
				acctest.Representation{RepType: acctest.Required, Create: `${oci_core_subnet.test_subnet.id}`},
			}, bdsInstanceRepresentation)) +
			acctest.GenerateResourceFromRepresentationMap("oci_core_subnet", "test_subnet", acctest.Required, acctest.Create, CoreSubnetRepresentation) +
			acctest.GenerateResourceFromRepresentationMap("oci_core_vcn", "test_vcn", acctest.Required, acctest.Create, CoreVcnRepresentation)
	)

	representation := acctest.RepresentationCopyWithNewProperties(BdsBdsInstanceOSPatchActionRepresentation, map[string]interface{}{
		"bds_instance_id":        acctest.Representation{RepType: acctest.Required, Create: `${oci_bds_bds_instance.test_bds_instance.id}`},
		"cluster_admin_password": acctest.Representation{RepType: acctest.Required, Create: `${oci_bds_bds_instance.test_bds_instance.cluster_admin_password}`},
		"is_dry_run":             acctest.Representation{RepType: acctest.Required, Create: "false"},
		"os_patch_version":       acctest.Representation{RepType: acctest.Required, Create: `${var.os_patch_version}`},
		"patching_configs": acctest.RepresentationGroup{RepType: acctest.Required, Group: map[string]interface{}{
			"patching_config_strategy": acctest.Representation{RepType: acctest.Required, Create: "NODE_BASED"},
			"node_ids":                 acctest.Representation{RepType: acctest.Required, Create: []string{`${oci_bds_bds_instance.test_bds_instance.nodes[0].instance_id}`}},
		}},
	})
	resourceName := "oci_bds_bds_instance_os_patch_action.test_bds_instance_os_patch_action"
	clusterName := "oci_bds_bds_instance.test_bds_instance"
	datasourceName := "data.oci_bds_bds_instance.test_bds_instance"
	nodeOsVersions := map[string]string{}
	config += compartmentIdVariableStr + osPatchVersionVariableStr + BdsBdsInstanceOSPatchActionResourceDependencies

	// Save TF content to Create resource with only required properties. This has to be exactly the same as the config part in the create step in the test.
	acctest.SaveConfigContent(config+
		acctest.GenerateResourceFromRepresentationMap("oci_bds_bds_instance_os_patch_action", "test_bds_instance_os_patch_action", acctest.Required, acctest.Create, representation), "bds", "bdsInstanceOSPatchAction", t)

	acctest.ResourceTest(t, nil, []resource.TestStep{
		// Create the cluster and record node versions before applying the patch.
		{
			Config: config,
			Check: acctest.ComposeAggregateTestCheckFuncWrapper(
				resource.TestCheckResourceAttr(clusterName, "state", "ACTIVE"),
				resource.TestCheckResourceAttr(clusterName, "is_high_availability", "true"),
				resource.TestCheckResourceAttr(clusterName, "is_secure", "true"),
				resource.TestCheckResourceAttrSet(clusterName, "nodes.0.instance_id"),
				resource.TestCheckResourceAttrPair(clusterName, "nodes.0.subnet_id", "oci_core_subnet.test_subnet", "id"),
				resource.TestCheckResourceAttrPair("oci_core_subnet.test_subnet", "vcn_id", "oci_core_vcn.test_vcn", "id"),
				func(s *terraform.State) error {
					attributes := s.RootModule().Resources[clusterName].Primary.Attributes
					for i := 0; ; i++ {
						prefix := fmt.Sprintf("nodes.%d.", i)
						id := attributes[prefix+"instance_id"]
						if id == "" {
							break
						}
						version := attributes[prefix+"os_version"]
						if version == "" {
							return fmt.Errorf("node %s has no reported OS version", id)
						}
						if i == 0 && version == osPatchVersion {
							return fmt.Errorf("selected node %s already has the requested patch", id)
						}
						nodeOsVersions[id] = version
					}
					return nil
				},
			),
		},
		// Apply the patch to one Compute node; read the cluster after the action.
		{
			Config: config +
				acctest.GenerateResourceFromRepresentationMap("oci_bds_bds_instance_os_patch_action", "test_bds_instance_os_patch_action", acctest.Required, acctest.Create, representation) +
				acctest.GenerateDataSourceFromRepresentationMap("oci_bds_bds_instance", "test_bds_instance", acctest.Required, acctest.Create,
					acctest.RepresentationCopyWithNewProperties(BdsBdsbdsInstanceSingularDataSourceRepresentation, map[string]interface{}{
						"depends_on": acctest.Representation{RepType: acctest.Required, Create: []string{"oci_bds_bds_instance_os_patch_action.test_bds_instance_os_patch_action"}},
					})),
			Check: acctest.ComposeAggregateTestCheckFuncWrapper(
				resource.TestCheckResourceAttrSet(resourceName, "bds_instance_id"),
				resource.TestCheckResourceAttr(resourceName, "cluster_admin_password", "T3JhY2xlVGVhbVVTQSExMjM="),
				resource.TestCheckResourceAttr(resourceName, "os_patch_version", osPatchVersion),
				resource.TestCheckResourceAttr(resourceName, "is_dry_run", "false"),
				resource.TestCheckResourceAttr(resourceName, "patching_configs.0.patching_config_strategy", "NODE_BASED"),
				resource.TestCheckResourceAttr(resourceName, "patching_configs.0.node_ids.#", "1"),
				resource.TestCheckResourceAttr(datasourceName, "state", "ACTIVE"),
				resource.TestCheckResourceAttrPair(datasourceName, "nodes.#", clusterName, "nodes.#"),
				func(s *terraform.State) error {
					nodeId, err := acctest.FromInstanceState(s, resourceName, "patching_configs.0.node_ids.0")
					if err != nil {
						return err
					}
					if _, ok := nodeOsVersions[nodeId]; !ok {
						return fmt.Errorf("selected node %s was not present before patching", nodeId)
					}
					for id, version := range nodeOsVersions {
						if id == nodeId {
							version = osPatchVersion
						}
						if err := acctest.CheckResourceSetContainsElementWithProperties(datasourceName, "nodes", map[string]string{
							"instance_id": id, "os_version": version, "state": "ACTIVE",
						}, nil)(s); err != nil {
							return err
						}
					}
					return nil
				},
			),
		},
	})

}
