// Copyright (c) 2017, 2024, Oracle and/or its affiliates. All rights reserved.
// Licensed under the Mozilla Public License v2.0

variable "tenancy_ocid" {}
variable "user_ocid" {}
variable "fingerprint" {}
variable "private_key_path" {}
variable "region" {}
variable "compartment_id" {}
variable "data_science_private_endpoint_created_by" {
  default = "createdBy"
}

variable "data_science_private_endpoint_data_science_resource_type" {
  default = "NOTEBOOK_SESSION"
}

variable "data_science_private_endpoint_defined_tags_value" {
  default = "value"
}

variable "data_science_private_endpoint_description" {
  default = "description"
}

variable "data_science_private_endpoint_display_name" {
  default = "pe_1234"
}

variable "data_science_private_endpoint_freeform_tags" {
  default = { "Department" = "Finance" }
}

variable "data_science_private_endpoint_nsg_ids" {
  default = []
}

variable "data_science_private_endpoint_state" {
  default = "AVAILABLE"
}

variable "data_science_private_endpoint_sub_domain" {
  default = "subDomain"
}



provider "oci" {
  tenancy_ocid     = var.tenancy_ocid
  user_ocid        = var.user_ocid
  fingerprint      = var.fingerprint
  private_key_path = var.private_key_path
  region           = var.region
}

resource "oci_datascience_data_science_private_endpoint" "test_data_science_private_endpoint" {
  #Required
  compartment_id             = var.compartment_id
  data_science_resource_type = var.data_science_private_endpoint_data_science_resource_type
  subnet_id                  = oci_core_subnet.test_subnet.id

  #Optional
  defined_tags  = tomap({ oci_identity_tag_namespace.tag-namespace1.name.oci_identity_tag.tag1.name = var.data_science_private_endpoint_defined_tags_value })
  description   = var.data_science_private_endpoint_description
  display_name  = var.data_science_private_endpoint_display_name
  freeform_tags = var.data_science_private_endpoint_freeform_tags
  nsg_ids       = var.data_science_private_endpoint_nsg_ids
  sub_domain    = var.data_science_private_endpoint_sub_domain
}

data "oci_datascience_data_science_private_endpoints" "test_data_science_private_endpoints" {
  #Required
  compartment_id = var.compartment_id

  #Optional
  created_by                 = var.data_science_private_endpoint_created_by
  data_science_resource_type = var.data_science_private_endpoint_data_science_resource_type
  display_name               = var.data_science_private_endpoint_display_name
  state                      = var.data_science_private_endpoint_state
}

