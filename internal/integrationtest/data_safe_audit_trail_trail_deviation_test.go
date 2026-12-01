// Copyright (c) 2017, 2024, Oracle and/or its affiliates. All rights reserved.
// Licensed under the Mozilla Public License v2.0

package integrationtest

import (
	"fmt"
	"testing"

	"github.com/hashicorp/terraform-plugin-testing/helper/resource"

	"github.com/oracle/terraform-provider-oci/httpreplay"
	"github.com/oracle/terraform-provider-oci/internal/acctest"

	"github.com/oracle/terraform-provider-oci/internal/utils"
)

var (
	DataSafeAuditTrailTrailDeviationDataSourceRepresentation = map[string]interface{}{
		"audit_trail_id":     acctest.Representation{RepType: acctest.Required, Create: `${var.trail_id}`},
		"deviation_type":     acctest.Representation{RepType: acctest.Optional, Create: `STATUS_DEVIATION`},
		"target_database_id": acctest.Representation{RepType: acctest.Optional, Create: `${var.target_id}`},
	}
)

// issue-routing-tag: data_safe/default
func TestDataSafeAuditTrailTrailDeviationResource_basic(t *testing.T) {
	httpreplay.SetScenario("TestDataSafeAuditTrailTrailDeviationResource_basic")
	defer httpreplay.SaveScenario()

	config := acctest.ProviderTestConfig()

	trailId := utils.GetEnvSettingWithBlankDefault("trail_ocid")
	trailIdVariableStr := fmt.Sprintf("variable \"trail_id\" { default = \"%s\" }\n", trailId)

	targetId := utils.GetEnvSettingWithBlankDefault("target_ocid")
	targetIdVariableStr := fmt.Sprintf("variable \"target_id\" { default = \"%s\" }\n", targetId)

	datasourceName := "data.oci_data_safe_audit_trail_trail_deviations.test_audit_trail_trail_deviations"

	acctest.SaveConfigContent("", "", "", t)

	acctest.ResourceTest(t, nil, []resource.TestStep{
		// verify datasource
		{
			Config: config +
				acctest.GenerateDataSourceFromRepresentationMap("oci_data_safe_audit_trail_trail_deviations", "test_audit_trail_trail_deviations", acctest.Optional, acctest.Create, DataSafeAuditTrailTrailDeviationDataSourceRepresentation) +
				trailIdVariableStr + targetIdVariableStr,
			Check: acctest.ComposeAggregateTestCheckFuncWrapper(
				resource.TestCheckResourceAttrSet(datasourceName, "audit_trail_id"),
				resource.TestCheckResourceAttr(datasourceName, "deviation_type", "STATUS_DEVIATION"),
				resource.TestCheckResourceAttrSet(datasourceName, "target_database_id"),

				resource.TestCheckResourceAttrSet(datasourceName, "trail_deviation_collection.#"),
				resource.TestCheckResourceAttr(datasourceName, "trail_deviation_collection.0.items.#", "1"),
			),
		},
	})
}
