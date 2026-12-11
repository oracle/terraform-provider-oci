// Copyright (c) 2017, 2024, Oracle and/or its affiliates. All rights reserved.
// Licensed under the Mozilla Public License v2.0

variable "tenancy_ocid" {}
variable "user_ocid" {}
variable "fingerprint" {}
variable "private_key_path" {}
variable "region" {}
variable "compartment_id" {}
variable "model_artifact_signature_defined_tags_value" {
  default = "value"
}

variable "model_artifact_signature_digest" {
  default = "digest"
}

variable "model_artifact_signature_display_name" {
  default = "displayName"
}

variable "model_artifact_signature_freeform_tags" {
  default = { "Department" = "Finance" }
}

variable "model_artifact_signature_signing_algorithm" {
  default = "SHA_224_RSA_PKCS_PSS"
}

variable "model_artifact_signature_state" {
  default = "AVAILABLE"
}



provider "oci" {
  tenancy_ocid     = var.tenancy_ocid
  user_ocid        = var.user_ocid
  fingerprint      = var.fingerprint
  private_key_path = var.private_key_path
  region           = var.region
}

resource "oci_datascience_model_artifact_signature" "test_model_artifact_signature" {
  #Required
  compartment_id     = var.compartment_id
  kms_key_id         = oci_kms_key.test_key.id
  kms_key_version_id = oci_kms_key_version.test_key_version.id
  model_id           = oci_datascience_model.test_model.id
  signing_algorithm  = var.model_artifact_signature_signing_algorithm

  #Optional
  defined_tags  = tomap({ oci_identity_tag_namespace.tag-namespace1.name.oci_identity_tag.tag1.name = var.model_artifact_signature_defined_tags_value })
  display_name  = var.model_artifact_signature_display_name
  freeform_tags = var.model_artifact_signature_freeform_tags
}

data "oci_datascience_model_artifact_signatures" "test_model_artifact_signatures" {
  #Required
  compartment_id = var.compartment_id
  model_id       = oci_datascience_model.test_model.id

  #Optional
  digest       = var.model_artifact_signature_digest
  display_name = var.model_artifact_signature_display_name
  state        = var.model_artifact_signature_state
}

