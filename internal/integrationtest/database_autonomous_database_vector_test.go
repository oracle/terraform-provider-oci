// Copyright (c) 2017, 2024, Oracle and/or its affiliates. All rights reserved.
// Licensed under the Mozilla Public License v2.0

package integrationtest

import (
	"fmt"
	"os"
	"testing"

	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/terraform"

	"github.com/oracle/terraform-provider-oci/httpreplay"
	"github.com/oracle/terraform-provider-oci/internal/acctest"
	"github.com/oracle/terraform-provider-oci/internal/utils"
)

var (
	DatabaseAutonomousDatabaseVectorUserConfigRepresentation = map[string]interface{}{
		"password": acctest.Representation{RepType: acctest.Optional, Create: `BEstrO0ng_#11`},
		"username": acctest.Representation{RepType: acctest.Optional, Create: `username`},
	}
	DatabaseAutonomousDatabaseVectorUserConfigSecretRepresentation = map[string]interface{}{
		"secret_id": acctest.Representation{RepType: acctest.Optional, Create: `${var.okv_secret}`},
		"username":  acctest.Representation{RepType: acctest.Optional, Create: `username`},
	}
	DatabaseAutonomousDatabaseVectorUserConfigSecretVersionRepresentation = acctest.RepresentationCopyWithNewProperties(
		DatabaseAutonomousDatabaseVectorUserConfigSecretRepresentation,
		map[string]interface{}{
			"secret_version_number": acctest.Representation{RepType: acctest.Optional, Create: `1`},
		})
	autonomousDatabaseRepresentationVecDevTier = acctest.RepresentationCopyWithNewProperties(
		acctest.RepresentationCopyWithRemovedProperties(autonomousDatabaseRepresentationWithDefinedTagsIgnoreChanges, []string{
			// all the fields we are not testing here
			"is_mtls_connection_required",
			"customer_contacts",
			"display_name",
			"freeform_tags",
			"autonomous_maintenance_schedule_type",
			"operations_insights_status",
			"db_version",
			"data_storage_size_in_tbs",
			"character_set",
			"ncharacter_set",
			"cpu_core_count",
			"db_tools_details"}),
		map[string]interface{}{
			"admin_password":          acctest.Representation{RepType: acctest.Required, Create: `BEstrO0ng_#11`},
			"compartment_id":          acctest.Representation{RepType: acctest.Required, Create: `${var.compartment_id}`},
			"db_name":                 acctest.Representation{RepType: acctest.Required, Create: adbName},
			"db_version":              acctest.Representation{RepType: acctest.Optional, Create: `26ai`},
			"db_workload":             acctest.Representation{RepType: acctest.Optional, Create: `VEC`},
			"is_dev_tier":             acctest.Representation{RepType: acctest.Optional, Create: `true`},
			"compute_count":           acctest.Representation{RepType: acctest.Optional, Create: `4`},
			"compute_model":           acctest.Representation{RepType: acctest.Optional, Create: `ECPU`},
			"data_storage_size_in_gb": acctest.Representation{RepType: acctest.Optional, Create: `20`},
			"vector_user_config":      acctest.RepresentationGroup{RepType: acctest.Optional, Group: DatabaseAutonomousDatabaseVectorUserConfigRepresentation},
		})
	autonomousDatabaseRepresentationVecFreeTier = acctest.RepresentationCopyWithNewProperties(
		acctest.RepresentationCopyWithRemovedProperties(autonomousDatabaseRepresentationVecDevTier, []string{
			"compute_count",
			"compute_model",
			"data_storage_size_in_gb",
			"is_dev_tier",
			"license_model",
		}),
		map[string]interface{}{
			"is_free_tier": acctest.Representation{RepType: acctest.Optional, Create: `true`},
		})
	autonomousDatabaseRepresentationVecLicenseIncluded = acctest.GetMultipleUpdatedRepresenationCopy(
		[]string{"is_dev_tier", "license_model"},
		[]interface{}{
			acctest.Representation{RepType: acctest.Optional, Create: `false`},
			acctest.Representation{RepType: acctest.Optional, Create: `LICENSE_INCLUDED`},
		},
		autonomousDatabaseRepresentationVecDevTier)
	autonomousDatabaseRepresentationPaidOltp = acctest.RepresentationCopyWithRemovedProperties(
		acctest.GetMultipleUpdatedRepresenationCopy(
			[]string{"db_workload", "is_dev_tier"},
			[]interface{}{
				acctest.Representation{RepType: acctest.Optional, Create: `OLTP`},
				acctest.Representation{RepType: acctest.Optional, Create: `false`},
			},
			autonomousDatabaseRepresentationVecDevTier),
		[]string{"vector_user_config"})
	autonomousDatabaseRepresentationNonVectorFreeTierOltp = acctest.RepresentationCopyWithNewProperties(
		acctest.RepresentationCopyWithRemovedProperties(autonomousDatabaseRepresentationVecFreeTier, []string{"vector_user_config"}),
		map[string]interface{}{
			"db_version":  acctest.Representation{RepType: acctest.Optional, Create: `19c`},
			"db_workload": acctest.Representation{RepType: acctest.Optional, Create: `OLTP`},
		})
	autonomousDatabaseRepresentationNonVectorPaidOltp = acctest.RepresentationCopyWithNewProperties(
		autonomousDatabaseRepresentationNonVectorFreeTierOltp,
		map[string]interface{}{
			"is_free_tier": acctest.Representation{RepType: acctest.Optional, Create: `false`},
		})
)

// issue-routing-tag: database/dbaas-adb
func TestDatabaseAutonomousDatabaseVectorWorkload(t *testing.T) {
	shouldSkipADBStest := os.Getenv("TF_VAR_should_skip_adbs_test")
	if shouldSkipADBStest == "true" {
		t.Skip("Skipping TestDatabaseAutonomousDatabaseVectorWorkload test.\n" + "Current TF_VAR_should_skip_adbs_test=" + shouldSkipADBStest)
	}

	httpreplay.SetScenario("TestDatabaseAutonomousDatabaseVectorWorkload")
	defer httpreplay.SaveScenario()

	config := acctest.ProviderTestConfig()

	compartmentId := utils.GetEnvSettingWithBlankDefault("compartment_ocid")
	compartmentIdVariableStr := fmt.Sprintf("variable \"compartment_id\" { default = \"%s\" }\n", compartmentId)

	resourceName := "oci_database_autonomous_database.test_autonomous_database_vec"
	vecAdbName := utils.RandomString(1, utils.CharsetWithoutDigits) + utils.RandomString(13, utils.Charset)
	var resourceID string

	vecRepresentation := acctest.GetMultipleUpdatedRepresenationCopy(
		[]string{"db_name", "compartment_id"},
		[]interface{}{
			acctest.Representation{RepType: acctest.Required, Create: vecAdbName},
			acctest.Representation{RepType: acctest.Required, Create: `${var.compartment_id}`},
		},
		autonomousDatabaseRepresentationVecDevTier)
	vecLicenseIncludedRepresentation := acctest.GetMultipleUpdatedRepresenationCopy(
		[]string{"db_name", "compartment_id"},
		[]interface{}{
			acctest.Representation{RepType: acctest.Required, Create: vecAdbName},
			acctest.Representation{RepType: acctest.Required, Create: `${var.compartment_id}`},
		},
		autonomousDatabaseRepresentationVecLicenseIncluded)
	vecOltpRepresentation := acctest.GetMultipleUpdatedRepresenationCopy(
		[]string{"db_name", "compartment_id"},
		[]interface{}{
			acctest.Representation{RepType: acctest.Required, Create: vecAdbName},
			acctest.Representation{RepType: acctest.Required, Create: `${var.compartment_id}`},
		},
		autonomousDatabaseRepresentationPaidOltp)

	acctest.SaveConfigContent(config+compartmentIdVariableStr+DatabaseAutonomousDatabaseResourceDependencies+
		acctest.GenerateResourceFromRepresentationMap("oci_database_autonomous_database", "test_autonomous_database_vec", acctest.Optional, acctest.Create, vecRepresentation),
		"database", "autonomousDatabaseVector", t)

	acctest.ResourceTest(t, testAccCheckDatabaseAutonomousDatabaseDestroy, []resource.TestStep{
		{
			Config: config + compartmentIdVariableStr + DatabaseAutonomousDatabaseResourceDependencies,
		},
		{
			Config: config + compartmentIdVariableStr + DatabaseAutonomousDatabaseResourceDependencies +
				acctest.GenerateResourceFromRepresentationMap("oci_database_autonomous_database", "test_autonomous_database_vec", acctest.Optional, acctest.Create, vecRepresentation),
			Check: acctest.ComposeAggregateTestCheckFuncWrapper(
				resource.TestCheckResourceAttr(resourceName, "db_workload", "VEC"),
				resource.TestCheckResourceAttr(resourceName, "compartment_id", compartmentId),
				resource.TestCheckResourceAttr(resourceName, "db_name", vecAdbName),
				resource.TestCheckResourceAttr(resourceName, "compute_model", "ECPU"),
				resource.TestCheckResourceAttr(resourceName, "compute_count", "4"),
				resource.TestCheckResourceAttr(resourceName, "is_dev_tier", "true"),
				resource.TestCheckResourceAttr(resourceName, "vector_user_config.#", "1"),
				resource.TestCheckResourceAttr(resourceName, "vector_user_config.0.password", "BEstrO0ng_#11"),
				resource.TestCheckResourceAttr(resourceName, "vector_user_config.0.username", "username"),
				resource.TestCheckResourceAttrSet(resourceName, "id"),
				resource.TestCheckResourceAttr(resourceName, "license_model", "LICENSE_INCLUDED"),
				resource.TestCheckResourceAttr(resourceName, "is_local_data_guard_enabled", "false"),
				resource.TestCheckResourceAttr(resourceName, "is_remote_data_guard_enabled", "false"),
				testAccCheckDatabaseAutonomousDatabaseID(resourceName, &resourceID, false),
			),
		},
		{
			Config: config + compartmentIdVariableStr + DatabaseAutonomousDatabaseResourceDependencies +
				acctest.GenerateResourceFromRepresentationMap("oci_database_autonomous_database", "test_autonomous_database_vec", acctest.Optional, acctest.Update, vecLicenseIncludedRepresentation),
			Check: acctest.ComposeAggregateTestCheckFuncWrapper(
				resource.TestCheckResourceAttr(resourceName, "db_workload", "VEC"),
				resource.TestCheckResourceAttr(resourceName, "is_dev_tier", "false"),
				resource.TestCheckResourceAttr(resourceName, "is_free_tier", "false"),
				resource.TestCheckResourceAttr(resourceName, "license_model", "LICENSE_INCLUDED"),
				resource.TestCheckResourceAttr(resourceName, "vector_user_config.#", "1"),
				resource.TestCheckResourceAttr(resourceName, "vector_user_config.0.password", "BEstrO0ng_#11"),
				testAccCheckDatabaseAutonomousDatabaseID(resourceName, &resourceID, false),
			),
		},
		{
			ImportState:       true,
			ImportStateVerify: true,
			ImportStateVerifyIgnore: []string{
				"admin_password",
				"is_preview_version_with_service_terms_accepted",
				"vector_user_config",
			},
			ResourceName: resourceName,
		},
		{
			Config: config + compartmentIdVariableStr + DatabaseAutonomousDatabaseResourceDependencies +
				acctest.GenerateResourceFromRepresentationMap("oci_database_autonomous_database", "test_autonomous_database_vec", acctest.Optional, acctest.Update, vecOltpRepresentation),
			Check: acctest.ComposeAggregateTestCheckFuncWrapper(
				resource.TestCheckResourceAttr(resourceName, "db_workload", "OLTP"),
				resource.TestCheckResourceAttr(resourceName, "compartment_id", compartmentId),
				resource.TestCheckResourceAttr(resourceName, "compute_model", "ECPU"),
				resource.TestCheckResourceAttr(resourceName, "compute_count", "4"),
				resource.TestCheckResourceAttr(resourceName, "is_dev_tier", "false"),
				resource.TestCheckResourceAttr(resourceName, "vector_user_config.#", "0"),
				testAccCheckDatabaseAutonomousDatabaseID(resourceName, &resourceID, false),
			),
		},
	})
}

// issue-routing-tag: database/dbaas-adb
func TestDatabaseAutonomousDatabaseVectorWorkloadFreeTierToPaid(t *testing.T) {
	shouldSkipADBStest := os.Getenv("TF_VAR_should_skip_adbs_test")
	if shouldSkipADBStest == "true" {
		t.Skip("Skipping TestDatabaseAutonomousDatabaseVectorWorkloadFreeTierToPaid test.\n" + "Current TF_VAR_should_skip_adbs_test=" + shouldSkipADBStest)
	}

	httpreplay.SetScenario("TestDatabaseAutonomousDatabaseVectorWorkloadFreeTierToPaid")
	defer httpreplay.SaveScenario()

	config := acctest.ProviderTestConfig()
	compartmentId := utils.GetEnvSettingWithBlankDefault("compartment_ocid")
	compartmentIdVariableStr := fmt.Sprintf("variable \"compartment_id\" { default = \"%s\" }\n", compartmentId)

	resourceName := "oci_database_autonomous_database.test_autonomous_database_vec_free"
	vecAdbName := utils.RandomString(1, utils.CharsetWithoutDigits) + utils.RandomString(13, utils.Charset)
	var resourceID string
	vecFreeTierRepresentation := acctest.GetMultipleUpdatedRepresenationCopy(
		[]string{"db_name", "compartment_id"},
		[]interface{}{
			acctest.Representation{RepType: acctest.Required, Create: vecAdbName},
			acctest.Representation{RepType: acctest.Required, Create: `${var.compartment_id}`},
		},
		autonomousDatabaseRepresentationVecFreeTier)
	vecLicenseIncludedRepresentation := acctest.GetMultipleUpdatedRepresenationCopy(
		[]string{"db_name", "compartment_id"},
		[]interface{}{
			acctest.Representation{RepType: acctest.Required, Create: vecAdbName},
			acctest.Representation{RepType: acctest.Required, Create: `${var.compartment_id}`},
		},
		autonomousDatabaseRepresentationVecLicenseIncluded)
	vecOltpRepresentation := acctest.GetMultipleUpdatedRepresenationCopy(
		[]string{"db_name", "compartment_id"},
		[]interface{}{
			acctest.Representation{RepType: acctest.Required, Create: vecAdbName},
			acctest.Representation{RepType: acctest.Required, Create: `${var.compartment_id}`},
		},
		autonomousDatabaseRepresentationPaidOltp)

	acctest.ResourceTest(t, testAccCheckDatabaseAutonomousDatabaseDestroy, []resource.TestStep{
		{
			Config: config + compartmentIdVariableStr + DatabaseAutonomousDatabaseResourceDependencies,
		},
		{
			Config: config + compartmentIdVariableStr + DatabaseAutonomousDatabaseResourceDependencies +
				acctest.GenerateResourceFromRepresentationMap("oci_database_autonomous_database", "test_autonomous_database_vec_free", acctest.Optional, acctest.Create, vecFreeTierRepresentation),
			Check: acctest.ComposeAggregateTestCheckFuncWrapper(
				resource.TestCheckResourceAttr(resourceName, "db_workload", "VEC"),
				resource.TestCheckResourceAttr(resourceName, "is_free_tier", "true"),
				resource.TestCheckResourceAttr(resourceName, "vector_user_config.#", "1"),
				resource.TestCheckResourceAttr(resourceName, "vector_user_config.0.password", "BEstrO0ng_#11"),
				testAccCheckDatabaseAutonomousDatabaseID(resourceName, &resourceID, false),
			),
		},
		{
			Config: config + compartmentIdVariableStr + DatabaseAutonomousDatabaseResourceDependencies +
				acctest.GenerateResourceFromRepresentationMap("oci_database_autonomous_database", "test_autonomous_database_vec_free", acctest.Optional, acctest.Update, vecLicenseIncludedRepresentation),
			Check: acctest.ComposeAggregateTestCheckFuncWrapper(
				resource.TestCheckResourceAttr(resourceName, "db_workload", "VEC"),
				resource.TestCheckResourceAttr(resourceName, "is_dev_tier", "false"),
				resource.TestCheckResourceAttr(resourceName, "is_free_tier", "false"),
				resource.TestCheckResourceAttr(resourceName, "license_model", "LICENSE_INCLUDED"),
				resource.TestCheckResourceAttr(resourceName, "vector_user_config.#", "1"),
				resource.TestCheckResourceAttr(resourceName, "vector_user_config.0.password", "BEstrO0ng_#11"),
				testAccCheckDatabaseAutonomousDatabaseID(resourceName, &resourceID, false),
			),
		},
		{
			Config: config + compartmentIdVariableStr + DatabaseAutonomousDatabaseResourceDependencies +
				acctest.GenerateResourceFromRepresentationMap("oci_database_autonomous_database", "test_autonomous_database_vec_free", acctest.Optional, acctest.Update, vecOltpRepresentation),
			Check: acctest.ComposeAggregateTestCheckFuncWrapper(
				resource.TestCheckResourceAttr(resourceName, "db_workload", "OLTP"),
				resource.TestCheckResourceAttr(resourceName, "is_dev_tier", "false"),
				resource.TestCheckResourceAttr(resourceName, "is_free_tier", "false"),
				resource.TestCheckResourceAttr(resourceName, "license_model", "LICENSE_INCLUDED"),
				resource.TestCheckResourceAttr(resourceName, "vector_user_config.#", "0"),
				testAccCheckDatabaseAutonomousDatabaseID(resourceName, &resourceID, false),
			),
		},
	})
}

// issue-routing-tag: database/dbaas-adb
func TestDatabaseAutonomousDatabaseNonVectorWorkloadFreeTierToPaidATP(t *testing.T) {
	shouldSkipADBStest := os.Getenv("TF_VAR_should_skip_adbs_test")
	if shouldSkipADBStest == "true" {
		t.Skip("Skipping TestDatabaseAutonomousDatabaseNonVectorWorkloadFreeTierToPaidATP test.\nCurrent TF_VAR_should_skip_adbs_test=" + shouldSkipADBStest)
	}

	httpreplay.SetScenario("TestDatabaseAutonomousDatabaseNonVectorWorkloadFreeTierToPaidATP")
	defer httpreplay.SaveScenario()

	config := acctest.ProviderTestConfig()
	compartmentID := utils.GetEnvSettingWithBlankDefault("compartment_ocid")
	compartmentIDVariableStr := fmt.Sprintf("variable \"compartment_id\" { default = \"%s\" }\n", compartmentID)

	resourceName := "oci_database_autonomous_database.test_autonomous_database_non_vector_free"
	databaseName := utils.RandomString(1, utils.CharsetWithoutDigits) + utils.RandomString(13, utils.Charset)
	var resourceID string

	freeOltpRepresentation := acctest.GetMultipleUpdatedRepresenationCopy(
		[]string{"db_name", "compartment_id"},
		[]interface{}{
			acctest.Representation{RepType: acctest.Required, Create: databaseName},
			acctest.Representation{RepType: acctest.Required, Create: `${var.compartment_id}`},
		},
		autonomousDatabaseRepresentationNonVectorFreeTierOltp)
	paidOltpRepresentation := acctest.GetMultipleUpdatedRepresenationCopy(
		[]string{"db_name", "compartment_id"},
		[]interface{}{
			acctest.Representation{RepType: acctest.Required, Create: databaseName},
			acctest.Representation{RepType: acctest.Required, Create: `${var.compartment_id}`},
		},
		autonomousDatabaseRepresentationNonVectorPaidOltp)

	acctest.ResourceTest(t, testAccCheckDatabaseAutonomousDatabaseDestroy, []resource.TestStep{
		{
			Config: config + compartmentIDVariableStr + DatabaseAutonomousDatabaseResourceDependencies,
		},
		{
			Config: config + compartmentIDVariableStr + DatabaseAutonomousDatabaseResourceDependencies +
				acctest.GenerateResourceFromRepresentationMap("oci_database_autonomous_database", "test_autonomous_database_non_vector_free", acctest.Optional, acctest.Create, freeOltpRepresentation),
			Check: acctest.ComposeAggregateTestCheckFuncWrapper(
				resource.TestCheckResourceAttr(resourceName, "db_workload", "OLTP"),
				resource.TestCheckResourceAttr(resourceName, "is_free_tier", "true"),
				testAccCheckDatabaseAutonomousDatabaseID(resourceName, &resourceID, false),
			),
		},
		{
			// Upgrading an Always Free ATP database retains its OLTP workload. OCI
			// rejects changing it to AJD while it is still on the free tier.
			Config: config + compartmentIDVariableStr + DatabaseAutonomousDatabaseResourceDependencies +
				acctest.GenerateResourceFromRepresentationMap("oci_database_autonomous_database", "test_autonomous_database_non_vector_free", acctest.Optional, acctest.Update, paidOltpRepresentation),
			Check: acctest.ComposeAggregateTestCheckFuncWrapper(
				resource.TestCheckResourceAttr(resourceName, "db_workload", "OLTP"),
				resource.TestCheckResourceAttr(resourceName, "is_free_tier", "false"),
				testAccCheckDatabaseAutonomousDatabaseID(resourceName, &resourceID, false),
			),
		},
	})
}

// issue-routing-tag: database/dbaas-adb
func TestDatabaseAutonomousDatabaseVectorWorkloadDevTierToPaidATP(t *testing.T) {
	testDatabaseAutonomousDatabaseVectorWorkloadTierToPaidATP(t, "TestDatabaseAutonomousDatabaseVectorWorkloadDevTierToPaidATP", "test_autonomous_database_vec_dev_to_atp", autonomousDatabaseRepresentationVecDevTier)
}

// issue-routing-tag: database/dbaas-adb
func TestDatabaseAutonomousDatabaseVectorWorkloadFreeTierToPaidATP(t *testing.T) {
	testDatabaseAutonomousDatabaseVectorWorkloadTierToPaidATP(t, "TestDatabaseAutonomousDatabaseVectorWorkloadFreeTierToPaidATP", "test_autonomous_database_vec_free_to_atp", autonomousDatabaseRepresentationVecFreeTier)
}

func testDatabaseAutonomousDatabaseVectorWorkloadTierToPaidATP(t *testing.T, scenario string, resourceShortName string, initialRepresentation map[string]interface{}) {
	shouldSkipADBStest := os.Getenv("TF_VAR_should_skip_adbs_test")
	if shouldSkipADBStest == "true" {
		t.Skip("Skipping " + scenario + " test.\nCurrent TF_VAR_should_skip_adbs_test=" + shouldSkipADBStest)
	}

	httpreplay.SetScenario(scenario)
	defer httpreplay.SaveScenario()

	config := acctest.ProviderTestConfig()
	compartmentId := utils.GetEnvSettingWithBlankDefault("compartment_ocid")
	compartmentIdVariableStr := fmt.Sprintf("variable \"compartment_id\" { default = \"%s\" }\n", compartmentId)

	resourceName := "oci_database_autonomous_database." + resourceShortName
	vecAdbName := utils.RandomString(1, utils.CharsetWithoutDigits) + utils.RandomString(13, utils.Charset)
	var resourceID string
	vecInitialRepresentation := acctest.GetMultipleUpdatedRepresenationCopy(
		[]string{"db_name", "compartment_id"},
		[]interface{}{
			acctest.Representation{RepType: acctest.Required, Create: vecAdbName},
			acctest.Representation{RepType: acctest.Required, Create: `${var.compartment_id}`},
		},
		initialRepresentation)
	vecOltpRepresentation := acctest.GetMultipleUpdatedRepresenationCopy(
		[]string{"db_name", "compartment_id"},
		[]interface{}{
			acctest.Representation{RepType: acctest.Required, Create: vecAdbName},
			acctest.Representation{RepType: acctest.Required, Create: `${var.compartment_id}`},
		},
		autonomousDatabaseRepresentationPaidOltp)

	acctest.ResourceTest(t, testAccCheckDatabaseAutonomousDatabaseDestroy, []resource.TestStep{
		{
			Config: config + compartmentIdVariableStr + DatabaseAutonomousDatabaseResourceDependencies,
		},
		{
			Config: config + compartmentIdVariableStr + DatabaseAutonomousDatabaseResourceDependencies +
				acctest.GenerateResourceFromRepresentationMap("oci_database_autonomous_database", resourceShortName, acctest.Optional, acctest.Create, vecInitialRepresentation),
			Check: acctest.ComposeAggregateTestCheckFuncWrapper(
				resource.TestCheckResourceAttr(resourceName, "db_workload", "VEC"),
				resource.TestCheckResourceAttr(resourceName, "vector_user_config.#", "1"),
				testAccCheckDatabaseAutonomousDatabaseID(resourceName, &resourceID, false),
			),
		},
		{
			Config: config + compartmentIdVariableStr + DatabaseAutonomousDatabaseResourceDependencies +
				acctest.GenerateResourceFromRepresentationMap("oci_database_autonomous_database", resourceShortName, acctest.Optional, acctest.Update, vecOltpRepresentation),
			Check: acctest.ComposeAggregateTestCheckFuncWrapper(
				resource.TestCheckResourceAttr(resourceName, "db_workload", "OLTP"),
				resource.TestCheckResourceAttr(resourceName, "is_dev_tier", "false"),
				resource.TestCheckResourceAttr(resourceName, "is_free_tier", "false"),
				resource.TestCheckResourceAttr(resourceName, "license_model", "LICENSE_INCLUDED"),
				resource.TestCheckResourceAttr(resourceName, "vector_user_config.#", "0"),
				testAccCheckDatabaseAutonomousDatabaseID(resourceName, &resourceID, false),
			),
		},
	})
}

// issue-routing-tag: database/dbaas-adb
func TestDatabaseAutonomousDatabaseVectorWorkloadVaultCredentials(t *testing.T) {
	shouldSkipADBStest := os.Getenv("TF_VAR_should_skip_adbs_test")
	if shouldSkipADBStest == "true" {
		t.Skip("Skipping TestDatabaseAutonomousDatabaseVectorWorkloadVaultCredentials test.\n" + "Current TF_VAR_should_skip_adbs_test=" + shouldSkipADBStest)
	}

	okvSecret := utils.GetEnvSettingWithBlankDefault("okv_secret")
	if okvSecret == "" {
		t.Skip("Skipping TestDatabaseAutonomousDatabaseVectorWorkloadVaultCredentials because okv_secret is not configured")
	}

	httpreplay.SetScenario("TestDatabaseAutonomousDatabaseVectorWorkloadVaultCredentials")
	defer httpreplay.SaveScenario()

	config := acctest.ProviderTestConfig()
	compartmentId := utils.GetEnvSettingWithBlankDefault("compartment_ocid")
	compartmentIdVariableStr := fmt.Sprintf("variable \"compartment_id\" { default = \"%s\" }\n", compartmentId)
	okvSecretVariableStr := fmt.Sprintf("variable \"okv_secret\" { default = \"%s\" }\n", okvSecret)

	resourceName := "oci_database_autonomous_database.test_autonomous_database_vec"
	vecAdbName := utils.RandomString(1, utils.CharsetWithoutDigits) + utils.RandomString(13, utils.Charset)
	var resourceID string
	vecSecretRepresentation := acctest.GetMultipleUpdatedRepresenationCopy(
		[]string{"db_name", "compartment_id", "vector_user_config"},
		[]interface{}{
			acctest.Representation{RepType: acctest.Required, Create: vecAdbName},
			acctest.Representation{RepType: acctest.Required, Create: `${var.compartment_id}`},
			acctest.RepresentationGroup{RepType: acctest.Optional, Group: DatabaseAutonomousDatabaseVectorUserConfigSecretRepresentation},
		},
		autonomousDatabaseRepresentationVecDevTier)
	vecSecretVersionRepresentation := acctest.GetUpdatedRepresentationCopy(
		"vector_user_config",
		acctest.RepresentationGroup{RepType: acctest.Optional, Group: DatabaseAutonomousDatabaseVectorUserConfigSecretVersionRepresentation},
		vecSecretRepresentation)

	acctest.ResourceTest(t, testAccCheckDatabaseAutonomousDatabaseDestroy, []resource.TestStep{
		{
			Config: config + compartmentIdVariableStr + okvSecretVariableStr + DatabaseAutonomousDatabaseResourceDependencies,
		},
		{
			Config: config + compartmentIdVariableStr + okvSecretVariableStr + DatabaseAutonomousDatabaseResourceDependencies +
				acctest.GenerateResourceFromRepresentationMap("oci_database_autonomous_database", "test_autonomous_database_vec", acctest.Optional, acctest.Create, vecSecretRepresentation),
			Check: acctest.ComposeAggregateTestCheckFuncWrapper(
				resource.TestCheckResourceAttr(resourceName, "db_workload", "VEC"),
				resource.TestCheckResourceAttr(resourceName, "vector_user_config.#", "1"),
				resource.TestCheckResourceAttr(resourceName, "vector_user_config.0.secret_id", okvSecret),
				resource.TestCheckResourceAttr(resourceName, "vector_user_config.0.username", "username"),
				testAccCheckDatabaseAutonomousDatabaseID(resourceName, &resourceID, false),
			),
		},
		{
			Config: config + compartmentIdVariableStr + okvSecretVariableStr + DatabaseAutonomousDatabaseResourceDependencies +
				acctest.GenerateResourceFromRepresentationMap("oci_database_autonomous_database", "test_autonomous_database_vec", acctest.Optional, acctest.Update, vecSecretVersionRepresentation),
			Check: acctest.ComposeAggregateTestCheckFuncWrapper(
				resource.TestCheckResourceAttr(resourceName, "db_workload", "VEC"),
				resource.TestCheckResourceAttr(resourceName, "vector_user_config.#", "1"),
				resource.TestCheckResourceAttr(resourceName, "vector_user_config.0.secret_id", okvSecret),
				resource.TestCheckResourceAttr(resourceName, "vector_user_config.0.secret_version_number", "1"),
				resource.TestCheckResourceAttr(resourceName, "vector_user_config.0.username", "username"),
				// OCI resolves an omitted secret version to version 1. Setting that
				// same version explicitly is therefore not a configuration change.
				testAccCheckDatabaseAutonomousDatabaseID(resourceName, &resourceID, false),
			),
		},
	})
}

func testAccCheckDatabaseAutonomousDatabaseID(resourceName string, previousID *string, expectChange bool) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		currentID, err := acctest.FromInstanceState(s, resourceName, "id")
		if err != nil {
			return err
		}

		if *previousID == "" {
			*previousID = currentID
			return nil
		}

		idChanged := *previousID != currentID
		if idChanged != expectChange {
			if expectChange {
				return fmt.Errorf("resource was not recreated when vector_user_config changed")
			}
			return fmt.Errorf("resource was recreated when it was expected to update in place")
		}

		*previousID = currentID
		return nil
	}
}
