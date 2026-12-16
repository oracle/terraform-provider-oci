terraform {
  required_providers {
    oci = {
      source = "oracle/oci"
    }
  }
}

variable "parent_tenancy_ocid" {
  type        = string
  description = "OCID of the parent tenancy."
}

variable "child_tenancy_name" {
  type        = string
  description = "Unique name for the child tenancy, using lowercase letters and digits."
}

variable "child_home_region" {
  type        = string
  description = "Home region for the child tenancy. The parent tenancy must subscribe to this region."
}

variable "child_admin_email" {
  type        = string
  description = "Email address of the administrator who will activate the child tenancy."
}

resource "oci_tenantmanagercontrolplane_child_tenancy" "example" {
  admin_email    = var.child_admin_email
  compartment_id = var.parent_tenancy_ocid
  home_region    = var.child_home_region
  tenancy_name   = var.child_tenancy_name
}
