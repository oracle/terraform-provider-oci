variable "compartment_id" { type = string }

data "oci_capacity_management_occm_customer_group_config" "example" {
  compartment_id = var.compartment_id
}

output "example_response" {
  description = "Response data returned by the OCI provider for this data source."
  value       = data.oci_capacity_management_occm_customer_group_config.example
}
