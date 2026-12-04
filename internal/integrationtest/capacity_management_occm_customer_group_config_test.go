// Copyright (c) 2017, 2024, Oracle and/or its affiliates. All rights reserved.
// Licensed under the Mozilla Public License v2.0

package integrationtest

import (
	"fmt"
	"os"
	"testing"

	"github.com/hashicorp/terraform-plugin-testing/helper/resource"

	"github.com/oracle/terraform-provider-oci/httpreplay"
	"github.com/oracle/terraform-provider-oci/internal/acctest"

	"github.com/oracle/terraform-provider-oci/internal/utils"
)

var (
	CapacityManagementOccmCustomerGroupConfigSingularDataSourceRepresentation = map[string]interface{}{
		"compartment_id": acctest.Representation{RepType: acctest.Required, Create: `${var.compartment_id}`},
	}

	CapacityManagementOccmCustomerGroupConfigResourceConfig = ""
)

// issue-routing-tag: capacity_management/default
func TestCapacityManagementOccmCustomerGroupConfigResource_basic(t *testing.T) {
	if os.Getenv("TF_ACC") == "" {
		t.Skip("acceptance test requires TF_ACC")
	}
	httpreplay.SetScenario("TestCapacityManagementOccmCustomerGroupConfigResource_basic")
	defer httpreplay.SaveScenario()

	config := acctest.ProviderTestConfig()

	compartmentId := utils.GetEnvSettingWithBlankDefault("compartment_ocid")
	compartmentIdVariableStr := fmt.Sprintf("variable \"compartment_id\" { default = \"%s\" }\n", compartmentId)

	singularDatasourceName := "data.oci_capacity_management_occm_customer_group_config.test_occm_customer_group_config"

	acctest.SaveConfigContent(config+compartmentIdVariableStr+acctest.GenerateDataSourceFromRepresentationMap("oci_capacity_management_occm_customer_group_config", "test_occm_customer_group_config", acctest.Required, acctest.Create, CapacityManagementOccmCustomerGroupConfigSingularDataSourceRepresentation), "capacitymanagement", "occm_customer_group_config", t)

	acctest.ResourceTest(t, nil, []resource.TestStep{
		// verify singular datasource
		{
			Config: config +
				acctest.GenerateDataSourceFromRepresentationMap("oci_capacity_management_occm_customer_group_config", "test_occm_customer_group_config", acctest.Required, acctest.Create, CapacityManagementOccmCustomerGroupConfigSingularDataSourceRepresentation) +
				compartmentIdVariableStr + CapacityManagementOccmCustomerGroupConfigResourceConfig,
			Check: acctest.ComposeAggregateTestCheckFuncWrapper(
				resource.TestCheckResourceAttr(singularDatasourceName, "compartment_id", compartmentId),

				resource.TestCheckResourceAttrSet(singularDatasourceName, "id"),
				resource.TestCheckResourceAttrSet(singularDatasourceName, "items.#"),
			),
		},
	})
}
