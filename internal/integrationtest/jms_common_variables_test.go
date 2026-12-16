// Copyright (c) 2017, 2025 Oracle and/or its affiliates. All rights reserved.
// Licensed under the Mozilla Public License v2.0

package integrationtest

import (
	"os"
	"testing"

	"github.com/oracle/terraform-provider-oci/internal/acctest"
	"github.com/oracle/terraform-provider-oci/internal/utils"
)

// A validly formatted, nonexistent work request fixture supplied by the test environment.
var jmsMissingAnalysisWorkRequestID = utils.GetEnvSettingWithBlankDefault("jms_missing_analysis_work_request_ocid")

func requireJmsMissingAnalysisWorkRequestID(t *testing.T) {
	t.Helper()
	if os.Getenv("TF_ACC") != "" && jmsMissingAnalysisWorkRequestID == "" {
		t.Fatal("TF_VAR_jms_missing_analysis_work_request_ocid must identify a nonexistent work request for the empty-result filter tests")
	}
}

var (
	// these are GLOBAL variables used by JMS integration tests.
	// ensure that you have set up static resources in target JMS environment (e.g. DEV, DEV2, DEV3)
	// ensure that you also define environment variables for these static resources in your tfworkflow terminal
	JmsTenancyId = utils.GetEnvSettingWithBlankDefault("tenancy_ocid")
	JmsUserId    = utils.GetEnvSettingWithBlankDefault("user_ocid")

	JmsCreateCompartmentId = utils.GetEnvSettingWithBlankDefault("compartment_id_for_create")
	JmsUpdateCompartmentId = utils.GetEnvSettingWithBlankDefault("compartment_id_for_update")

	JmsCompartmentId                                   = utils.GetEnvSettingWithBlankDefault("compartment_id_for_static_resources")
	JmsFleetId                                         = utils.GetEnvSettingWithBlankDefault("fleet_ocid")
	JmsAnalysisWorkRequestOnlyDataSourceRepresentation = map[string]interface{}{
		"fleet_id":        acctest.Representation{RepType: acctest.Required, Create: JmsFleetId},
		"work_request_id": acctest.Representation{RepType: acctest.Required, Create: jmsMissingAnalysisWorkRequestID},
	}
	JmsManagedInstanceId = utils.GetEnvSettingWithBlankDefault("managed_instance_ocid")

	JmsLogGroupId       = utils.GetEnvSettingWithBlankDefault("fleet_log_group_ocid")
	JmsInventoryLogId   = utils.GetEnvSettingWithBlankDefault("fleet_inventory_log_ocid")
	JmsOperationLogId   = utils.GetEnvSettingWithBlankDefault("fleet_operation_log_ocid")
	JmsCryptoEventLogId = utils.GetEnvSettingWithBlankDefault("crypto_event_log_ocid")

	JmsAnalyticBucketId        = utils.GetEnvSettingWithBlankDefault("analytic_bucket_ocid")
	JmsAnalyticBucketNamespace = utils.GetEnvSettingWithBlankDefault("analytic_bucket_namespace")
	JmsAnalyticBucketName      = utils.GetEnvSettingWithBlankDefault("analytic_bucket_name")

	JmsUtilsBucketName      = utils.GetEnvSettingWithBlankDefault("jms_utils_bucket_name")
	JmsUtilsBucketNamespace = utils.GetEnvSettingWithBlankDefault("jms_utils_bucket_namespace")

	JmsUtilsJavaMigrationReportId     = utils.GetEnvSettingWithBlankDefault("jms_utils_java_migration_report_ocid")
	JmsUtilsPerformanceTuningReportId = utils.GetEnvSettingWithBlankDefault("jms_utils_performance_tuning_report_ocid")
)
