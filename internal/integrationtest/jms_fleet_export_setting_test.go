// Copyright (c) 2017, 2024, Oracle and/or its affiliates. All rights reserved.
// Licensed under the Mozilla Public License v2.0

package integrationtest

import (
	"context"
	"testing"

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

var (
	JmsFleetExportSettingSingularDataSourceRepresentation = map[string]interface{}{
		"fleet_id": acctest.Representation{RepType: acctest.Required, Create: JmsFleetId},
	}
)

// issue-routing-tag: jms/default
func TestJmsFleetExportSettingResource_basic(t *testing.T) {
	httpreplay.SetScenario("TestJmsFleetExportSettingResource_basic")
	defer httpreplay.SaveScenario()

	config := acctest.ProviderTestConfig()

	singularDatasourceName := "data.oci_jms_fleet_export_setting.test_fleet_export_setting"

	acctest.ResourceTest(t, nil, []resource.TestStep{
		// verify singular datasource
		{
			Config: config +
				acctest.GenerateDataSourceFromRepresentationMap(
					"oci_jms_fleet_export_setting",
					"test_fleet_export_setting",
					acctest.Required,
					acctest.Create,
					JmsFleetExportSettingSingularDataSourceRepresentation,
				),
			Check: acctest.ComposeAggregateTestCheckFuncWrapper(
				resource.TestCheckResourceAttrSet(singularDatasourceName, "fleet_id"),

				resource.TestCheckResourceAttr(singularDatasourceName, "is_enabled", "false"),
			),
		},
	})
}

// issue-routing-tag: jms/default
func TestJmsFleetExportSettingResource_newFilters(t *testing.T) {
	httpreplay.SetScenario("TestJmsFleetExportSettingResource_newFilters")
	defer httpreplay.SaveScenario()

	datasourceName := "data.oci_jms_fleet_export_setting.test_fleet_export_setting"
	config := acctest.ProviderTestConfig() +
		acctest.GenerateResourceFromRepresentationMap("oci_jms_fleet", "test_fleet", acctest.Required, acctest.Create, JmsFleetRepresentation) +
		acctest.GenerateDataSourceFromRepresentationMap("oci_jms_fleet_export_setting", "test_fleet_export_setting", acctest.Required, acctest.Create, map[string]interface{}{
			"fleet_id": acctest.Representation{RepType: acctest.Required, Create: `${oci_jms_fleet.test_fleet.id}`},
		})
	var fleetID string
	exportsEnabled := false
	disableExports := func() error {
		client := acctest.TestAccProvider.Meta().(*tf_client.OracleClients).JavaManagementServiceClient()
		_, err := client.UpdateExportSetting(context.Background(), oci_jms.UpdateExportSettingRequest{
			FleetId:                    &fleetID,
			UpdateExportSettingDetails: oci_jms.UpdateExportSettingDetails{IsEnabled: common.Bool(false)},
			RequestMetadata:            common.RequestMetadata{RetryPolicy: tfresource.GetRetryPolicy(true, "jms")},
		})
		return err
	}
	t.Cleanup(func() {
		if exportsEnabled {
			if err := disableExports(); err != nil {
				if failure, ok := common.IsServiceError(err); !ok || failure.GetHTTPStatusCode() != 404 {
					t.Errorf("disabling test fleet exports during cleanup: %v", err)
				}
			}
		}
	})
	acctest.ResourceTest(t, testAccCheckJmsFleetDestroy, []resource.TestStep{
		{
			Config: config,
			Check: acctest.ComposeAggregateTestCheckFuncWrapper(
				resource.TestCheckResourceAttrPair(datasourceName, "fleet_id", "oci_jms_fleet.test_fleet", "id"),
				resource.TestCheckResourceAttr(datasourceName, "is_enabled", "false"),
				func(s *terraform.State) error {
					fleetID = s.RootModule().Resources["oci_jms_fleet.test_fleet"].Primary.ID
					return nil
				},
			),
		},
		{
			// The service stores filter settings when enabled. Seed a monthly
			// configuration on this test's fleet, then disable it in the next step.
			PreConfig: func() {
				client := acctest.TestAccProvider.Meta().(*tf_client.OracleClients).JavaManagementServiceClient()
				exportsEnabled = true
				response, err := client.UpdateExportSetting(context.Background(), oci_jms.UpdateExportSettingRequest{
					FleetId: &fleetID,
					UpdateExportSettingDetails: oci_jms.UpdateExportSettingDetails{
						IsEnabled:                 common.Bool(true),
						ExportDuration:            oci_jms.ExportDurationLast30Days,
						ExportResources:           oci_jms.ExportResourcesManagedInstanceJavaRuntimeApplicationLibrary,
						ExportFrequency:           oci_jms.ExportFrequencyMonthly,
						IsCrossRegionAcknowledged: common.Bool(false),
						TargetBucketName:          &JmsAnalyticBucketName,
						TargetBucketNamespace:     &JmsAnalyticBucketNamespace,
						TargetBucketRegion:        common.String(utils.GetEnvSettingWithBlankDefault("region")),
						ExportDataFilters: &oci_jms.ExportDataFilters{
							ApplicationLabels:        []string{"production", "development"},
							CvssScoreGreaterThan:     common.Float32(7.5),
							CvssScoreLessThan:        common.Float32(9.5),
							LibraryNameContains:      []string{"logging"},
							LibraryNameEqualTo:       []string{"log4j"},
							SecurityStatuses:         []oci_jms.JreSecurityStatusEnum{oci_jms.JreSecurityStatusUpToDate},
							VulnerabilityKeyContains: []string{"CVE-2026"},
							VulnerabilityKeyEqualTo:  []string{"CVE-2026-1234"},
						},
					},
					RequestMetadata: common.RequestMetadata{RetryPolicy: tfresource.GetRetryPolicy(false, "jms")},
				})
				if err != nil {
					t.Fatalf("setting up fleet export filters: %v", err)
				}
				if response.ExportDataFilters == nil {
					t.Fatal("UpdateExportSetting did not return the populated filter fixture")
				}
			},
			Config: config,
			Check: acctest.ComposeAggregateTestCheckFuncWrapper(
				resource.TestCheckResourceAttr(datasourceName, "is_enabled", "true"),
				resource.TestCheckResourceAttr(datasourceName, "export_frequency", "MONTHLY"),
				resource.TestCheckResourceAttr(datasourceName, "export_data_filters.#", "1"),
				resource.TestCheckResourceAttr(datasourceName, "export_data_filters.0.application_labels.#", "2"),
				resource.TestCheckResourceAttr(datasourceName, "export_data_filters.0.application_labels.0", "production"),
				resource.TestCheckResourceAttr(datasourceName, "export_data_filters.0.application_labels.1", "development"),
				resource.TestCheckResourceAttr(datasourceName, "export_data_filters.0.cvss_score_greater_than", "7.5"),
				resource.TestCheckResourceAttr(datasourceName, "export_data_filters.0.cvss_score_less_than", "9.5"),
				resource.TestCheckResourceAttr(datasourceName, "export_data_filters.0.library_name_contains.#", "1"),
				resource.TestCheckResourceAttr(datasourceName, "export_data_filters.0.library_name_contains.0", "logging"),
				resource.TestCheckResourceAttr(datasourceName, "export_data_filters.0.library_name_equal_to.#", "1"),
				resource.TestCheckResourceAttr(datasourceName, "export_data_filters.0.library_name_equal_to.0", "log4j"),
				resource.TestCheckResourceAttr(datasourceName, "export_data_filters.0.security_statuses.0", "UP_TO_DATE"),
				resource.TestCheckResourceAttr(datasourceName, "export_data_filters.0.vulnerability_key_contains.#", "1"),
				resource.TestCheckResourceAttr(datasourceName, "export_data_filters.0.vulnerability_key_contains.0", "CVE-2026"),
				resource.TestCheckResourceAttr(datasourceName, "export_data_filters.0.vulnerability_key_equal_to.#", "1"),
				resource.TestCheckResourceAttr(datasourceName, "export_data_filters.0.vulnerability_key_equal_to.0", "CVE-2026-1234"),
			),
		},
		{
			PreConfig: func() {
				if err := disableExports(); err != nil {
					t.Fatalf("disabling test fleet exports: %v", err)
				}
				exportsEnabled = false
			},
			Config: config,
			Check:  resource.TestCheckResourceAttr(datasourceName, "is_enabled", "false"),
		},
	})
}
