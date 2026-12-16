// Copyright (c) 2017, 2026, Oracle and/or its affiliates. All rights reserved.
// Licensed under the Mozilla Public License v2.0

package integrationtest

import (
	"context"
	"fmt"
	"testing"
	"time"

	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/terraform"
	"github.com/oracle/oci-go-sdk/v65/common"
	oci_jms "github.com/oracle/oci-go-sdk/v65/jms"

	"github.com/oracle/terraform-provider-oci/httpreplay"
	"github.com/oracle/terraform-provider-oci/internal/acctest"
	tf_client "github.com/oracle/terraform-provider-oci/internal/client"
	"github.com/oracle/terraform-provider-oci/internal/tfresource"
	"github.com/oracle/terraform-provider-oci/internal/utils"
)

// issue-routing-tag: jms/default
func TestJmsTaskScheduleResource_exportData(t *testing.T) {
	httpreplay.SetScenario("TestJmsTaskScheduleResource_exportData")
	defer httpreplay.SaveScenario()

	// Keep execution outside the test window: this verifies schedule management,
	// without writing objects to the configured JMS analytic bucket.
	start := time.Now().AddDate(0, 0, 2).UTC().Format("20060102T150405Z")
	recurrence := "DTSTART=" + start + ";RRULE:FREQ=DAILY;COUNT=2"
	updatedRecurrence := "DTSTART=" + start + ";RRULE:FREQ=DAILY;INTERVAL=2;COUNT=2"
	resourceName := "oci_jms_task_schedule.test_task_schedule"
	singularName := "data.oci_jms_task_schedule.test_task_schedule"
	pluralName := "data.oci_jms_task_schedules.test_task_schedules"

	filters := map[string]interface{}{
		"application_labels":         acctest.Representation{RepType: acctest.Optional, Create: []string{"production"}, Update: []string{"development", "test"}},
		"library_name_contains":      acctest.Representation{RepType: acctest.Optional, Create: []string{"logging"}, Update: []string{"log4j"}},
		"library_name_equal_to":      acctest.Representation{RepType: acctest.Optional, Create: []string{"log4j"}, Update: []string{"log4j-core"}},
		"cvss_score_greater_than":    acctest.Representation{RepType: acctest.Optional, Create: `7`, Update: `8`},
		"cvss_score_less_than":       acctest.Representation{RepType: acctest.Optional, Create: `10`, Update: `9`},
		"security_statuses":          acctest.Representation{RepType: acctest.Optional, Create: []string{"UP_TO_DATE"}, Update: []string{"UP_TO_DATE"}},
		"vulnerability_key_contains": acctest.Representation{RepType: acctest.Optional, Create: []string{"CVE-"}, Update: []string{"CVE-2026"}},
		"vulnerability_key_equal_to": acctest.Representation{RepType: acctest.Optional, Create: []string{"CVE-2026-1234"}, Update: []string{"CVE-2026-5678"}},
	}
	exportRequest := map[string]interface{}{
		"display_name":                 acctest.Representation{RepType: acctest.Required, Create: `Terraform scheduled export`, Update: `Terraform scheduled export updated`},
		"export_duration":              acctest.Representation{RepType: acctest.Required, Create: `LAST_30_DAYS`, Update: `LAST_60_DAYS`},
		"export_resources":             acctest.Representation{RepType: acctest.Required, Create: `MANAGED_INSTANCE_JAVA_RUNTIME_APPLICATION_LIBRARY`},
		"is_cross_region_acknowledged": acctest.Representation{RepType: acctest.Required, Create: `false`},
		"target_bucket_name":           acctest.Representation{RepType: acctest.Required, Create: JmsAnalyticBucketName},
		"target_bucket_namespace":      acctest.Representation{RepType: acctest.Required, Create: JmsAnalyticBucketNamespace},
		"target_bucket_region":         acctest.Representation{RepType: acctest.Required, Create: `${var.region}`},
		"export_data_filters":          acctest.RepresentationGroup{RepType: acctest.Optional, Group: filters},
	}
	representation := map[string]interface{}{
		"fleet_id":              acctest.Representation{RepType: acctest.Required, Create: `${oci_jms_fleet.test_fleet.id}`},
		"execution_recurrences": acctest.Representation{RepType: acctest.Required, Create: recurrence, Update: updatedRecurrence},
		"task_details": acctest.RepresentationGroup{RepType: acctest.Required, Group: map[string]interface{}{
			"task_type":                acctest.Representation{RepType: acctest.Required, Create: `EXPORT_DATA`},
			"export_data_task_request": acctest.RepresentationGroup{RepType: acctest.Required, Group: exportRequest},
		}},
	}
	// Use the existing JMS bucket fixture: the service validates destination access.
	dependencies := acctest.GenerateResourceFromRepresentationMap("oci_jms_fleet", "test_fleet", acctest.Required, acctest.Create, JmsFleetRepresentation)
	config := acctest.ProviderTestConfig() + dependencies
	createConfig := config + acctest.GenerateResourceFromRepresentationMap("oci_jms_task_schedule", "test_task_schedule", acctest.Optional, acctest.Create, representation)
	updateConfig := config + acctest.GenerateResourceFromRepresentationMap("oci_jms_task_schedule", "test_task_schedule", acctest.Optional, acctest.Update, representation)

	var scheduleID string
	acctest.ResourceTest(t, testAccCheckJmsTaskScheduleDestroy, []resource.TestStep{
		{
			Config: createConfig,
			Check: acctest.ComposeAggregateTestCheckFuncWrapper(
				resource.TestCheckResourceAttrSet(resourceName, "id"),
				resource.TestCheckResourceAttrPair(resourceName, "fleet_id", "oci_jms_fleet.test_fleet", "id"),
				resource.TestCheckResourceAttr(resourceName, "state", "ACTIVE"),
				resource.TestCheckResourceAttr(resourceName, "execution_recurrences", recurrence),
				resource.TestCheckResourceAttr(resourceName, "task_details.0.task_type", "EXPORT_DATA"),
				resource.TestCheckResourceAttr(resourceName, "task_details.0.export_data_task_request.0.display_name", "Terraform scheduled export"),
				resource.TestCheckResourceAttr(resourceName, "task_details.0.export_data_task_request.0.export_duration", "LAST_30_DAYS"),
				resource.TestCheckResourceAttr(resourceName, "task_details.0.export_data_task_request.0.export_resources", "MANAGED_INSTANCE_JAVA_RUNTIME_APPLICATION_LIBRARY"),
				resource.TestCheckResourceAttr(resourceName, "task_details.0.export_data_task_request.0.is_cross_region_acknowledged", "false"),
				resource.TestCheckResourceAttr(resourceName, "task_details.0.export_data_task_request.0.target_bucket_name", JmsAnalyticBucketName),
				resource.TestCheckResourceAttr(resourceName, "task_details.0.export_data_task_request.0.target_bucket_namespace", JmsAnalyticBucketNamespace),
				resource.TestCheckResourceAttr(resourceName, "task_details.0.export_data_task_request.0.target_bucket_region", utils.GetEnvSettingWithBlankDefault("region")),
				resource.TestCheckResourceAttr(resourceName, "task_details.0.export_data_task_request.0.export_data_filters.0.application_labels.#", "1"),
				resource.TestCheckResourceAttr(resourceName, "task_details.0.export_data_task_request.0.export_data_filters.0.application_labels.0", "production"),
				func(s *terraform.State) error {
					scheduleID = s.RootModule().Resources[resourceName].Primary.ID
					return nil
				},
			),
		},
		{
			Config: updateConfig,
			Check: acctest.ComposeAggregateTestCheckFuncWrapper(
				func(s *terraform.State) error {
					if id := s.RootModule().Resources[resourceName].Primary.ID; id != scheduleID {
						return fmt.Errorf("task schedule was recreated: %s -> %s", scheduleID, id)
					}
					return nil
				},
				resource.TestCheckResourceAttr(resourceName, "execution_recurrences", updatedRecurrence),
				testAccCheckJmsExportTaskDetails(resourceName, "task_details.0."),
			),
		},
		{
			Config: updateConfig +
				acctest.GenerateDataSourceFromRepresentationMap("oci_jms_task_schedule", "test_task_schedule", acctest.Required, acctest.Create, map[string]interface{}{
					"fleet_id":         acctest.Representation{RepType: acctest.Required, Create: `${oci_jms_fleet.test_fleet.id}`},
					"task_schedule_id": acctest.Representation{RepType: acctest.Required, Create: `${oci_jms_task_schedule.test_task_schedule.id}`},
				}) +
				acctest.GenerateDataSourceFromRepresentationMap("oci_jms_task_schedules", "test_task_schedules", acctest.Required, acctest.Create, map[string]interface{}{
					"fleet_id": acctest.Representation{RepType: acctest.Required, Create: `${oci_jms_fleet.test_fleet.id}`},
					"id":       acctest.Representation{RepType: acctest.Required, Create: `${oci_jms_task_schedule.test_task_schedule.id}`},
				}),
			Check: acctest.ComposeAggregateTestCheckFuncWrapper(
				resource.TestCheckResourceAttrPair(singularName, "id", resourceName, "id"),
				resource.TestCheckResourceAttr(singularName, "execution_recurrences", updatedRecurrence),
				testAccCheckJmsExportTaskDetails(singularName, "task_details.0."),
				resource.TestCheckResourceAttr(pluralName, "task_schedule_collection.#", "1"),
				resource.TestCheckResourceAttr(pluralName, "task_schedule_collection.0.items.#", "1"),
				resource.TestCheckResourceAttrPair(pluralName, "task_schedule_collection.0.items.0.id", resourceName, "id"),
				testAccCheckJmsExportTaskDetails(pluralName, "task_schedule_collection.0.items.0.task_details.0."),
			),
		},
		{
			Config:            updateConfig,
			ResourceName:      resourceName,
			ImportState:       true,
			ImportStateVerify: true,
			ImportStateIdFunc: func(s *terraform.State) (string, error) {
				rs := s.RootModule().Resources[resourceName]
				return fmt.Sprintf("fleets/%s/taskSchedules/%s", rs.Primary.Attributes["fleet_id"], rs.Primary.ID), nil
			},
		},
	})
}

func testAccCheckJmsExportTaskDetails(resourceName, prefix string) resource.TestCheckFunc {
	exportPrefix := prefix + "export_data_task_request.0."
	filterPrefix := exportPrefix + "export_data_filters.0."
	return acctest.ComposeAggregateTestCheckFuncWrapper(
		resource.TestCheckResourceAttr(resourceName, prefix+"task_type", "EXPORT_DATA"),
		resource.TestCheckResourceAttr(resourceName, exportPrefix+"display_name", "Terraform scheduled export updated"),
		resource.TestCheckResourceAttr(resourceName, exportPrefix+"export_duration", "LAST_60_DAYS"),
		resource.TestCheckResourceAttr(resourceName, exportPrefix+"export_resources", "MANAGED_INSTANCE_JAVA_RUNTIME_APPLICATION_LIBRARY"),
		resource.TestCheckResourceAttr(resourceName, exportPrefix+"is_cross_region_acknowledged", "false"),
		resource.TestCheckResourceAttr(resourceName, exportPrefix+"target_bucket_name", JmsAnalyticBucketName),
		resource.TestCheckResourceAttr(resourceName, exportPrefix+"target_bucket_namespace", JmsAnalyticBucketNamespace),
		resource.TestCheckResourceAttr(resourceName, exportPrefix+"target_bucket_region", utils.GetEnvSettingWithBlankDefault("region")),
		resource.TestCheckResourceAttr(resourceName, filterPrefix+"application_labels.#", "2"),
		resource.TestCheckResourceAttr(resourceName, filterPrefix+"application_labels.0", "development"),
		resource.TestCheckResourceAttr(resourceName, filterPrefix+"application_labels.1", "test"),
		resource.TestCheckResourceAttr(resourceName, filterPrefix+"library_name_contains.0", "log4j"),
		resource.TestCheckResourceAttr(resourceName, filterPrefix+"library_name_equal_to.0", "log4j-core"),
		resource.TestCheckResourceAttr(resourceName, filterPrefix+"cvss_score_greater_than", "8"),
		resource.TestCheckResourceAttr(resourceName, filterPrefix+"cvss_score_less_than", "9"),
		resource.TestCheckResourceAttr(resourceName, filterPrefix+"security_statuses.0", "UP_TO_DATE"),
		resource.TestCheckResourceAttr(resourceName, filterPrefix+"vulnerability_key_contains.0", "CVE-2026"),
		resource.TestCheckResourceAttr(resourceName, filterPrefix+"vulnerability_key_equal_to.0", "CVE-2026-5678"),
	)
}

func testAccCheckJmsTaskScheduleDestroy(s *terraform.State) error {
	client := acctest.TestAccProvider.Meta().(*tf_client.OracleClients).JavaManagementServiceClient()
	for _, rs := range s.RootModule().Resources {
		if rs.Type != "oci_jms_task_schedule" {
			continue
		}
		fleetID := rs.Primary.Attributes["fleet_id"]
		request := oci_jms.GetTaskScheduleRequest{
			FleetId: &fleetID, TaskScheduleId: &rs.Primary.ID,
			RequestMetadata: common.RequestMetadata{RetryPolicy: tfresource.GetRetryPolicy(true, "jms")},
		}
		if _, err := client.GetTaskSchedule(context.Background(), request); err == nil {
			return fmt.Errorf("task schedule %s still exists", rs.Primary.ID)
		} else if failure, ok := common.IsServiceError(err); !ok || failure.GetHTTPStatusCode() != 404 {
			return err
		}
	}
	return nil
}
