// Copyright (c) 2017, 2024, Oracle and/or its affiliates. All rights reserved.
// Licensed under the Mozilla Public License v2.0

variable "tenancy_ocid" {}
variable "user_ocid" {}
variable "fingerprint" {}
variable "private_key_path" {}
variable "region" {}
variable "compartment_id" {}
variable "model_group_create_type" {
  default = "CREATE"
}

variable "model_group_created_by" {
  default = "createdBy"
}

variable "model_group_defined_tags_value" {
  default = "value"
}

variable "model_group_description" {
  default = "description"
}

variable "model_group_display_name" {
  default = "displayName"
}

variable "model_group_freeform_tags" {
  default = { "Department" = "Finance" }
}

variable "model_group_id" {
  default = "id"
}

variable "model_group_member_model_entries_member_model_details_inference_key" {
  default = "inferenceKey"
}

variable "model_group_model_group_clone_source_details_model_group_clone_source_type" {
  default = "MODEL_GROUP"
}

variable "model_group_model_group_clone_source_details_modify_model_group_details_defined_tags_value" {
  default = "definedTags"
}

variable "model_group_model_group_clone_source_details_modify_model_group_details_description" {
  default = "description"
}

variable "model_group_model_group_clone_source_details_modify_model_group_details_display_name" {
  default = "displayName"
}

variable "model_group_model_group_clone_source_details_modify_model_group_details_freeform_tags" {
  default = "freeformTags"
}

variable "model_group_model_group_clone_source_details_modify_model_group_details_model_group_details_custom_metadata_list_category" {
  default = "category"
}

variable "model_group_model_group_clone_source_details_modify_model_group_details_model_group_details_custom_metadata_list_description" {
  default = "description"
}

variable "model_group_model_group_clone_source_details_modify_model_group_details_model_group_details_custom_metadata_list_key" {
  default = "key"
}

variable "model_group_model_group_clone_source_details_modify_model_group_details_model_group_details_custom_metadata_list_value" {
  default = "value"
}

variable "model_group_model_group_clone_source_details_modify_model_group_details_model_group_details_type" {
  default = "HOMOGENEOUS"
}

variable "model_group_model_group_clone_source_details_modify_model_group_details_version_label" {
  default = "versionLabel"
}

variable "model_group_model_group_clone_source_details_patch_model_group_member_model_details_items_operation" {
  default = "INSERT"
}

variable "model_group_model_group_clone_source_details_patch_model_group_member_model_details_items_values_inference_key" {
  default = "inferenceKey"
}

variable "model_group_model_group_details_custom_metadata_list_category" {
  default = "category"
}

variable "model_group_model_group_details_custom_metadata_list_description" {
  default = "description"
}

variable "model_group_model_group_details_custom_metadata_list_key" {
  default = "key"
}

variable "model_group_model_group_details_custom_metadata_list_value" {
  default = "value"
}

variable "model_group_model_group_details_type" {
  default = "HOMOGENEOUS"
}

variable "model_group_state" {
  default = "AVAILABLE"
}

variable "model_group_version_label" {
  default = "versionLabel"
}



provider "oci" {
  tenancy_ocid     = var.tenancy_ocid
  user_ocid        = var.user_ocid
  fingerprint      = var.fingerprint
  private_key_path = var.private_key_path
  region           = var.region
}

resource "oci_datascience_model_group" "test_model_group" {
  #Required
  compartment_id = var.compartment_id
  create_type    = var.model_group_create_type
  project_id     = oci_datascience_project.test_project.id

  #Optional
  defined_tags  = tomap({ oci_identity_tag_namespace.tag-namespace1.name.oci_identity_tag.tag1.name = var.model_group_defined_tags_value })
  description   = var.model_group_description
  display_name  = var.model_group_display_name
  freeform_tags = var.model_group_freeform_tags
  member_model_entries {

    #Optional
    member_model_details {

      #Optional
      inference_key = var.model_group_member_model_entries_member_model_details_inference_key
      model_id      = oci_datascience_model.test_model.id
    }
  }
  model_group_clone_source_details {
    #Required
    model_group_clone_source_type = var.model_group_model_group_clone_source_details_model_group_clone_source_type
    source_id                     = oci_datascience_source.test_source.id

    #Optional
    modify_model_group_details {

      #Optional
      defined_tags  = tomap({ oci_identity_tag_namespace.tag-namespace1.name.oci_identity_tag.tag1.name = var.model_group_model_group_clone_source_details_modify_model_group_details_defined_tags_value })
      description   = var.model_group_model_group_clone_source_details_modify_model_group_details_description
      display_name  = var.model_group_model_group_clone_source_details_modify_model_group_details_display_name
      freeform_tags = var.model_group_model_group_clone_source_details_modify_model_group_details_freeform_tags
      model_group_details {
        #Required
        type = var.model_group_model_group_clone_source_details_modify_model_group_details_model_group_details_type

        #Optional
        base_model_id = oci_datascience_model.test_model.id
        custom_metadata_list {

          #Optional
          category    = var.model_group_model_group_clone_source_details_modify_model_group_details_model_group_details_custom_metadata_list_category
          description = var.model_group_model_group_clone_source_details_modify_model_group_details_model_group_details_custom_metadata_list_description
          key         = var.model_group_model_group_clone_source_details_modify_model_group_details_model_group_details_custom_metadata_list_key
          value       = var.model_group_model_group_clone_source_details_modify_model_group_details_model_group_details_custom_metadata_list_value
        }
      }
      model_group_version_history_id = oci_datascience_model_group_version_history.test_model_group_version_history.id
      version_label                  = var.model_group_model_group_clone_source_details_modify_model_group_details_version_label
    }
    patch_model_group_member_model_details {

      #Optional
      items {
        #Required
        operation = var.model_group_model_group_clone_source_details_patch_model_group_member_model_details_items_operation
        values {
          #Required
          model_id = oci_datascience_model.test_model.id

          #Optional
          inference_key = var.model_group_model_group_clone_source_details_patch_model_group_member_model_details_items_values_inference_key
        }
      }
    }
  }
  model_group_details {
    #Required
    type = var.model_group_model_group_details_type

    #Optional
    base_model_id = oci_datascience_model.test_model.id
    custom_metadata_list {

      #Optional
      category    = var.model_group_model_group_details_custom_metadata_list_category
      description = var.model_group_model_group_details_custom_metadata_list_description
      key         = var.model_group_model_group_details_custom_metadata_list_key
      value       = var.model_group_model_group_details_custom_metadata_list_value
    }
  }
  model_group_version_history_id = oci_datascience_model_group_version_history.test_model_group_version_history.id
  version_label                  = var.model_group_version_label
}

data "oci_datascience_model_groups" "test_model_groups" {
  #Required
  compartment_id = var.compartment_id

  #Optional
  created_by                     = var.model_group_created_by
  display_name                   = var.model_group_display_name
  id                             = var.model_group_id
  model_group_version_history_id = oci_datascience_model_group_version_history.test_model_group_version_history.id
  project_id                     = oci_datascience_project.test_project.id
  state                          = var.model_group_state
}

