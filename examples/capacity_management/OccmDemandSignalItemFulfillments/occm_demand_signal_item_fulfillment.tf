// Read existing SDS/GMS records populated by the service. Configure the OCI provider separately.

variable "compartment_id" { type = string }
variable "fixture_id" { type = string }

data "oci_capacity_management_occm_demand_signal_item_fulfillments" "test_occm_demand_signal_item_fulfillments" {
  compartment_id             = var.compartment_id
  occm_demand_signal_item_id = var.fixture_id
}
data "oci_capacity_management_occm_demand_signal_item_fulfillment" "test_occm_demand_signal_item_fulfillment" {
  occm_demand_signal_item_id = var.fixture_id
}

output "test_occm_demand_signal_item_fulfillments_response" {
  description = "Response data returned by the OCI provider for this data source."
  value       = data.oci_capacity_management_occm_demand_signal_item_fulfillments.test_occm_demand_signal_item_fulfillments
}

output "test_occm_demand_signal_item_fulfillment_response" {
  description = "Response data returned by the OCI provider for this data source."
  value       = data.oci_capacity_management_occm_demand_signal_item_fulfillment.test_occm_demand_signal_item_fulfillment
}
