// Copyright (c) 2017, 2026, Oracle and/or its affiliates. All rights reserved.
// Licensed under the Mozilla Public License v2.0

package integrationtest

import (
	"context"
	"fmt"
	"os"
	"strconv"
	"testing"
	"time"

	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/terraform"
	oci "github.com/oracle/oci-go-sdk/v65/capacitymanagement"
	"github.com/oracle/oci-go-sdk/v65/common"
	"github.com/oracle/terraform-provider-oci/httpreplay"
	"github.com/oracle/terraform-provider-oci/internal/acctest"
	"github.com/oracle/terraform-provider-oci/internal/client"
	"github.com/oracle/terraform-provider-oci/internal/resourcediscovery"
	"github.com/oracle/terraform-provider-oci/internal/utils"
)

// issue-routing-tag: capacity_management/default
func TestCapacityManagementOccmDemandSignalNotificationConfResource_basic(t *testing.T) {
	if os.Getenv("TF_ACC") == "" {
		t.Skip("acceptance test requires TF_ACC")
	}
	compartment := utils.GetEnvSettingWithBlankDefault("compartment_ocid")
	if compartment == "" {
		t.Fatal("set compartment_ocid to the non-production test compartment")
	}
	httpreplay.SetScenario("TestCapacityManagementOccmDemandSignalNotificationConfResource_basic")
	defer httpreplay.SaveScenario()
	// Create our own topic and configuration. No subscription or notification-send action is used.
	base := acctest.ProviderTestConfig() + fmt.Sprintf(`
resource "oci_ons_notification_topic" "test_topic" {
 compartment_id = %q
 name = "tersi-5632-initial-%d"
}
resource "oci_ons_notification_topic" "updated_topic" {
 compartment_id = %q
 name = "tersi-5632-updated-%d"
}
`, compartment, time.Now().UnixNano(), compartment, time.Now().UnixNano())
	config := func(kind, topic string) string {
		return base + fmt.Sprintf(`
resource "oci_capacity_management_occm_demand_signal_notification_conf" "test_conf" {
 compartment_id = %q
 notification_type = %q
 region = "us-ashburn-1"
 topic_compartment_id = %q
 topic_id = oci_ons_notification_topic.%s.id
 freeform_tags = { tersi_test = "TERSI-5632" }
}
`, compartment, kind, compartment, topic)
	}
	initial := config("DEMAND_SIGNAL_UPDATES", "test_topic")
	// Keep the notification type unchanged: the shared dev tenancy permits one
	// configuration per type and already has a delivery-schedule configuration.
	// Switch between owned topics to exercise PUT without colliding with another fixture.
	updated := config("DEMAND_SIGNAL_UPDATES", "updated_topic")
	const name = "oci_capacity_management_occm_demand_signal_notification_conf.test_conf"
	const single = "data.oci_capacity_management_occm_demand_signal_notification_conf.test_conf"
	const list = "data.oci_capacity_management_occm_demand_signal_notification_confs.test_confs"
	reads := `
data "oci_capacity_management_occm_demand_signal_notification_conf" "test_conf" {
 occm_demand_signal_notification_conf_id = oci_capacity_management_occm_demand_signal_notification_conf.test_conf.id
}
data "oci_capacity_management_occm_demand_signal_notification_confs" "test_confs" {
 compartment_id = oci_capacity_management_occm_demand_signal_notification_conf.test_conf.compartment_id
 topic_id = oci_capacity_management_occm_demand_signal_notification_conf.test_conf.topic_id
 notification_type = oci_capacity_management_occm_demand_signal_notification_conf.test_conf.notification_type
 state = "ACTIVE"
 filter {
  name = "id"
  values = [oci_capacity_management_occm_demand_signal_notification_conf.test_conf.id]
 }
}
`
	acctest.SaveConfigContent(initial, "capacitymanagement", "occm_demand_signal_notification_conf", t)
	var id string
	acctest.ResourceTest(t, testAccCheckCapacityManagementOccmDemandSignalNotificationConfDestroy, []resource.TestStep{
		{Config: initial, Check: resource.ComposeTestCheckFunc(
			resource.TestCheckResourceAttrSet(name, "id"), resource.TestCheckResourceAttr(name, "state", "ACTIVE"),
			resource.TestCheckResourceAttr(name, "compartment_id", compartment), resource.TestCheckResourceAttr(name, "notification_type", "DEMAND_SIGNAL_UPDATES"),
			func(s *terraform.State) error {
				var err error
				id, err = acctest.FromInstanceState(s, name, "id")
				if err != nil {
					return err
				}
				if enabled, _ := strconv.ParseBool(utils.GetEnvSettingWithDefault("enable_export_compartment", "true")); enabled {
					// Use the supported type:OCID selector to isolate discovery from unrelated service resources.
					discoveryID := "oci_capacity_management_occm_demand_signal_notification_conf:" + id
					return resourcediscovery.TestExportCompartmentWithResourceName(&discoveryID, &compartment, name)
				}
				return nil
			},
		)},
		{Config: initial + reads, Check: resource.ComposeTestCheckFunc(
			resource.TestCheckResourceAttrPair(single, "id", name, "id"),
			resource.TestCheckResourceAttr(list, "occm_demand_signal_notification_conf_collection.0.items.#", "1"),
			resource.TestCheckResourceAttrPair(list, "occm_demand_signal_notification_conf_collection.0.items.0.id", name, "id"),
		)},
		// Get does not return this input-only field. Supply it in configuration after import.
		{Config: initial, ResourceName: name, ImportState: true, ImportStateVerify: true, ImportStateVerifyIgnore: []string{"topic_compartment_id"}},
		{Config: updated + reads, Check: resource.ComposeTestCheckFunc(
			resource.TestCheckResourceAttr(name, "notification_type", "DEMAND_SIGNAL_UPDATES"),
			resource.TestCheckResourceAttrPair(name, "topic_id", "oci_ons_notification_topic.updated_topic", "id"),
			resource.TestCheckResourceAttrPair(single, "notification_type", name, "notification_type"),
			resource.TestCheckResourceAttrPair(list, "occm_demand_signal_notification_conf_collection.0.items.0.id", name, "id"),
			func(s *terraform.State) error {
				got, err := acctest.FromInstanceState(s, name, "id")
				if err != nil {
					return err
				}
				if got != id {
					return fmt.Errorf("update replaced notification configuration: %s -> %s", id, got)
				}
				return nil
			},
		)},
		{Config: updated + reads, PlanOnly: true, ExpectNonEmptyPlan: false},
	})
}

func testAccCheckCapacityManagementOccmDemandSignalNotificationConfDestroy(s *terraform.State) error {
	c := acctest.TestAccProvider.Meta().(*client.OracleClients).DemandSignalClient()
	for _, rs := range s.RootModule().Resources {
		if rs.Type != "oci_capacity_management_occm_demand_signal_notification_conf" {
			continue
		}
		request := oci.ListOccmDemandSignalNotificationConfsRequest{CompartmentId: common.String(rs.Primary.Attributes["compartment_id"])}
		for {
			response, err := c.ListOccmDemandSignalNotificationConfs(context.Background(), request)
			if err != nil {
				return err
			}
			for _, item := range response.Items {
				if item.Id != nil && *item.Id == rs.Primary.ID && item.LifecycleState != oci.OccmDemandSignalNotificationConfLifecycleStateDeleted {
					return fmt.Errorf("notification configuration %s still exists", rs.Primary.ID)
				}
			}
			if response.OpcNextPage == nil || *response.OpcNextPage == "" {
				break
			}
			request.Page = response.OpcNextPage
		}
	}
	return nil
}
