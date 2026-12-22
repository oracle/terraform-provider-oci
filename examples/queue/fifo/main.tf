resource "oci_queue_queue" "fifo" {
  compartment_id = var.compartment_id
  display_name   = var.queue_display_name
  queue_type     = "FIFO"

  # FIFO policy is immutable after creation; changing any value replaces this queue.
  fifo_config {
    deduplication_window_seconds   = 600
    is_content_based_dedup_enabled = "TRUE"
    max_inflight_per_channel       = 1
  }
}

# Read the created queue back to expose the service-returned FIFO policy.
data "oci_queue_queue" "fifo" {
  queue_id = oci_queue_queue.fifo.id
}

output "queue_id" {
  description = "OCID of the created FIFO queue."
  value       = oci_queue_queue.fifo.id
}

output "fifo_policy" {
  description = "FIFO policy returned by the Queue service."
  value = {
    deduplication_window_seconds   = data.oci_queue_queue.fifo.fifo_config[0].deduplication_window_seconds
    is_content_based_dedup_enabled = data.oci_queue_queue.fifo.fifo_config[0].is_content_based_dedup_enabled
    max_inflight_per_channel       = data.oci_queue_queue.fifo.fifo_config[0].max_inflight_per_channel
  }
}
