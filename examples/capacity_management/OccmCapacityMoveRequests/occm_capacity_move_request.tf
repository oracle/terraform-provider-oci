// Read existing SDS/GMS records populated by the service. Configure the OCI provider separately.

variable "compartment_id" { type = string }
variable "fixture_id" { type = string }

data "oci_capacity_management_occm_capacity_move_requests" "test_occm_capacity_move_requests" {
  compartment_id           = var.compartment_id
  capacity_move_request_id = var.fixture_id
}
data "oci_capacity_management_occm_capacity_move_request" "test_occm_capacity_move_request" {
  occm_capacity_move_request_id = var.fixture_id
}

output "test_occm_capacity_move_requests_response" {
  description = "Response data returned by the OCI provider for this data source."
  value       = data.oci_capacity_management_occm_capacity_move_requests.test_occm_capacity_move_requests
}

output "test_occm_capacity_move_request_response" {
  description = "Response data returned by the OCI provider for this data source."
  value       = data.oci_capacity_management_occm_capacity_move_request.test_occm_capacity_move_request
}
