// Copyright (c) 2026, Oracle and/or its affiliates. All rights reserved.
// Licensed under the Mozilla Public License v2.0

package integrationtest

import (
	"fmt"
	"testing"

	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/plancheck"
	"github.com/hashicorp/terraform-plugin-testing/terraform"

	"github.com/oracle/terraform-provider-oci/httpreplay"
	"github.com/oracle/terraform-provider-oci/internal/acctest"
	"github.com/oracle/terraform-provider-oci/internal/utils"
)

// issue-routing-tag: queue/default
func TestQueueQueueResource_fifoDefaults(t *testing.T) {
	httpreplay.SetScenario("TestQueueQueueResource_fifoDefaults")
	defer httpreplay.SaveScenario()

	compartmentID := utils.GetEnvSettingWithBlankDefault("compartment_ocid")
	resourceName := "oci_queue_queue.test_fifo"
	config := queueQueueFifoTestConfig(compartmentID, "tf-queue-fifo-defaults", 30, "FIFO", "")
	var queueID string

	acctest.ResourceTest(t, testAccCheckQueueQueueDestroy, []resource.TestStep{
		{
			Config: config,
			Check: acctest.ComposeAggregateTestCheckFuncWrapper(
				resource.TestCheckResourceAttr(resourceName, "queue_type", "FIFO"),
				queueQueueFifoCheckPolicy(resourceName, "300", "FALSE"),
				queueQueueFifoCheckID(resourceName, &queueID),
			),
		},
		{
			ResourceName:      resourceName,
			ImportState:       true,
			ImportStateVerify: true,
		},
		// Inspect replacement only: changing the immutable type must never be applied.
		queueQueueFifoReplacementStep(queueQueueFifoTestConfig(compartmentID, "tf-queue-fifo-defaults", 30, "STANDARD", ""), resourceName),
		{
			Config:   config,
			PlanOnly: true,
			ConfigPlanChecks: resource.ConfigPlanChecks{
				PostApplyPreRefresh:  []plancheck.PlanCheck{plancheck.ExpectEmptyPlan()},
				PostApplyPostRefresh: []plancheck.PlanCheck{plancheck.ExpectEmptyPlan()},
			},
		},
	})
}

// issue-routing-tag: queue/default
func TestQueueQueueResource_fifoConfig(t *testing.T) {
	httpreplay.SetScenario("TestQueueQueueResource_fifoConfig")
	defer httpreplay.SaveScenario()

	compartmentID := utils.GetEnvSettingWithBlankDefault("compartment_ocid")
	resourceName := "oci_queue_queue.test_fifo"
	singularDataSourceName := "data.oci_queue_queue.test_fifo"
	listDataSourceName := "data.oci_queue_queues.test_fifo"
	fifoConfig := `
  fifo_config {
    deduplication_window_seconds   = 600
    is_content_based_dedup_enabled = "TRUE"
    max_inflight_per_channel      = 1
  }
`
	createConfig := queueQueueFifoTestConfig(compartmentID, "tf-queue-fifo-explicit", 30, "FIFO", fifoConfig)
	updatedConfig := queueQueueFifoTestConfig(compartmentID, "tf-queue-fifo-updated", 45, "FIFO", fifoConfig)
	var queueID string

	acctest.ResourceTest(t, testAccCheckQueueQueueDestroy, []resource.TestStep{
		{
			Config: createConfig,
			Check: acctest.ComposeAggregateTestCheckFuncWrapper(
				resource.TestCheckResourceAttr(resourceName, "queue_type", "FIFO"),
				resource.TestCheckResourceAttr(resourceName, "display_name", "tf-queue-fifo-explicit"),
				resource.TestCheckResourceAttr(resourceName, "visibility_in_seconds", "30"),
				queueQueueFifoCheckPolicy(resourceName, "600", "TRUE"),
				queueQueueFifoCheckID(resourceName, &queueID),
			),
		},
		{
			Config: updatedConfig,
			ConfigPlanChecks: resource.ConfigPlanChecks{
				PreApply: []plancheck.PlanCheck{
					plancheck.ExpectResourceAction(resourceName, plancheck.ResourceActionUpdate),
				},
			},
			Check: acctest.ComposeAggregateTestCheckFuncWrapper(
				resource.TestCheckResourceAttr(resourceName, "display_name", "tf-queue-fifo-updated"),
				resource.TestCheckResourceAttr(resourceName, "visibility_in_seconds", "45"),
				queueQueueFifoCheckPolicy(resourceName, "600", "TRUE"),
				queueQueueFifoCheckID(resourceName, &queueID),
			),
		},
		{
			ResourceName:      resourceName,
			ImportState:       true,
			ImportStateVerify: true,
		},

		// Each plan starts from the unchanged policy. Neither replacement is applied.
		queueQueueFifoReplacementStep(queueQueueFifoTestConfig(compartmentID, "tf-queue-fifo-updated", 45, "FIFO", `
  fifo_config {
    deduplication_window_seconds   = 900
    is_content_based_dedup_enabled = "TRUE"
    max_inflight_per_channel      = 1
  }
`), resourceName),
		queueQueueFifoReplacementStep(queueQueueFifoTestConfig(compartmentID, "tf-queue-fifo-updated", 45, "FIFO", `
  fifo_config {
    deduplication_window_seconds   = 600
    is_content_based_dedup_enabled = "FALSE"
    max_inflight_per_channel      = 1
  }
`), resourceName),
		{
			Config:   updatedConfig,
			PlanOnly: true,
			ConfigPlanChecks: resource.ConfigPlanChecks{
				PostApplyPreRefresh:  []plancheck.PlanCheck{plancheck.ExpectEmptyPlan()},
				PostApplyPostRefresh: []plancheck.PlanCheck{plancheck.ExpectEmptyPlan()},
			},
		},
		{
			Config: updatedConfig + `
data "oci_queue_queue" "test_fifo" {
  queue_id = oci_queue_queue.test_fifo.id
}

data "oci_queue_queues" "test_fifo" {
  compartment_id = oci_queue_queue.test_fifo.compartment_id
  id             = oci_queue_queue.test_fifo.id
}
`,
			Check: acctest.ComposeAggregateTestCheckFuncWrapper(
				resource.TestCheckResourceAttrPair(singularDataSourceName, "queue_id", resourceName, "id"),
				resource.TestCheckResourceAttr(singularDataSourceName, "queue_type", "FIFO"),
				resource.TestCheckResourceAttr(singularDataSourceName, "display_name", "tf-queue-fifo-updated"),
				resource.TestCheckResourceAttr(singularDataSourceName, "visibility_in_seconds", "45"),
				queueQueueFifoCheckPolicy(singularDataSourceName, "600", "TRUE"),
				resource.TestCheckResourceAttr(listDataSourceName, "queue_collection.#", "1"),
				resource.TestCheckResourceAttr(listDataSourceName, "queue_collection.0.items.#", "1"),
				resource.TestCheckResourceAttrPair(listDataSourceName, "queue_collection.0.items.0.id", resourceName, "id"),
				resource.TestCheckResourceAttr(listDataSourceName, "queue_collection.0.items.0.queue_type", "FIFO"),
				queueQueueFifoCheckPolicy(listDataSourceName, "600", "TRUE", "queue_collection.0.items.0."),
				queueQueueFifoCheckID(resourceName, &queueID),
			),
		},
	})
}

// This fixture deliberately has no tags, customer-managed key, or capabilities.
func queueQueueFifoTestConfig(compartmentID, displayName string, visibility int, queueType, fifoConfig string) string {
	return acctest.ProviderTestConfig() + fmt.Sprintf(`
resource "oci_queue_queue" "test_fifo" {
  compartment_id        = %q
  display_name          = %q
  queue_type            = %q
  visibility_in_seconds = %d
%s
}
`, compartmentID, displayName, queueType, visibility, fifoConfig)
}

func queueQueueFifoCheckPolicy(resourceName, window, contentDedup string, prefixes ...string) resource.TestCheckFunc {
	prefix := ""
	if len(prefixes) > 0 {
		prefix = prefixes[0]
	}
	return acctest.ComposeAggregateTestCheckFuncWrapper(
		resource.TestCheckResourceAttr(resourceName, prefix+"fifo_config.#", "1"),
		resource.TestCheckResourceAttr(resourceName, prefix+"fifo_config.0.deduplication_window_seconds", window),
		resource.TestCheckResourceAttr(resourceName, prefix+"fifo_config.0.is_content_based_dedup_enabled", contentDedup),
		resource.TestCheckResourceAttr(resourceName, prefix+"fifo_config.0.max_inflight_per_channel", "1"),
	)
}

func queueQueueFifoCheckID(resourceName string, queueID *string) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		id, err := acctest.FromInstanceState(s, resourceName, "id")
		if err != nil {
			return err
		}
		if id == "" {
			return fmt.Errorf("%s has an empty queue ID", resourceName)
		}
		if *queueID == "" {
			*queueID = id
		} else if id != *queueID {
			return fmt.Errorf("queue recreated during mutable update: got %s, want %s", id, *queueID)
		}
		return nil
	}
}

func queueQueueFifoReplacementStep(config, resourceName string) resource.TestStep {
	return resource.TestStep{
		Config:             config,
		PlanOnly:           true,
		ExpectNonEmptyPlan: true,
		// PlanOnly skips PreApply checks in terraform-plugin-testing.
		ConfigPlanChecks: resource.ConfigPlanChecks{
			PostApplyPreRefresh: []plancheck.PlanCheck{
				plancheck.ExpectResourceAction(resourceName, plancheck.ResourceActionDestroyBeforeCreate),
			},
			PostApplyPostRefresh: []plancheck.PlanCheck{
				plancheck.ExpectResourceAction(resourceName, plancheck.ResourceActionDestroyBeforeCreate),
			},
		},
	}
}
