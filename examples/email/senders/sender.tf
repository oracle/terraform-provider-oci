// Copyright (c) 2017, 2024, Oracle and/or its affiliates. All rights reserved.
// Licensed under the Mozilla Public License v2.0

variable "tenancy_ocid" {}
variable "user_ocid" {}
variable "fingerprint" {}
variable "private_key_path" {}
variable "region" {}
variable "compartment_ocid" {}

variable "sender_defined_tags_value" {
  default = "value"
}

variable "sender_domain" {
  default = "cied.email.ap-mumbai-1.oci.oc-test.com"
}

variable "sender_email_address" {
  default = "JohnSmith@cied.email.ap-mumbai-1.oci.oc-test.com"
}

variable "sender_freeform_tags" {
  default = { "Department" = "Finance" }
}

variable "sender_state" {
  default = "ACTIVE"
}

provider "oci" {
  tenancy_ocid     = var.tenancy_ocid
  user_ocid        = var.user_ocid
  fingerprint      = var.fingerprint
  private_key_path = var.private_key_path
  region           = var.region
}

resource "oci_email_sender" "test_sender" {
  #Required
  compartment_id = var.compartment_ocid
  email_address  = var.sender_email_address

  #Optional
  defined_tags    = tomap({ "${oci_identity_tag_namespace.tag-namespace1.name}.${oci_identity_tag.tag1.name}" = var.sender_defined_tags_value })
  email_domain_id = oci_email_email_domain.test_email_domain_cied1.id
  freeform_tags   = var.sender_freeform_tags

  lifecycle {
    ignore_changes = [defined_tags]
  }
}


resource "oci_identity_tag_namespace" "tag-namespace1" {
  compartment_id = var.tenancy_ocid
  description    = "example tag namespace"
  name           = "example-tag-namespace-all"
  is_retired     = false
}

resource "oci_identity_tag" "tag1" {
  description      = "example tag"
  name             = "example-tag"
  tag_namespace_id = oci_identity_tag_namespace.tag-namespace1.id
  is_cost_tracking = false
  is_retired       = false
}

resource "oci_email_email_domain" "test_email_domain_cied1" {
  compartment_id = var.compartment_ocid
  name           = var.sender_domain
}


data "oci_email_senders" "test_senders" {
  #Required
  compartment_id = var.compartment_ocid

  #Optional
  domain          = var.sender_domain
  email_address   = var.sender_email_address
  email_domain_id = oci_email_email_domain.test_email_domain_cied1.id
  state           = var.sender_state
}

