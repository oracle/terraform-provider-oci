// Copyright (c) 2017, 2026, Oracle and/or its affiliates. All rights reserved.
// Licensed under the Mozilla Public License v2.0

package integrationtest

import (
	"fmt"
	"os"
	"strconv"
	"testing"

	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/oracle/terraform-provider-oci/httpreplay"
	"github.com/oracle/terraform-provider-oci/internal/acctest"
	"github.com/oracle/terraform-provider-oci/internal/utils"
)

// issue-routing-tag: capacity_management/default
func TestCapacityManagementOccmDemandSignalDeliveryFulfillmentResource_basic(t *testing.T) {
	if os.Getenv("TF_ACC") == "" {
		t.Skip("acceptance test requires TF_ACC")
	}
	compartmentID := utils.GetEnvSettingWithBlankDefault("compartment_ocid")
	fixtureID := utils.GetEnvSettingWithBlankDefault("sds_demand_signal_delivery_id")
	if compartmentID == "" || fixtureID == "" {
		t.Fatal("set compartment_ocid and sds_demand_signal_delivery_id to an existing SDS/GMS fixture in the test environment")
	}
	// Fixtures are populated by the service harness. This test only reads them.
	httpreplay.SetScenario("TestCapacityManagementOccmDemandSignalDeliveryFulfillmentResource_basic")
	defer httpreplay.SaveScenario()
	config := acctest.ProviderTestConfig() + fmt.Sprintf(`variable "compartment_id" { default = %q }
variable "fixture_id" { default = %q }

data "oci_capacity_management_occm_demand_signal_delivery_fulfillments" "test_occm_demand_signal_delivery_fulfillments" {
  compartment_id = var.compartment_id
  occm_demand_signal_delivery_id = var.fixture_id
}
data "oci_capacity_management_occm_demand_signal_delivery_fulfillment" "test_occm_demand_signal_delivery_fulfillment" {
  occm_demand_signal_delivery_id = var.fixture_id
}
`, compartmentID, fixtureID)
	acctest.SaveConfigContent(config, "capacitymanagement", "occm_demand_signal_delivery_fulfillment", t)
	acctest.ResourceTest(t, nil, []resource.TestStep{{
		Config: config,
		Check: acctest.ComposeAggregateTestCheckFuncWrapper(
			resource.TestCheckResourceAttr("data.oci_capacity_management_occm_demand_signal_delivery_fulfillments.test_occm_demand_signal_delivery_fulfillments", "compartment_id", compartmentID),
			resource.TestCheckResourceAttr("data.oci_capacity_management_occm_demand_signal_delivery_fulfillments.test_occm_demand_signal_delivery_fulfillments", "occm_demand_signal_delivery_id", fixtureID),
			resource.TestCheckResourceAttrWith("data.oci_capacity_management_occm_demand_signal_delivery_fulfillments.test_occm_demand_signal_delivery_fulfillments", "occm_demand_signal_delivery_fulfillment_collection.0.items.#", func(value string) error {
				count, err := strconv.Atoi(value)
				if err != nil || count < 1 {
					return fmt.Errorf("expected seeded SDS/GMS records, got %q", value)
				}
				return nil
			}),
			resource.TestCheckResourceAttr("data.oci_capacity_management_occm_demand_signal_delivery_fulfillment.test_occm_demand_signal_delivery_fulfillment", "demand_signal_delivery_id", fixtureID),
			resource.TestCheckResourceAttr("data.oci_capacity_management_occm_demand_signal_delivery_fulfillment.test_occm_demand_signal_delivery_fulfillment", "compartment_id", compartmentID),
			resource.TestCheckResourceAttr("data.oci_capacity_management_occm_demand_signal_delivery_fulfillments.test_occm_demand_signal_delivery_fulfillments", "occm_demand_signal_delivery_fulfillment_collection.0.items.0.demand_signal_delivery_id", fixtureID),
		),
	}})
}
