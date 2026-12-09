// Copyright (c) 2026, Oracle and/or its affiliates. All rights reserved.
// Licensed under the Mozilla Public License v2.0


// Examples for creating Autonomous AI Databases of the "Vector" workload type

resource "random_string" "autonomous_database_admin_password" {
  length      = 16
  min_numeric = 1
  min_lower   = 1
  min_upper   = 1
  min_special = 1
}

resource "random_string" "autonomous_database_vector_user_password" {
  length      = 16
  min_numeric = 1
  min_lower   = 1
  min_upper   = 1
  min_special = 1
}

data "oci_database_autonomous_db_versions" "test_autonomous_db_versions_26ai" {
  #Required
  compartment_id = var.compartment_ocid

  #Optional
  db_workload = var.autonomous_database_db_workload

  filter {
    name   = "version"
    values = ["26ai"]
  }
}

resource "oci_database_autonomous_database" "autonomous_database_vector_free_tier" {
  #Required
  admin_password = random_string.autonomous_database_admin_password.result
  compartment_id = var.compartment_ocid
  db_name        = "adbVectorFree"
  source         = "NONE"

  vector_user_config {
    password = random_string.autonomous_database_vector_user_password.result
    username = "exampleVectorUser"
  }

  #Optional
  db_version   = data.oci_database_autonomous_db_versions.test_autonomous_db_versions_26ai.autonomous_db_versions[0].version
  db_workload  = var.autonomous_database_db_workload
  display_name = "example_autonomous_database_vector_free"
  is_free_tier = true

  #Optional - pass specific tags to enable the Autonomous AI Database MCP server
  #This is not required to use Autonomous AI Vector Database
  #See: https://docs.oracle.com/en/cloud/paas/autonomous-database/serverless/adbsb/mcp-server.html
  freeform_tags = {
    "adb$feature" = "{\"name\":\"mcp_server\",\"enable\":true}"
  }
}

resource "oci_database_autonomous_database" "autonomous_database_vector_dev_tier" {
  #Required
  admin_password          = random_string.autonomous_database_admin_password.result
  compartment_id          = var.compartment_ocid
  compute_count           = "4"
  compute_model           = "ECPU"
  data_storage_size_in_gb = "20"
  db_name                 = "adbVectorDev"
  source                  = "NONE"

  vector_user_config {
    password = random_string.autonomous_database_vector_user_password.result
    username = "exampleVectorUser"
  }

  #Optional
  db_version    = data.oci_database_autonomous_db_versions.test_autonomous_db_versions_26ai.autonomous_db_versions[0].version
  db_workload   = var.autonomous_database_db_workload
  display_name  = "example_autonomous_database_vector_dev"
  is_dev_tier   = true
  license_model = "LICENSE_INCLUDED"

  #Optional - pass specific tags to enable the Autonomous AI Database MCP server
  #This is not required to use Autonomous AI Vector Database
  #See: https://docs.oracle.com/en/cloud/paas/autonomous-database/serverless/adbsb/mcp-server.html
  freeform_tags = {
    "adb$feature" = "{\"name\":\"mcp_server\",\"enable\":true}"
  }

}

resource "oci_database_autonomous_database" "autonomous_database_vector_license_included" {
  #Required
  admin_password          = random_string.autonomous_database_admin_password.result
  compartment_id          = var.compartment_ocid
  compute_count           = "4"
  compute_model           = "ECPU"
  data_storage_size_in_gb = "20"
  db_name                 = "adbVectorLicenseIncluded"
  source                  = "NONE"

  vector_user_config {
    password = random_string.autonomous_database_vector_user_password.result
    username = "exampleVectorUser"
  }

  #Optional
  db_version    = data.oci_database_autonomous_db_versions.test_autonomous_db_versions_26ai.autonomous_db_versions[0].version
  db_workload   = var.autonomous_database_db_workload
  display_name  = "example_autonomous_database_vector_license_included"
  license_model = "LICENSE_INCLUDED"

  #Optional - pass specific tags to enable the Autonomous AI Database MCP server
  #This is not required to use Autonomous AI Vector Database
  #See: https://docs.oracle.com/en/cloud/paas/autonomous-database/serverless/adbsb/mcp-server.html
  freeform_tags = {
    "adb$feature" = "{\"name\":\"mcp_server\",\"enable\":true}"
  }
}
