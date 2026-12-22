// Copyright (c) 2017, 2024, Oracle and/or its affiliates. All rights reserved.
// Licensed under the Mozilla Public License v2.0

variable "tenancy_ocid" {}
variable "user_ocid" {}
variable "fingerprint" {}
variable "private_key_path" {}
variable "region" {}
variable "compartment_id" {}
variable "model_backup_setting_backup_region" {
  default = "backupRegion"
}

variable "model_backup_setting_customer_notification_type" {
  default = "NONE"
}

variable "model_backup_setting_is_backup_enabled" {
  default = false
}

variable "model_category" {
  default = "USER"
}

variable "model_created_by" {
  default = "createdBy"
}

variable "model_custom_metadata_list_category" {
  default = "category"
}

variable "model_custom_metadata_list_description" {
  default = "description"
}

variable "model_custom_metadata_list_has_artifact" {
  default = false
}

variable "model_custom_metadata_list_key" {
  default = "key"
}

variable "model_custom_metadata_list_keywords" {
  default = []
}

variable "model_custom_metadata_list_value" {
  default = "value"
}

variable "model_defined_metadata_list_category" {
  default = "category"
}

variable "model_defined_metadata_list_description" {
  default = "description"
}

variable "model_defined_metadata_list_has_artifact" {
  default = false
}

variable "model_defined_metadata_list_key" {
  default = "key"
}

variable "model_defined_metadata_list_keywords" {
  default = []
}

variable "model_defined_metadata_list_value" {
  default = "value"
}

variable "model_defined_tags_value" {
  default = "value"
}

variable "model_description" {
  default = "description"
}

variable "model_display_name" {
  default = "displayName"
}

variable "model_freeform_tags" {
  default = { "Department" = "Finance" }
}

variable "model_id" {
  default = "id"
}

variable "model_input_schema" {
  default = "inputSchema"
}

variable "model_output_schema" {
  default = "outputSchema"
}

variable "model_retention_setting_archive_after_days" {
  default = 10
}

variable "model_retention_setting_customer_notification_type" {
  default = "NONE"
}

variable "model_retention_setting_delete_after_days" {
  default = 10
}

variable "model_state" {
  default = "ACTIVE"
}

variable "model_version_label" {
  default = "versionLabel"
}



provider "oci" {
  tenancy_ocid     = var.tenancy_ocid
  user_ocid        = var.user_ocid
  fingerprint      = var.fingerprint
  private_key_path = var.private_key_path
  region           = var.region
}

resource "oci_datascience_model" "test_model" {
  #Required
  compartment_id = var.compartment_id
  project_id     = oci_datascience_project.test_project.id

  #Optional
  backup_setting {
    #Required
    backup_region     = var.model_backup_setting_backup_region
    is_backup_enabled = var.model_backup_setting_is_backup_enabled

    #Optional
    customer_notification_type = var.model_backup_setting_customer_notification_type
  }
  custom_metadata_list {

    #Optional
    category     = var.model_custom_metadata_list_category
    description  = var.model_custom_metadata_list_description
    has_artifact = var.model_custom_metadata_list_has_artifact
    key          = var.model_custom_metadata_list_key
    keywords     = var.model_custom_metadata_list_keywords
    value        = var.model_custom_metadata_list_value
  }
  defined_metadata_list {

    #Optional
    category     = var.model_defined_metadata_list_category
    description  = var.model_defined_metadata_list_description
    has_artifact = var.model_defined_metadata_list_has_artifact
    key          = var.model_defined_metadata_list_key
    keywords     = var.model_defined_metadata_list_keywords
    value        = var.model_defined_metadata_list_value
  }
  defined_tags         = tomap({ oci_identity_tag_namespace.tag-namespace1.name.oci_identity_tag.tag1.name = var.model_defined_tags_value })
  description          = var.model_description
  display_name         = var.model_display_name
  freeform_tags        = var.model_freeform_tags
  input_schema         = var.model_input_schema
  model_version_set_id = oci_datascience_model_version_set.test_model_version_set.id
  output_schema        = var.model_output_schema
  retention_setting {
    #Required
    archive_after_days = var.model_retention_setting_archive_after_days

    #Optional
    customer_notification_type = var.model_retention_setting_customer_notification_type
    delete_after_days          = var.model_retention_setting_delete_after_days
  }
  version_label = var.model_version_label
}

data "oci_datascience_models" "test_models" {
  #Required
  compartment_id = var.compartment_id

  #Optional
  category               = var.model_category
  created_by             = var.model_created_by
  display_name           = var.model_display_name
  id                     = var.model_id
  model_version_set_name = oci_datascience_model_version_set.test_model_version_set.name
  project_id             = oci_datascience_project.test_project.id
  state                  = var.model_state
  version_label          = var.model_version_label
}

