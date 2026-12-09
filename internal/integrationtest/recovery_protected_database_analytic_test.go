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
	RecoveryProtectedDatabaseAnalyticDataSourceRepresentation = map[string]interface{}{
		"compartment_id":         acctest.Representation{RepType: acctest.Optional, Create: `${var.compartment_id}`},
		"group_by":               acctest.Representation{RepType: acctest.Optional, Create: []string{`HEALTH`}},
		"metric_name":            acctest.Representation{RepType: acctest.Optional, Create: []string{`COUNT`}},
		"should_include_deleted": acctest.Representation{RepType: acctest.Optional, Create: `false`},
	}
)

// issue-routing-tag: recovery/default
func TestRecoveryProtectedDatabaseAnalyticResource_basic(t *testing.T) {
	httpreplay.SetScenario("TestRecoveryProtectedDatabaseAnalyticResource_basic")
	defer httpreplay.SaveScenario()

	config := acctest.ProviderTestConfig()

	compartmentId := utils.GetEnvSettingWithBlankDefault("compartment_ocid")
	compartmentIdVariableStr := fmt.Sprintf("variable \"compartment_id\" { default = \"%s\" }\n", compartmentId)

	datasourceName := "data.oci_recovery_protected_database_analytics.test_protected_database_analytics"

	acctest.SaveConfigContent("", "", "", t)

	acctest.ResourceTest(t, nil, []resource.TestStep{
		// verify datasource
		{
			Config: config +
				acctest.GenerateDataSourceFromRepresentationMap("oci_recovery_protected_database_analytics", "test_protected_database_analytics", acctest.Optional, acctest.Create, RecoveryProtectedDatabaseAnalyticDataSourceRepresentation) +
				compartmentIdVariableStr,
			Check: acctest.ComposeAggregateTestCheckFuncWrapper(
				resource.TestCheckResourceAttr(datasourceName, "compartment_id", compartmentId),
				resource.TestCheckResourceAttr(datasourceName, "group_by.#", "1"),
				resource.TestCheckResourceAttr(datasourceName, "metric_name.#", "1"),
				resource.TestCheckResourceAttr(datasourceName, "should_include_deleted", "false"),

				resource.TestCheckResourceAttr(datasourceName, "protected_database_analytics_collection.#", "1"),
				// The existing compartment may have zero or multiple health groups.
				resource.TestCheckResourceAttrSet(datasourceName, "protected_database_analytics_collection.0.items.#"),
			),
		},
	})
}
