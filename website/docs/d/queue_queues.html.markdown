---
subcategory: "Queue"
layout: "oci"
page_title: "Oracle Cloud Infrastructure: oci_queue_queues"
sidebar_current: "docs-oci-datasource-queue-queues"
description: |-
  Provides the list of Queues in Oracle Cloud Infrastructure Queue service
---

# Data Source: oci_queue_queues
This data source provides the list of Queues in Oracle Cloud Infrastructure Queue service.

Returns a list of queues.


## Example Usage

```hcl
data "oci_queue_queues" "test_queues" {

	#Optional
	compartment_id = var.compartment_id
	display_name = var.queue_display_name
	id = var.queue_id
	state = var.queue_state
}
```

## Argument Reference

The following arguments are supported:

* `compartment_id` - (Optional) The [OCID](https://docs.cloud.oracle.com/iaas/Content/General/Concepts/identifiers.htm) of the compartment in which to list resources.
* `display_name` - (Optional) A filter to return only resources that match the entire display name given.
* `id` - (Optional) The unique queue identifier.
* `state` - (Optional) A filter to return only resources their lifecycleState matches the given lifecycleState.


## Attributes Reference

The following attributes are exported:

* `queue_collection` - The list of queue_collection.

### Queue Reference

The following attributes are exported:

* `capabilities` - The list of capabilities enabled on the queue. FIFO queues do not support the CONSUMER_GROUPS capability.
	* `is_primary_consumer_group_enabled` - (Applicable when type=CONSUMER_GROUPS) Specifies if the primary consumer group should be automatically enabled after adding the capability.
	* `primary_consumer_group_dead_letter_queue_delivery_count` - (Applicable when type=CONSUMER_GROUPS) The number of times a message can be delivered to a consumer before being moved to the dead letter queue.  A value of 0 indicates that the DLQ is not used. If the value isn't set, it will be using the value defined at the queue level.
	* `primary_consumer_group_display_name` - (Applicable when type=CONSUMER_GROUPS) Name of the primary consumer group. If omitted, it will be named "Primary Consumer Group".
	* `primary_consumer_group_filter` - (Applicable when type=CONSUMER_GROUPS) The primary consumer group cannot have any filter hence this field will always be empty. An empty value means that all messages will be available in the primary consumer group.
	* `type` - The type of the capability. Could be CONSUMER_GROUPS and/or LARGE_MESSAGES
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
