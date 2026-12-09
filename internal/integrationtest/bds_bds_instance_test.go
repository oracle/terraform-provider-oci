// Copyright (c) 2017, 2024, Oracle and/or its affiliates. All rights reserved.
// Licensed under the Mozilla Public License v2.0

package integrationtest

import (
	"context"
	"fmt"
	"strconv"
	"testing"
	"time"

	"github.com/oracle/terraform-provider-oci/internal/acctest"
	tf_client "github.com/oracle/terraform-provider-oci/internal/client"
	"github.com/oracle/terraform-provider-oci/internal/resourcediscovery"
	"github.com/oracle/terraform-provider-oci/internal/tfresource"
	"github.com/oracle/terraform-provider-oci/internal/utils"

	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"

	"github.com/hashicorp/terraform-plugin-testing/terraform"
	oci_bds "github.com/oracle/oci-go-sdk/v65/bds"
	"github.com/oracle/oci-go-sdk/v65/common"

	"github.com/oracle/terraform-provider-oci/httpreplay"
)

var (
	BdsBdsInstanceRequiredOnlyResource = BdsBdsInstanceResourceDependencies +
		acctest.GenerateResourceFromRepresentationMap("oci_bds_bds_instance", "test_bds_instance", acctest.Required, acctest.Create, BdsbdsInstanceRepresentation)

	BdsBdsInstanceResourceConfig = BdsBdsInstanceResourceDependencies +
		acctest.GenerateResourceFromRepresentationMap("oci_bds_bds_instance", "test_bds_instance", acctest.Optional, acctest.Update, BdsbdsInstanceRepresentation)

	BdsBdsbdsInstanceSingularDataSourceRepresentation = map[string]interface{}{
		"bds_instance_id": acctest.Representation{RepType: acctest.Required, Create: `${oci_bds_bds_instance.test_bds_instance.id}`},
	}

	BdsbdsInstanceDataSourceRepresentation = map[string]interface{}{
		"compartment_id": acctest.Representation{RepType: acctest.Required, Create: `${var.compartment_id}`},
		"display_name":   acctest.Representation{RepType: acctest.Optional, Create: `displayName`, Update: `displayName2`},
		"state":          acctest.Representation{RepType: acctest.Optional, Create: `ACTIVE`},
		"filter":         acctest.RepresentationGroup{RepType: acctest.Required, Group: BdsbdsInstanceDataSourceFilterRepresentation}}
	BdsbdsInstanceDataSourceFilterRepresentation = map[string]interface{}{
		"name":   acctest.Representation{RepType: acctest.Required, Create: `id`},
		"values": acctest.Representation{RepType: acctest.Required, Create: []string{`${oci_bds_bds_instance.test_bds_instance.id}`}},
	}

	BdsbdsInstanceRepresentation = map[string]interface{}{
		"cluster_admin_password": acctest.Representation{RepType: acctest.Required, Create: `QWRtaW5AMTIz`},
		"cluster_public_key":     acctest.Representation{RepType: acctest.Required, Create: `ssh-rsa AAAAB3NzaC1yc2EAAAADAQABAAABAQDpUa4zUZKyU3AkW9yoJTBDO550wpWZOXdHswfRq75gbJ2ZYlMtifvwiO3qUL/RIZSC6e1wA5OL2LQ97UaHrLLPXgjvKGVIDRHqPkzTOayjJ4ZA7NPNhcu6f/OxhKkCYF3TAQObhMJmUSMrWSUeufaRIujDz1HHqazxOgFk09fj4i2dcGnfPcm32t8a9MzlsHSmgexYCUwxGisuuWTsnMgxbqsj6DaY51l+SEPi5tf10iFmUWqziF0eKDDQ/jHkwLJ8wgBJef9FSOmwJReHcBY+NviwFTatGj7Cwtnks6CVomsFD+rAMJ9uzM8SCv5agYunx07hnEXbR9r/TXqgXGfN bdsclusterkey@oracleoci.com`},
		"cluster_version":        acctest.Representation{RepType: acctest.Required, Create: `ODH2_0`},
		"compartment_id":         acctest.Representation{RepType: acctest.Required, Create: `${var.compartment_id}`},
		"display_name":           acctest.Representation{RepType: acctest.Required, Create: `displayName`, Update: `displayName2`},
		"is_high_availability":   acctest.Representation{RepType: acctest.Required, Create: `false`},
		"is_secure":              acctest.Representation{RepType: acctest.Required, Create: `false`},
		"master_node":            acctest.RepresentationGroup{RepType: acctest.Required, Group: BdsbdsInstanceNodesMasterRepresentation},
		"util_node":              acctest.RepresentationGroup{RepType: acctest.Required, Group: BdsbdsInstanceNodesUtilRepresentation},
		"worker_node":            acctest.RepresentationGroup{RepType: acctest.Required, Group: BdsbdsInstanceNodesWorkerRepresentation},

		"is_cloud_sql_configured": acctest.Representation{RepType: acctest.Optional, Create: `false`},
		//"cloud_sql_details":       acctest.RepresentationGroup{RepType: acctest.Optional, Group: BdsbdsInstanceNodesCloudSqlRepresentation}, // capacity issue

		"defined_tags":   acctest.Representation{RepType: acctest.Optional, Create: `${map("${oci_identity_tag_namespace.tag-namespace1.name}.${oci_identity_tag.tag1.name}", "value")}`, Update: `${map("${oci_identity_tag_namespace.tag-namespace1.name}.${oci_identity_tag.tag1.name}", "updatedValue")}`},
		"freeform_tags":  acctest.Representation{RepType: acctest.Optional, Create: map[string]string{"bar-key": "value"}, Update: map[string]string{"Department": "Accounting"}},
		"network_config": acctest.RepresentationGroup{RepType: acctest.Optional, Group: BdsbdsInstanceNetworkConfigRepresentation},
	}

	BdsBdsInstanceRepresentation = acctest.RepresentationCopyWithNewProperties(BdsbdsInstanceRepresentation, map[string]interface{}{
		"bds_capacity_reservation_configurations":            acctest.RepresentationGroup{RepType: acctest.Optional, Group: BdsBdsInstanceBdsCapacityReservationConfigurationsRepresentation},
		"move_instances_into_capacity_reservation_trigger":   acctest.Representation{RepType: acctest.Optional, Create: `0`, Update: `1`},
		"move_instances_out_of_capacity_reservation_trigger": acctest.Representation{RepType: acctest.Optional, Create: `0`, Update: `1`},
	})

	BdsBdsInstanceBdsCapacityReservationConfigurationsRepresentation = map[string]interface{}{
		"bds_capacity_reservation_id": acctest.Representation{RepType: acctest.Required, Create: `${oci_bds_bds_capacity_reservation.test_bds_capacity_reservation.id}`},
		"display_name":                acctest.Representation{RepType: acctest.Required, Create: `displayName`},
	}

	BdsbdsInstanceNodesCloudSqlRepresentation = map[string]interface{}{
		"shape":                    acctest.Representation{RepType: acctest.Required, Create: `VM.Standard2.4`, Update: `VM.Standard2.8`},
		"block_volume_size_in_gbs": acctest.Representation{RepType: acctest.Required, Create: `1000`},
	}

	BdsbdsInstanceNodesMasterRepresentation = map[string]interface{}{
		"shape":                    acctest.Representation{RepType: acctest.Required, Create: `VM.Standard2.4`, Update: `VM.Standard2.8`},
		"subnet_id":                acctest.Representation{RepType: acctest.Required, Create: `${oci_core_subnet.test_subnet.id}`},
		"block_volume_size_in_gbs": acctest.Representation{RepType: acctest.Required, Create: `150`},
		"number_of_nodes":          acctest.Representation{RepType: acctest.Required, Create: `1`},
	}

	BdsbdsInstanceNodesUtilRepresentation = map[string]interface{}{
		"shape":                    acctest.Representation{RepType: acctest.Required, Create: `VM.Standard2.4`, Update: `VM.Standard2.8`},
		"subnet_id":                acctest.Representation{RepType: acctest.Required, Create: `${oci_core_subnet.test_subnet.id}`},
		"block_volume_size_in_gbs": acctest.Representation{RepType: acctest.Required, Create: `150`},
		"number_of_nodes":          acctest.Representation{RepType: acctest.Required, Create: `1`},
	}
	BdsbdsInstanceNodesWorkerRepresentation = map[string]interface{}{
		"shape":                    acctest.Representation{RepType: acctest.Required, Create: `VM.Standard2.1`, Update: `VM.Standard2.4`},
		"subnet_id":                acctest.Representation{RepType: acctest.Required, Create: `${oci_core_subnet.test_subnet.id}`},
		"block_volume_size_in_gbs": acctest.Representation{RepType: acctest.Required, Create: `150`},
		"number_of_nodes":          acctest.Representation{RepType: acctest.Required, Create: `3`, Update: `4`},
	}
	BdsbdsInstanceNetworkConfigRepresentation = map[string]interface{}{
		"cidr_block":              acctest.Representation{RepType: acctest.Optional, Create: `111.112.0.0/16`},
		"is_nat_gateway_required": acctest.Representation{RepType: acctest.Optional, Create: `false`},
	}

	BdsBdsInstanceResourceDependencies = acctest.GenerateResourceFromRepresentationMap("oci_core_subnet", "test_subnet", acctest.Required, acctest.Create,
		acctest.GetMultipleUpdatedRepresenationCopy(
			[]string{"cidr_block", "dns_label"},
			[]interface{}{acctest.Representation{RepType: acctest.Required, Create: `111.111.0.0/24`}, acctest.Representation{RepType: acctest.Required, Create: `bdssubnet`}},
			subnetRegionalRepresentation)) +
		acctest.GenerateResourceFromRepresentationMap("oci_core_vcn", "test_vcn", acctest.Required, acctest.Create, acctest.GetMultipleUpdatedRepresenationCopy(
			[]string{"cidr_block", "dns_label"},
			[]interface{}{acctest.Representation{RepType: acctest.Required, Create: `111.111.0.0/16`}, acctest.Representation{RepType: acctest.Required, Create: `bdsvcn`}},
			CoreVcnRepresentation)) +
		DefinedTagsDependencies
)

// issue-routing-tag: bds/default
func TestBdsBdsInstanceResource_basic(t *testing.T) {
	httpreplay.SetScenario("TestBdsBdsInstanceResource_basic")
	defer httpreplay.SaveScenario()

	config := acctest.ProviderTestConfig() + BdsBdsCapacityReservationResourceDependencies
	compartmentId := utils.GetEnvSettingWithBlankDefault("compartment_ocid")
	compartmentIdVariableStr := fmt.Sprintf("variable \"compartment_id\" { default = \"%s\" }\n", compartmentId)

	compartmentIdU := utils.GetEnvSettingWithDefault("compartment_id_for_update", compartmentId)
	compartmentIdUVariableStr := fmt.Sprintf("variable \"compartment_id_for_update\" { default = \"%s\" }\n", compartmentIdU)

	representation := acctest.RepresentationCopyWithNewProperties(
		acctest.GetMultipleUpdatedRepresenationCopy(
			[]string{"master_node.number_of_nodes", "util_node.number_of_nodes"},
			[]interface{}{bdsInstanceNodeGenericShapeRepresentation["number_of_nodes"], bdsInstanceNodeGenericShapeRepresentation["number_of_nodes"]},
			BdsBdsInstanceRepresentation),
		map[string]interface{}{
			"cluster_admin_password": bdsInstanceRepresentation["cluster_admin_password"],
			"is_high_availability":   bdsInstanceRepresentation["is_high_availability"],
			"is_secure":              bdsInstanceRepresentation["is_secure"],
			"lifecycle": acctest.RepresentationGroup{RepType: acctest.Required, Group: map[string]interface{}{
				"ignore_changes": acctest.Representation{RepType: acctest.Required, Create: []string{"bds_capacity_reservation_configurations"}},
			}},
		})
	dependencies := BdsBdsInstanceResourceDependencies + acctest.GenerateResourceFromRepresentationMap("oci_bds_bds_capacity_reservation",
		"test_bds_capacity_reservation", acctest.Required, acctest.Create, BdsBdsCapacityReservationRepresentation)
	afterMovesRepresentation := acctest.RepresentationCopyWithNewProperties(representation, map[string]interface{}{
		"move_instances_into_capacity_reservation_trigger":   acctest.Representation{RepType: acctest.Optional, Create: "1", Update: "1"},
		"move_instances_out_of_capacity_reservation_trigger": acctest.Representation{RepType: acctest.Optional, Create: "2", Update: "2"},
	})
	afterWorkerAdditionRepresentation := acctest.RepresentationCopyWithNewProperties(afterMovesRepresentation, map[string]interface{}{
		"worker_node": acctest.RepresentationGroup{RepType: acctest.Required, Group: acctest.RepresentationCopyWithNewProperties(
			afterMovesRepresentation["worker_node"].(acctest.RepresentationGroup).Group, map[string]interface{}{
				"number_of_nodes": acctest.Representation{RepType: acctest.Required, Create: "4"},
			})},
	})
	afterWorkerMoveOutRepresentation := acctest.RepresentationCopyWithNewProperties(afterWorkerAdditionRepresentation, map[string]interface{}{
		"move_instances_out_of_capacity_reservation_trigger": acctest.Representation{RepType: acctest.Optional, Create: "3", Update: "3"},
	})
	updateResourceConfig := dependencies + acctest.GenerateResourceFromRepresentationMap(
		"oci_bds_bds_instance", "test_bds_instance", acctest.Optional, acctest.Update, afterWorkerMoveOutRepresentation)

	resourceName := "oci_bds_bds_instance.test_bds_instance"
	datasourceName := "data.oci_bds_bds_instances.test_bds_instances"
	singularDatasourceName := "data.oci_bds_bds_instance.test_bds_instance"

	var resId, resId2 string
	reservationName := "oci_bds_bds_capacity_reservation.test_bds_capacity_reservation"
	// Save TF content to Create resource with optional properties. This has to be exactly the same as the config part in the "Create with optionals" step in the test.
	acctest.SaveConfigContent(config+compartmentIdVariableStr+dependencies+
		acctest.GenerateResourceFromRepresentationMap("oci_bds_bds_instance", "test_bds_instance", acctest.Optional, acctest.Create, representation), "bds", "bdsInstance", t)

	acctest.ResourceTest(t, testAccCheckBdsBdsInstanceDestroy, []resource.TestStep{
		// verify Create
		{
			Config: config + compartmentIdVariableStr + dependencies +
				acctest.GenerateResourceFromRepresentationMap("oci_bds_bds_instance", "test_bds_instance", acctest.Required, acctest.Create, representation),
			Check: acctest.ComposeAggregateTestCheckFuncWrapper(
				resource.TestCheckResourceAttr(resourceName, "cluster_admin_password", "T3JhY2xlVGVhbVVTQSExMjM="),
				resource.TestCheckResourceAttrSet(resourceName, "cluster_public_key"),
				resource.TestCheckResourceAttr(resourceName, "cluster_version", "ODH2_0"),
				resource.TestCheckResourceAttr(resourceName, "compartment_id", compartmentId),
				resource.TestCheckResourceAttr(resourceName, "is_high_availability", "true"),
				resource.TestCheckResourceAttr(resourceName, "is_secure", "true"),
				resource.TestCheckResourceAttr(resourceName, "nodes.#", "7"),
				resource.TestCheckResourceAttrSet(resourceName, "nodes.0.node_type"),
				resource.TestCheckResourceAttrSet(resourceName, "nodes.0.shape"),
				resource.TestCheckResourceAttrSet(resourceName, "nodes.0.subnet_id"),

				func(s *terraform.State) (err error) {
					resId, err = acctest.FromInstanceState(s, resourceName, "id")
					return err
				},
			),
		},

		// delete before next Create
		{
			Config: config + compartmentIdVariableStr + dependencies,
		},
		// verify Create with optionals and reserved capacity
		{
			Config: config + compartmentIdVariableStr + dependencies +
				acctest.GenerateResourceFromRepresentationMap("oci_bds_bds_instance", "test_bds_instance", acctest.Optional, acctest.Create, representation),
			Check: acctest.ComposeAggregateTestCheckFuncWrapper(
				resource.TestCheckResourceAttr(resourceName, "cluster_admin_password", "T3JhY2xlVGVhbVVTQSExMjM="),
				resource.TestCheckResourceAttrSet(resourceName, "cluster_public_key"),
				resource.TestCheckResourceAttr(resourceName, "cluster_version", "ODH2_0"),
				resource.TestCheckResourceAttr(resourceName, "compartment_id", compartmentId),
				resource.TestCheckResourceAttr(resourceName, "display_name", "displayName"),
				resource.TestCheckResourceAttr(resourceName, "freeform_tags.%", "1"),
				resource.TestCheckResourceAttrSet(resourceName, "id"),
				resource.TestCheckResourceAttrSet(resourceName, "is_cloud_sql_configured"),
				resource.TestCheckResourceAttr(resourceName, "is_high_availability", "true"),
				resource.TestCheckResourceAttr(resourceName, "is_secure", "true"),
				resource.TestCheckResourceAttr(resourceName, "network_config.#", "1"),
				resource.TestCheckResourceAttr(resourceName, "network_config.0.cidr_block", "111.112.0.0/16"),
				resource.TestCheckResourceAttr(resourceName, "network_config.0.is_nat_gateway_required", "false"),
				resource.TestCheckResourceAttrSet(resourceName, "nodes.0.availability_domain"),
				resource.TestCheckResourceAttrSet(resourceName, "nodes.0.display_name"),
				resource.TestCheckResourceAttrSet(resourceName, "nodes.0.fault_domain"),
				resource.TestCheckResourceAttrSet(resourceName, "nodes.0.instance_id"),
				resource.TestCheckResourceAttrSet(resourceName, "nodes.0.node_type"),
				resource.TestCheckResourceAttrSet(resourceName, "nodes.0.shape"),
				resource.TestCheckResourceAttrSet(resourceName, "nodes.0.state"),
				resource.TestCheckResourceAttrSet(resourceName, "nodes.0.subnet_id"),
				resource.TestCheckResourceAttrSet(resourceName, "nodes.0.time_created"),
				resource.TestCheckResourceAttr(resourceName, "number_of_nodes", "7"),
				resource.TestCheckResourceAttrSet(resourceName, "state"),

				func(s *terraform.State) (err error) {
					resId, err = acctest.FromInstanceState(s, resourceName, "id")
					if err != nil {
						return err
					}
					if err := testAccCheckBdsBdsInstanceCapacityReservationAssignments(s, resourceName, reservationName, 7, true); err != nil {
						return err
					}
					if isEnableExportCompartment, _ := strconv.ParseBool(utils.GetEnvSettingWithDefault("enable_export_compartment", "true")); isEnableExportCompartment {
						if errExport := resourcediscovery.TestExportCompartmentWithResourceName(&resId, &compartmentId, resourceName); errExport != nil {
							return errExport
						}
					}
					return err
				},
			),
		},

		// Exercise one action per update; keep the other trigger unchanged.
		{
			Config: config + compartmentIdVariableStr + dependencies +
				acctest.GenerateResourceFromRepresentationMap("oci_bds_bds_instance", "test_bds_instance", acctest.Optional, acctest.Create,
					acctest.RepresentationCopyWithNewProperties(representation, map[string]interface{}{
						"move_instances_into_capacity_reservation_trigger":   acctest.Representation{RepType: acctest.Optional, Create: "0"},
						"move_instances_out_of_capacity_reservation_trigger": acctest.Representation{RepType: acctest.Optional, Create: "1"},
					})),
			Check: acctest.ComposeAggregateTestCheckFuncWrapper(
				resource.TestCheckResourceAttr(resourceName, "move_instances_into_capacity_reservation_trigger", "0"),
				resource.TestCheckResourceAttr(resourceName, "move_instances_out_of_capacity_reservation_trigger", "1"),
				func(s *terraform.State) (err error) {
					resId2, err = acctest.FromInstanceState(s, resourceName, "id")
					if err != nil {
						return err
					}
					if resId != resId2 {
						return fmt.Errorf("resource recreated when it was supposed to be updated")
					}
					return testAccCheckBdsBdsInstanceCapacityReservationAssignments(s, resourceName, reservationName, 7, false)
				},
			),
		},
		{
			Config: config + compartmentIdVariableStr + dependencies +
				acctest.GenerateResourceFromRepresentationMap("oci_bds_bds_instance", "test_bds_instance", acctest.Optional, acctest.Create,
					acctest.RepresentationCopyWithNewProperties(representation, map[string]interface{}{
						"move_instances_into_capacity_reservation_trigger":   acctest.Representation{RepType: acctest.Optional, Create: "1"},
						"move_instances_out_of_capacity_reservation_trigger": acctest.Representation{RepType: acctest.Optional, Create: "1"},
					})),
			Check: acctest.ComposeAggregateTestCheckFuncWrapper(
				resource.TestCheckResourceAttr(resourceName, "move_instances_into_capacity_reservation_trigger", "1"),
				resource.TestCheckResourceAttr(resourceName, "move_instances_out_of_capacity_reservation_trigger", "1"),
				func(s *terraform.State) (err error) {
					resId2, err = acctest.FromInstanceState(s, resourceName, "id")
					if err != nil {
						return err
					}
					if resId != resId2 {
						return fmt.Errorf("resource recreated when it was supposed to be updated")
					}
					return testAccCheckBdsBdsInstanceCapacityReservationAssignments(s, resourceName, reservationName, 7, true)
				},
			),
		},
		// Leave the existing nodes on-demand before changing compartments.
		{
			Config: config + compartmentIdVariableStr + dependencies +
				acctest.GenerateResourceFromRepresentationMap("oci_bds_bds_instance", "test_bds_instance", acctest.Optional, acctest.Create,
					acctest.RepresentationCopyWithNewProperties(representation, map[string]interface{}{
						"move_instances_into_capacity_reservation_trigger":   acctest.Representation{RepType: acctest.Optional, Create: "1"},
						"move_instances_out_of_capacity_reservation_trigger": acctest.Representation{RepType: acctest.Optional, Create: "2"},
					})),
			Check: acctest.ComposeAggregateTestCheckFuncWrapper(
				resource.TestCheckResourceAttr(resourceName, "move_instances_into_capacity_reservation_trigger", "1"),
				resource.TestCheckResourceAttr(resourceName, "move_instances_out_of_capacity_reservation_trigger", "2"),
				func(s *terraform.State) (err error) {
					resId2, err = acctest.FromInstanceState(s, resourceName, "id")
					if err != nil {
						return err
					}
					if resId != resId2 {
						return fmt.Errorf("resource recreated when it was supposed to be updated")
					}
					return testAccCheckBdsBdsInstanceCapacityReservationAssignments(s, resourceName, reservationName, 7, false)
				},
			),
		},

		// verify Update to the compartment (the compartment will be switched back in the next step)
		{
			Config: config + compartmentIdVariableStr + compartmentIdUVariableStr + dependencies +
				acctest.GenerateResourceFromRepresentationMap("oci_bds_bds_instance", "test_bds_instance", acctest.Optional, acctest.Create,
					acctest.RepresentationCopyWithNewProperties(afterMovesRepresentation, map[string]interface{}{
						"compartment_id": acctest.Representation{RepType: acctest.Required, Create: `${var.compartment_id_for_update}`},
					})),
			Check: acctest.ComposeAggregateTestCheckFuncWrapper(
				resource.TestCheckResourceAttr(resourceName, "cluster_admin_password", "T3JhY2xlVGVhbVVTQSExMjM="),
				resource.TestCheckResourceAttrSet(resourceName, "cluster_public_key"),
				resource.TestCheckResourceAttr(resourceName, "cluster_version", "ODH2_0"),
				resource.TestCheckResourceAttr(resourceName, "compartment_id", compartmentIdU),
				resource.TestCheckResourceAttr(resourceName, "display_name", "displayName"),
				resource.TestCheckResourceAttr(resourceName, "freeform_tags.%", "1"),
				resource.TestCheckResourceAttrSet(resourceName, "id"),
				resource.TestCheckResourceAttrSet(resourceName, "is_cloud_sql_configured"),
				resource.TestCheckResourceAttr(resourceName, "is_high_availability", "true"),
				resource.TestCheckResourceAttr(resourceName, "is_secure", "true"),
				resource.TestCheckResourceAttr(resourceName, "network_config.#", "1"),
				resource.TestCheckResourceAttr(resourceName, "network_config.0.cidr_block", "111.112.0.0/16"),
				resource.TestCheckResourceAttr(resourceName, "network_config.0.is_nat_gateway_required", "false"),
				resource.TestCheckResourceAttr(resourceName, "nodes.#", "7"),
				resource.TestCheckResourceAttrSet(resourceName, "nodes.0.availability_domain"),
				resource.TestCheckResourceAttrSet(resourceName, "nodes.0.display_name"),
				resource.TestCheckResourceAttrSet(resourceName, "nodes.0.fault_domain"),
				resource.TestCheckResourceAttrSet(resourceName, "nodes.0.instance_id"),
				resource.TestCheckResourceAttrSet(resourceName, "nodes.0.node_type"),
				resource.TestCheckResourceAttrSet(resourceName, "nodes.0.shape"),
				resource.TestCheckResourceAttrSet(resourceName, "nodes.0.state"),
				resource.TestCheckResourceAttrSet(resourceName, "nodes.0.subnet_id"),
				resource.TestCheckResourceAttrSet(resourceName, "nodes.0.time_created"),
				resource.TestCheckResourceAttr(resourceName, "number_of_nodes", "7"),
				resource.TestCheckResourceAttrSet(resourceName, "state"),

				func(s *terraform.State) (err error) {
					resId2, err = acctest.FromInstanceState(s, resourceName, "id")
					if resId != resId2 {
						return fmt.Errorf("resource recreated when it was supposed to be updated")
					}
					return err
				},
			),
		},

		// Add the worker at the existing size before moving it out and resizing nodes.
		{
			Config: config + compartmentIdVariableStr + dependencies +
				acctest.GenerateResourceFromRepresentationMap("oci_bds_bds_instance", "test_bds_instance", acctest.Optional, acctest.Create, afterWorkerAdditionRepresentation),
			Check: acctest.ComposeAggregateTestCheckFuncWrapper(
				resource.TestCheckResourceAttr(resourceName, "state", "ACTIVE"),
				resource.TestCheckResourceAttr(resourceName, "is_high_availability", "true"),
				resource.TestCheckResourceAttr(resourceName, "is_secure", "true"),
				resource.TestCheckResourceAttr(resourceName, "nodes.#", "8"),
				resource.TestCheckResourceAttr(resourceName, "number_of_nodes", "8"),
				resource.TestCheckResourceAttr(resourceName, "worker_node.0.number_of_nodes", "4"),
				resource.TestCheckResourceAttr(resourceName, "worker_node.0.shape", "VM.Standard2.1"),
				resource.TestCheckResourceAttr(resourceName, "move_instances_into_capacity_reservation_trigger", "1"),
				resource.TestCheckResourceAttr(resourceName, "move_instances_out_of_capacity_reservation_trigger", "2"),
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

		// New nodes use the associated reservation; move them out before resizing.
		{
			Config: config + compartmentIdVariableStr + dependencies +
				acctest.GenerateResourceFromRepresentationMap("oci_bds_bds_instance", "test_bds_instance", acctest.Optional, acctest.Create, afterWorkerMoveOutRepresentation),
			Check: acctest.ComposeAggregateTestCheckFuncWrapper(
				resource.TestCheckResourceAttr(resourceName, "state", "ACTIVE"),
				resource.TestCheckResourceAttr(resourceName, "nodes.#", "8"),
				resource.TestCheckResourceAttr(resourceName, "worker_node.0.number_of_nodes", "4"),
				resource.TestCheckResourceAttr(resourceName, "worker_node.0.shape", "VM.Standard2.1"),
				resource.TestCheckResourceAttr(resourceName, "move_instances_into_capacity_reservation_trigger", "1"),
				resource.TestCheckResourceAttr(resourceName, "move_instances_out_of_capacity_reservation_trigger", "3"),
				func(s *terraform.State) (err error) {
					resId2, err = acctest.FromInstanceState(s, resourceName, "id")
					if err != nil {
						return err
					}
					if resId != resId2 {
						return fmt.Errorf("resource recreated when it was supposed to be updated")
					}
					return testAccCheckBdsBdsInstanceCapacityReservationAssignments(s, resourceName, reservationName, 8, false)
				},
			),
		},

		// verify updates to updatable parameters
		{
			Config: config + compartmentIdVariableStr + dependencies +
				acctest.GenerateResourceFromRepresentationMap("oci_bds_bds_instance", "test_bds_instance", acctest.Optional, acctest.Update, afterWorkerMoveOutRepresentation),
			Check: acctest.ComposeAggregateTestCheckFuncWrapper(
				resource.TestCheckResourceAttr(resourceName, "cluster_admin_password", "T3JhY2xlVGVhbVVTQSExMjM="),
				resource.TestCheckResourceAttrSet(resourceName, "cluster_public_key"),
				resource.TestCheckResourceAttr(resourceName, "cluster_version", "ODH2_0"),
				resource.TestCheckResourceAttr(resourceName, "compartment_id", compartmentId),
				resource.TestCheckResourceAttr(resourceName, "display_name", "displayName2"),
				resource.TestCheckResourceAttr(resourceName, "freeform_tags.%", "1"),
				resource.TestCheckResourceAttrSet(resourceName, "id"),
				resource.TestCheckResourceAttrSet(resourceName, "is_cloud_sql_configured"),
				resource.TestCheckResourceAttr(resourceName, "is_high_availability", "true"),
				resource.TestCheckResourceAttr(resourceName, "is_secure", "true"),
				resource.TestCheckResourceAttr(resourceName, "network_config.#", "1"),
				resource.TestCheckResourceAttr(resourceName, "network_config.0.cidr_block", "111.112.0.0/16"),
				resource.TestCheckResourceAttr(resourceName, "network_config.0.is_nat_gateway_required", "false"),
				resource.TestCheckResourceAttr(resourceName, "nodes.#", "8"),
				resource.TestCheckResourceAttrSet(resourceName, "nodes.0.availability_domain"),
				resource.TestCheckResourceAttrSet(resourceName, "nodes.0.display_name"),
				resource.TestCheckResourceAttrSet(resourceName, "nodes.0.fault_domain"),
				resource.TestCheckResourceAttrSet(resourceName, "nodes.0.instance_id"),
				resource.TestCheckResourceAttrSet(resourceName, "nodes.0.node_type"),
				resource.TestCheckResourceAttrSet(resourceName, "nodes.0.shape"),
				resource.TestCheckResourceAttrSet(resourceName, "nodes.0.state"),
				resource.TestCheckResourceAttrSet(resourceName, "nodes.0.subnet_id"),
				resource.TestCheckResourceAttrSet(resourceName, "nodes.0.time_created"),
				resource.TestCheckResourceAttr(resourceName, "number_of_nodes", "8"),
				resource.TestCheckResourceAttrSet(resourceName, "state"),
				resource.TestCheckResourceAttr(resourceName, "master_node.0.shape", "VM.Standard2.8"),
				resource.TestCheckResourceAttr(resourceName, "worker_node.0.shape", "VM.Standard2.4"),
				resource.TestCheckResourceAttr(resourceName, "util_node.0.shape", "VM.Standard2.8"),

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
				acctest.GenerateDataSourceFromRepresentationMap("oci_bds_bds_instances", "test_bds_instances", acctest.Optional, acctest.Update, BdsbdsInstanceDataSourceRepresentation) +
				compartmentIdVariableStr + dependencies +
				acctest.GenerateResourceFromRepresentationMap("oci_bds_bds_instance", "test_bds_instance", acctest.Optional, acctest.Update, afterWorkerMoveOutRepresentation),
			Check: acctest.ComposeAggregateTestCheckFuncWrapper(
				resource.TestCheckResourceAttr(datasourceName, "compartment_id", compartmentId),
				resource.TestCheckResourceAttr(datasourceName, "display_name", "displayName2"),
				resource.TestCheckResourceAttr(datasourceName, "state", "ACTIVE"),

				resource.TestCheckResourceAttr(datasourceName, "bds_instances.#", "1"),
				resource.TestCheckResourceAttr(datasourceName, "bds_instances.0.cluster_version", "ODH2_0"),
				resource.TestCheckResourceAttr(datasourceName, "bds_instances.0.compartment_id", compartmentId),
				resource.TestCheckResourceAttr(datasourceName, "bds_instances.0.display_name", "displayName2"),
				resource.TestCheckResourceAttr(datasourceName, "bds_instances.0.freeform_tags.%", "1"),
				resource.TestCheckResourceAttrSet(datasourceName, "bds_instances.0.id"),
				resource.TestCheckResourceAttrSet(datasourceName, "bds_instances.0.is_cloud_sql_configured"),
				resource.TestCheckResourceAttr(datasourceName, "bds_instances.0.is_high_availability", "true"),
				resource.TestCheckResourceAttr(datasourceName, "bds_instances.0.is_secure", "true"),
				resource.TestCheckResourceAttrSet(datasourceName, "bds_instances.0.number_of_nodes"),
				resource.TestCheckResourceAttrSet(datasourceName, "bds_instances.0.state"),
				resource.TestCheckResourceAttrSet(datasourceName, "bds_instances.0.time_created"),
			),
		},
		// verify singular datasource
		{
			Config: config +
				acctest.GenerateDataSourceFromRepresentationMap("oci_bds_bds_instance", "test_bds_instance", acctest.Required, acctest.Create, BdsBdsbdsInstanceSingularDataSourceRepresentation) +
				compartmentIdVariableStr + updateResourceConfig,
			Check: acctest.ComposeAggregateTestCheckFuncWrapper(
				resource.TestCheckResourceAttrSet(singularDatasourceName, "bds_instance_id"),
				resource.TestCheckResourceAttr(singularDatasourceName, "cloud_sql_details.#", "0"),
				resource.TestCheckResourceAttr(singularDatasourceName, "cluster_details.#", "1"),
				resource.TestCheckResourceAttr(singularDatasourceName, "cluster_version", "ODH2_0"),
				resource.TestCheckResourceAttrSet(singularDatasourceName, "cluster_details.0.bd_cell_version"),
				resource.TestCheckResourceAttrSet(singularDatasourceName, "cluster_details.0.bds_version"),
				resource.TestCheckResourceAttrSet(singularDatasourceName, "cluster_details.0.csql_cell_version"),
				resource.TestCheckResourceAttrSet(singularDatasourceName, "cluster_details.0.db_version"),
				resource.TestCheckResourceAttrSet(singularDatasourceName, "cluster_details.0.os_version"),
				resource.TestCheckResourceAttr(singularDatasourceName, "compartment_id", compartmentId),
				//resource.TestCheckResourceAttrSet(singularDatasourceName, "created_by"), //empty
				resource.TestCheckResourceAttr(singularDatasourceName, "display_name", "displayName2"),
				resource.TestCheckResourceAttr(singularDatasourceName, "freeform_tags.%", "1"),
				resource.TestCheckResourceAttrSet(singularDatasourceName, "id"),
				resource.TestCheckResourceAttrSet(singularDatasourceName, "is_cloud_sql_configured"),
				resource.TestCheckResourceAttr(singularDatasourceName, "is_high_availability", "true"),
				resource.TestCheckResourceAttr(singularDatasourceName, "is_secure", "true"),
				resource.TestCheckResourceAttr(singularDatasourceName, "network_config.#", "1"),
				resource.TestCheckResourceAttr(singularDatasourceName, "network_config.0.cidr_block", "111.112.0.0/16"),
				resource.TestCheckResourceAttr(singularDatasourceName, "network_config.0.is_nat_gateway_required", "false"),
				resource.TestCheckResourceAttr(singularDatasourceName, "nodes.#", "8"),
				resource.TestCheckResourceAttrSet(singularDatasourceName, "nodes.0.availability_domain"),
				resource.TestCheckResourceAttrSet(singularDatasourceName, "nodes.0.display_name"),
				resource.TestCheckResourceAttrSet(singularDatasourceName, "nodes.0.fault_domain"),
				resource.TestCheckResourceAttrSet(singularDatasourceName, "nodes.0.hostname"),
				resource.TestCheckResourceAttrSet(singularDatasourceName, "nodes.0.image_id"),
				resource.TestCheckResourceAttrSet(singularDatasourceName, "nodes.0.instance_id"),
				resource.TestCheckResourceAttrSet(singularDatasourceName, "nodes.0.ip_address"),

				resource.TestCheckResourceAttrSet(singularDatasourceName, "nodes.0.node_type"),
				resource.TestCheckResourceAttrSet(singularDatasourceName, "nodes.0.shape"),

				resource.TestCheckResourceAttrSet(singularDatasourceName, "nodes.0.state"),
				resource.TestCheckResourceAttrSet(singularDatasourceName, "nodes.0.time_created"),
				resource.TestCheckResourceAttrSet(singularDatasourceName, "number_of_nodes"),
				resource.TestCheckResourceAttrSet(singularDatasourceName, "state"),
				resource.TestCheckResourceAttrSet(singularDatasourceName, "time_created"),
			),
		},
		// verify resource import
		{
			Config:            config + compartmentIdVariableStr + updateResourceConfig,
			ImportState:       true,
			ImportStateVerify: true,
			ImportStateVerifyIgnore: []string{
				"cluster_admin_password",
				"cluster_public_key",
				"master_node.0.shape_config",
				"util_node.0.shape_config",
				"worker_node.0.shape_config",
				"bds_capacity_reservation_configurations",
				"move_instances_into_capacity_reservation_trigger",
				"move_instances_out_of_capacity_reservation_trigger",
			},
			ResourceName: resourceName,
		},
	})
}

func testAccCheckBdsBdsInstanceCapacityReservationAssignments(s *terraform.State, resourceName, reservationName string, expectedNodes int, reserved bool) error {
	instance, ok := s.RootModule().Resources[resourceName]
	if !ok {
		return fmt.Errorf("cluster is missing from test state")
	}
	reservation, ok := s.RootModule().Resources[reservationName]
	if !ok {
		return fmt.Errorf("BDS reservation is missing from test state")
	}
	expected := map[string]bool{}
	for _, domain := range []string{"domain1reservation_id", "domain2reservation_id", "domain3reservation_id"} {
		id := reservation.Primary.Attributes["compute_capacity_reservations.0."+domain]
		if id == "" {
			return fmt.Errorf("missing backing reservation %s", domain)
		}
		expected[id] = true
	}
	clients := acctest.TestAccProvider.Meta().(*tf_client.OracleClients)
	cluster, err := clients.BdsClient().GetBdsInstance(context.Background(), oci_bds.GetBdsInstanceRequest{
		BdsInstanceId: common.String(instance.Primary.ID),
	})
	if err != nil {
		return err
	}
	if cluster.LifecycleState != oci_bds.BdsInstanceLifecycleStateActive || len(cluster.Nodes) != expectedNodes {
		return fmt.Errorf("expected an ACTIVE %d-node cluster, got %s with %d nodes", expectedNodes, cluster.LifecycleState, len(cluster.Nodes))
	}
	for _, node := range cluster.Nodes {
		if node.InstanceId == nil || *node.InstanceId == "" {
			return fmt.Errorf("cluster returned a node without a Compute instance OCID")
		}
		// Use BDS's node assignment; managed nodes need not be directly visible through Compute.
		actual := ""
		if node.ComputeCapacityReservationId != nil {
			actual = *node.ComputeCapacityReservationId
		}
		if (reserved && !expected[actual]) || (!reserved && actual != "") {
			return fmt.Errorf("node %s: expected reserved=%t, got reservation %q", *node.InstanceId, reserved, actual)
		}
	}
	return nil
}

func testAccCheckBdsBdsInstanceDestroy(s *terraform.State) error {
	noResourceFound := true
	client := acctest.TestAccProvider.Meta().(*tf_client.OracleClients).BdsClient()
	for _, rs := range s.RootModule().Resources {
		if rs.Type == "oci_bds_bds_instance" {
			noResourceFound = false
			request := oci_bds.GetBdsInstanceRequest{}

			tmp := rs.Primary.ID
			request.BdsInstanceId = &tmp

			request.RequestMetadata.RetryPolicy = tfresource.GetRetryPolicy(true, "bds")

			response, err := client.GetBdsInstance(context.Background(), request)

			if err == nil {
				deletedLifecycleStates := map[string]bool{
					string(oci_bds.BdsInstanceLifecycleStateDeleted): true,
				}
				if _, ok := deletedLifecycleStates[string(response.LifecycleState)]; !ok {
					//resource lifecycle state is not in expected deleted lifecycle states.
					return fmt.Errorf("resource lifecycle state: %s is not in expected deleted lifecycle states", response.LifecycleState)
				}
				//resource lifecycle state is in expected deleted lifecycle states. continue with next one.
				continue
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

func init() {
	if acctest.DependencyGraph == nil {
		acctest.InitDependencyGraph()
	}
	if !acctest.InSweeperExcludeList("BdsBdsInstance") {
		resource.AddTestSweepers("BdsBdsInstance", &resource.Sweeper{
			Name:         "BdsBdsInstance",
			Dependencies: acctest.DependencyGraph["bdsInstance"],
			F:            sweepBdsBdsInstanceResource,
		})
	}
}

func sweepBdsBdsInstanceResource(compartment string) error {
	bdsClient := acctest.GetTestClients(&schema.ResourceData{}).BdsClient()
	bdsInstanceIds, err := getBdsInstanceIds(compartment)
	if err != nil {
		return err
	}
	for _, bdsInstanceId := range bdsInstanceIds {
		if ok := acctest.SweeperDefaultResourceId[bdsInstanceId]; !ok {
			deleteBdsInstanceRequest := oci_bds.DeleteBdsInstanceRequest{}

			deleteBdsInstanceRequest.BdsInstanceId = &bdsInstanceId

			deleteBdsInstanceRequest.RequestMetadata.RetryPolicy = tfresource.GetRetryPolicy(true, "bds")
			_, error := bdsClient.DeleteBdsInstance(context.Background(), deleteBdsInstanceRequest)
			if error != nil {
				fmt.Printf("Error deleting BdsInstance %s %s, It is possible that the resource is already deleted. Please verify manually \n", bdsInstanceId, error)
				continue
			}
			acctest.WaitTillCondition(acctest.TestAccProvider, &bdsInstanceId, bdsInstanceSweepWaitCondition, time.Duration(3*time.Minute),
				bdsInstanceSweepResponseFetchOperation, "bds", true)
		}
	}
	return nil
}

func getBdsInstanceIds(compartment string) ([]string, error) {
	ids := acctest.GetResourceIdsToSweep(compartment, "BdsInstanceId")
	if ids != nil {
		return ids, nil
	}
	var resourceIds []string
	compartmentId := compartment
	bdsClient := acctest.GetTestClients(&schema.ResourceData{}).BdsClient()

	listBdsInstancesRequest := oci_bds.ListBdsInstancesRequest{}
	listBdsInstancesRequest.CompartmentId = &compartmentId
	listBdsInstancesRequest.LifecycleState = oci_bds.BdsInstanceLifecycleStateActive
	listBdsInstancesResponse, err := bdsClient.ListBdsInstances(context.Background(), listBdsInstancesRequest)

	if err != nil {
		return resourceIds, fmt.Errorf("Error getting BdsInstance list for compartment id : %s , %s \n", compartmentId, err)
	}
	for _, bdsInstance := range listBdsInstancesResponse.Items {
		id := *bdsInstance.Id
		resourceIds = append(resourceIds, id)
		acctest.AddResourceIdToSweeperResourceIdMap(compartmentId, "BdsInstanceId", id)
	}
	return resourceIds, nil
}

func bdsInstanceSweepWaitCondition(response common.OCIOperationResponse) bool {
	// Only stop if the resource is available beyond 3 mins. As there could be an issue for the sweeper to delete the resource and manual intervention required.
	if bdsInstanceResponse, ok := response.Response.(oci_bds.GetBdsInstanceResponse); ok {
		return bdsInstanceResponse.LifecycleState != oci_bds.BdsInstanceLifecycleStateDeleted
	}
	return false
}

func bdsInstanceSweepResponseFetchOperation(client *tf_client.OracleClients, resourceId *string, retryPolicy *common.RetryPolicy) error {
	_, err := client.BdsClient().GetBdsInstance(context.Background(), oci_bds.GetBdsInstanceRequest{
		BdsInstanceId: resourceId,
		RequestMetadata: common.RequestMetadata{
			RetryPolicy: retryPolicy,
		},
	})
	return err
}
