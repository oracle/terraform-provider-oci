---
subcategory: "Queue"
layout: "oci"
page_title: "Oracle Cloud Infrastructure: oci_queue_queue"
sidebar_current: "docs-oci-resource-queue-queue"
description: |-
  Provides the Queue resource in Oracle Cloud Infrastructure Queue service
---

# oci_queue_queue
This resource provides the Queue resource in Oracle Cloud Infrastructure Queue service.

Creates a new queue.


## Example Usage

```hcl
resource "oci_queue_queue" "test_queue" {
	#Required
	compartment_id = var.compartment_id
	display_name = var.queue_display_name

	#Optional
	capabilities {

		#Optional
		is_primary_consumer_group_enabled = var.queue_capabilities_is_primary_consumer_group_enabled
		primary_consumer_group_dead_letter_queue_delivery_count = var.queue_capabilities_primary_consumer_group_dead_letter_queue_delivery_count
		primary_consumer_group_display_name = var.queue_capabilities_primary_consumer_group_display_name
		primary_consumer_group_filter = var.queue_capabilities_primary_consumer_group_filter
		type = var.queue_capabilities_type
	}
	channel_consumption_limit = var.queue_channel_consumption_limit
	custom_encryption_key_id = oci_kms_key.test_key.id
	dead_letter_queue_delivery_count = var.queue_dead_letter_queue_delivery_count
	purge_trigger = var.purge_trigger
	purge_type = var.purge_type
	defined_tags = {"foo-namespace.bar-key"= "value"}
	freeform_tags = {"bar-key"= "value"}
	queue_type = "STANDARD"
	retention_in_seconds = var.queue_retention_in_seconds
	timeout_in_seconds = var.queue_timeout_in_seconds
	visibility_in_seconds = var.queue_visibility_in_seconds
}
```

To create a FIFO queue, use `queue_type = "FIFO"` and omit the `CONSUMER_GROUPS` capability:

```hcl
resource "oci_queue_queue" "fifo_queue" {
  compartment_id = var.compartment_id
  display_name   = "fifo-queue"
  queue_type     = "FIFO"

  fifo_config {
    deduplication_window_seconds   = 300
    is_content_based_dedup_enabled = "TRUE"
    max_inflight_per_channel       = 1
  }
}
```

Omitting `fifo_config` when creating a FIFO queue uses the service defaults: a 300-second deduplication window, content-based deduplication disabled (`"FALSE"`), and one in-flight message per channel. Changing `queue_type` or a configured FIFO setting replaces the queue. Omitting these optional fields on an existing queue preserves its current policy.

## Argument Reference

The following arguments are supported:

* `capabilities` - (Optional) (Updatable) The capability to add on the queue. FIFO queues do not support the CONSUMER_GROUPS capability.
	* `is_primary_consumer_group_enabled` - (Applicable when type=CONSUMER_GROUPS) (Updatable) Specifies if the primary consumer group should be automatically enabled after adding the capability.
	* `primary_consumer_group_dead_letter_queue_delivery_count` - (Applicable when type=CONSUMER_GROUPS) (Updatable) The number of times a message can be delivered to a consumer before being moved to the dead letter queue.  A value of 0 indicates that the DLQ is not used. If the value isn't set, it will be using the value defined at the queue level.
	* `primary_consumer_group_display_name` - (Applicable when type=CONSUMER_GROUPS) (Updatable) Name of the primary consumer group. If omitted, it will be named "Primary Consumer Group".
	* `primary_consumer_group_filter` - (Applicable when type=CONSUMER_GROUPS) The primary consumer group cannot have any filter hence this field will always be empty. An empty value means that all messages will be available in the primary consumer group.
	* `type` - (Optional) (Updatable) The type of the capability. Could be CONSUMER_GROUPS and/or LARGE_MESSAGES
* `channel_consumption_limit` - (Optional) (Updatable) The percentage of allocated queue resources that can be consumed by a single channel. For example, if a queue has a storage limit of 2Gb, and a single channel consumption limit is 0.1 (10%), that means data size of a single channel  can't exceed 200Mb. Consumption limit of 100% (default) means that a single channel can consume up-to all allocated queue's resources.
* `compartment_id` - (Required) (Updatable) The [OCID](https://docs.cloud.oracle.com/iaas/Content/General/Concepts/identifiers.htm) of the compartment containing the queue.
* `custom_encryption_key_id` - (Optional) (Updatable) The [OCID](https://docs.cloud.oracle.com/iaas/Content/General/Concepts/identifiers.htm) of the custom encryption key to be used to encrypt messages content.
* `dead_letter_queue_delivery_count` - (Optional) (Updatable) The number of times a message can be delivered to a consumer before being moved to the dead letter queue. A value of 0 indicates that the DLQ is not used.
* `defined_tags` - (Optional) (Updatable) Defined tags for this resource. Each key is predefined and scoped to a namespace. Example: `{"foo-namespace.bar-key": "value"}`
* `display_name` - (Required) (Updatable) The user-friendly name of the queue.
* `fifo_config` - (Optional) FIFO-specific configuration for `queue_type = "FIFO"`. Immutable after creation; changing a configured value replaces the queue.
	* `deduplication_window_seconds` - (Optional) The deduplication window in seconds, from `60` through `86400`. The service default on creation is `300`. Immutable after creation.
	* `is_content_based_dedup_enabled` - (Optional) `"TRUE"` or `"FALSE"`. When `"TRUE"`, deduplication is derived from the message payload when a deduplication ID is not provided. The service default on creation is `"FALSE"`. Immutable after creation.
	* `max_inflight_per_channel` - (Optional) The maximum number of in-flight messages per channel for a single-message receive. The only supported value is `1`. Immutable after creation. GetMessages can return one ordered batch of up to limit messages from an idle channel, even when limit exceeds this setting. No further messages can be received from that channel until all messages from the batch have left the in-flight state, for example through deletion or visibility expiry.
* `freeform_tags` - (Optional) (Updatable) Simple key-value pair that is applied without any predefined name, type or scope. Exists for cross-compatibility only. Example: `{"bar-key": "value"}`
* `queue_type` - (Optional) `STANDARD` or `FIFO`. The service default on creation is `STANDARD`. Immutable after creation; changing it replaces the queue.
* `retention_in_seconds` - (Optional) The retention period of messages in the queue, in seconds.
* `timeout_in_seconds` - (Optional) (Updatable) The default polling timeout of the messages in the queue, in seconds.
* `visibility_in_seconds` - (Optional) (Updatable) The default visibility timeout of the messages consumed from the queue, in seconds.
* `purge_trigger` - (Optional) (Updatable) An optional property when incremented triggers Purge. Could be set to any integer value.
* `purge_type` - (Optional) (Updatable) An optional value that specifies the purge behavior for the Queue. Could be set to NORMAL, DLQ or BOTH. If unset, the default value is NORMAL

** IMPORTANT **
Any change to a property that does not support update will force the destruction and recreation of the resource with the new property values

## Attributes Reference

The following attributes are exported:

* `capabilities` - The list of capabilities enabled on the queue. FIFO queues do not support the CONSUMER_GROUPS capability.
	* `is_primary_consumer_group_enabled` - Specifies if the primary consumer group should be automatically enabled after adding the capability.
	* `primary_consumer_group_dead_letter_queue_delivery_count` - The number of times a message can be delivered to a consumer before being moved to the dead letter queue.  A value of 0 indicates that the DLQ is not used. If the value isn't set, it will be using the value defined at the queue level.
	* `primary_consumer_group_display_name` - Name of the primary consumer group. If omitted, it will be named "Primary Consumer Group".
	* `primary_consumer_group_filter` - The filter used by the primary consumer group. The primary consumer group cannot have any filter hence this field will always be empty. An empty value means that all messages will be available in the primary consumer group.
	* `type` - The type of the capability
* `channel_consumption_limit` - The percentage of allocated queue resources that can be consumed by a single channel. For example, if a queue has a storage limit of 2Gb, and a single channel consumption limit is 0.1 (10%), that means data size of a single channel  can't exceed 200Mb. Consumption limit of 100% (default) means that a single channel can consume up-to all allocated queue's resources.
* `compartment_id` - The [OCID](https://docs.cloud.oracle.com/iaas/Content/General/Concepts/identifiers.htm) of the compartment containing the queue.
* `custom_encryption_key_id` - The [OCID](https://docs.cloud.oracle.com/iaas/Content/General/Concepts/identifiers.htm) of the custom encryption key to be used to encrypt messages content.
* `dead_letter_queue_delivery_count` - The number of times a message can be delivered to a consumer before being moved to the dead letter queue. A value of 0 indicates that the DLQ is not used.
* `defined_tags` - Defined tags for this resource. Each key is predefined and scoped to a namespace. Example: `{"foo-namespace.bar-key": "value"}`
* `display_name` - A user-friendly name for the queue. Does not have to be unique, and it's changeable. Avoid entering confidential information.
* `fifo_config` - FIFO-specific configuration selected at creation and immutable after creation. This field is only applicable when `queueType` is `FIFO`.
	* `deduplication_window_seconds` - The deduplication window for FIFO queues, in seconds. This setting is immutable after creation.
	* `is_content_based_dedup_enabled` - If TRUE, deduplication is derived from the message payload when a deduplication id is not provided. This setting is immutable after creation.
	* `max_inflight_per_channel` - The maximum number of in-flight messages per channel for a single-message receive. The only supported value is 1. GetMessages can return one ordered batch of up to limit messages from an idle channel, even when limit exceeds this setting. No further messages can be received from that channel until all messages from the batch have left the in-flight state, for example through deletion or visibility expiry.
* `freeform_tags` - Simple key-value pair that is applied without any predefined name, type or scope. Exists for cross-compatibility only. Example: `{"bar-key": "value"}`
* `id` - A unique identifier for the queue that is immutable on creation.
* `lifecycle_details` - Any additional details about the current state of the queue.
* `messages_endpoint` - The endpoint to use to consume or publish messages in the queue.
* `queue_type` - The queue type. Queue type is immutable after creation.
* `retention_in_seconds` - The retention period of the messages in the queue, in seconds.
* `state` - The current state of the queue.
* `system_tags` - Usage of system tag keys. These predefined keys are scoped to namespaces. Example: `{"orcl-cloud.free-tier-retained": "true"}`
* `time_created` - The time that the queue was created, expressed in [RFC 3339](https://tools.ietf.org/rfc/rfc3339) timestamp format.  Example: `2018-04-20T00:00:07.405Z`
* `time_updated` - The time that the queue was updated, expressed in [RFC 3339](https://tools.ietf.org/rfc/rfc3339) timestamp format.  Example: `2018-04-20T00:00:07.405Z`
* `timeout_in_seconds` - The default polling timeout of the messages in the queue, in seconds.
* `visibility_in_seconds` - The default visibility timeout of the messages consumed from the queue, in seconds.

## Timeouts

The `timeouts` block allows you to specify [timeouts](https://registry.terraform.io/providers/oracle/oci/latest/docs/guides/changing_timeouts) for certain operations:
* `create` - (Defaults to 20 minutes), when creating the Queue
* `update` - (Defaults to 20 minutes), when updating the Queue
* `delete` - (Defaults to 20 minutes), when destroying the Queue


## Import

Queues can be imported using the `id`, e.g.

```
$ terraform import oci_queue_queue.test_queue "id"
```
