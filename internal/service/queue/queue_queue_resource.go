// Copyright (c) 2017, 2024, Oracle and/or its affiliates. All rights reserved.
// Licensed under the Mozilla Public License v2.0

package queue

import (
	"context"
	"fmt"
	"log"
	"strings"
	"time"

	"github.com/hashicorp/terraform-plugin-testing/helper/resource"

	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/validation"

	oci_common "github.com/oracle/oci-go-sdk/v65/common"
	oci_queue "github.com/oracle/oci-go-sdk/v65/queue"

	"github.com/oracle/terraform-provider-oci/internal/client"
	"github.com/oracle/terraform-provider-oci/internal/tfresource"
)

func QueueQueueResource() *schema.Resource {
	return &schema.Resource{
		Importer: &schema.ResourceImporter{
			State: schema.ImportStatePassthrough,
		},
		Timeouts:      tfresource.DefaultTimeout,
		Create:        createQueueQueue,
		Read:          readQueueQueue,
		Update:        updateQueueQueue,
		Delete:        deleteQueueQueue,
		CustomizeDiff: queueQueueCustomizeDiff,
		Schema: map[string]*schema.Schema{
			// Required
			"compartment_id": {
				Type:     schema.TypeString,
				Required: true,
			},
			"display_name": {
				Type:     schema.TypeString,
				Required: true,
			},

			// Optional
			"capabilities": {
				Type:     schema.TypeList,
				Optional: true,
				Computed: true,
				Elem: &schema.Resource{
					Schema: map[string]*schema.Schema{
						// Required

						// Optional
						"is_primary_consumer_group_enabled": {
							Type:     schema.TypeBool,
							Optional: true,
							Computed: true,
						},
						"primary_consumer_group_dead_letter_queue_delivery_count": {
							Type:     schema.TypeInt,
							Optional: true,
							Computed: true,
						},
						"primary_consumer_group_display_name": {
							Type:     schema.TypeString,
							Optional: true,
							Computed: true,
						},
						"primary_consumer_group_filter": {
							Type:     schema.TypeString,
							Optional: true,
							Computed: true,
						},
						"type": {
							Type:             schema.TypeString,
							Optional:         true,
							Computed:         true,
							DiffSuppressFunc: tfresource.EqualIgnoreCaseSuppressDiff,
							ValidateFunc: validation.StringInSlice([]string{
								"CONSUMER_GROUPS",
								"LARGE_MESSAGES",
							}, true),
						},

						// Computed
					},
				},
			},
			"channel_consumption_limit": {
				Type:     schema.TypeInt,
				Optional: true,
				Computed: true,
			},
			"custom_encryption_key_id": {
				Type:     schema.TypeString,
				Optional: true,
				Computed: true,
			},
			"dead_letter_queue_delivery_count": {
				Type:     schema.TypeInt,
				Optional: true,
				Computed: true,
			},
			"defined_tags": {
				Type:             schema.TypeMap,
				Optional:         true,
				Computed:         true,
				DiffSuppressFunc: tfresource.DefinedTagsDiffSuppressFunction,
				Elem:             schema.TypeString,
			},
			"fifo_config": {
				Type:     schema.TypeList,
				Optional: true,
				Computed: true,
				ForceNew: true,
				MaxItems: 1,
				MinItems: 1,
				Elem: &schema.Resource{
					Schema: map[string]*schema.Schema{
						"deduplication_window_seconds": {
							Type:         schema.TypeInt,
							Optional:     true,
							Computed:     true,
							ForceNew:     true,
							ValidateFunc: validation.IntBetween(60, 86400),
						},
						"is_content_based_dedup_enabled": {
							Type:         schema.TypeString,
							Optional:     true,
							Computed:     true,
							ForceNew:     true,
							ValidateFunc: validation.StringInSlice(oci_queue.GetFifoQueueConfigIsContentBasedDedupEnabledEnumStringValues(), false),
						},
						"max_inflight_per_channel": {
							Type:         schema.TypeInt,
							Optional:     true,
							Computed:     true,
							ForceNew:     true,
							ValidateFunc: validation.IntInSlice([]int{1}),
						},
					},
				},
			},
			"freeform_tags": {
				Type:     schema.TypeMap,
				Optional: true,
				Computed: true,
				Elem:     schema.TypeString,
			},
			"queue_type": {
				Type:         schema.TypeString,
				Optional:     true,
				Computed:     true,
				ForceNew:     true,
				ValidateFunc: validation.StringInSlice(oci_queue.GetQueueTypeEnumStringValues(), false),
			},
			"retention_in_seconds": {
				Type:     schema.TypeInt,
				Optional: true,
				Computed: true,
				ForceNew: true,
			},
			"timeout_in_seconds": {
				Type:     schema.TypeInt,
				Optional: true,
				Computed: true,
			},
			"visibility_in_seconds": {
				Type:     schema.TypeInt,
				Optional: true,
				Computed: true,
			},
			"purge_trigger": {
				Type:     schema.TypeInt,
				Optional: true,
			},
			// purge_type is an optional value that can be one of [NORMAL, DLQ, BOTH], default: normal
			"purge_type": {
				Type:     schema.TypeString,
				Optional: true,
			},

			// Computed
			"lifecycle_details": {
				Type:     schema.TypeString,
				Computed: true,
			},
			"messages_endpoint": {
				Type:     schema.TypeString,
				Computed: true,
			},
			"state": {
				Type:     schema.TypeString,
				Computed: true,
			},
			"system_tags": {
				Type:     schema.TypeMap,
				Computed: true,
				Elem:     schema.TypeString,
			},
			"time_created": {
				Type:     schema.TypeString,
				Computed: true,
			},
			"time_updated": {
				Type:     schema.TypeString,
				Computed: true,
			},
		},
	}
}

func queueQueueCustomizeDiff(_ context.Context, d *schema.ResourceDiff, _ interface{}) error {
	config := d.GetRawConfig()
	if config.IsNull() || !config.IsKnown() {
		return nil
	}
	if d.Id() != "" {
		// Older state has no FIFO attributes. An omitted computed field
		// becoming known after refresh must not replace an existing queue.
		for _, name := range []string{"queue_type", "fifo_config"} {
			if config.GetAttr(name).IsNull() && !d.NewValueKnown(name) {
				if err := d.Clear(name); err != nil {
					return err
				}
			}
		}
	}
	configuredType := config.GetAttr("queue_type")
	if !configuredType.IsKnown() {
		return nil
	}

	queueType := string(oci_queue.QueueTypeStandard)
	if !configuredType.IsNull() {
		queueType = configuredType.AsString()
	} else if d.Id() != "" {
		// Omission preserves a refreshed queue's existing type. A new queue,
		// including the second diff for replacement, defaults to STANDARD.
		if !d.NewValueKnown("queue_type") {
			return nil
		}
		value, ok := d.GetOk("queue_type")
		if !ok {
			return nil
		}
		queueType = value.(string)
	}

	// Use configured blocks rather than Optional+Computed values inherited
	// from the old queue, which may still be present during replacement.
	if queueType == string(oci_queue.QueueTypeStandard) {
		fifoConfig := config.GetAttr("fifo_config")
		if fifoConfig.IsKnown() && !fifoConfig.IsNull() && fifoConfig.LengthInt() > 0 {
			return fmt.Errorf("fifo_config requires queue_type to be FIFO; set queue_type = \"FIFO\" or remove fifo_config")
		}
	}
	if queueType == string(oci_queue.QueueTypeFifo) {
		capabilities := config.GetAttr("capabilities")
		if capabilities.IsNull() || !capabilities.IsKnown() {
			return nil
		}
		for it := capabilities.ElementIterator(); it.Next(); {
			_, capability := it.Element()
			if capability.IsNull() || !capability.IsKnown() {
				continue
			}
			capabilityType := capability.GetAttr("type")
			if capabilityType.IsKnown() && !capabilityType.IsNull() && strings.EqualFold(capabilityType.AsString(), "CONSUMER_GROUPS") {
				return fmt.Errorf("capabilities cannot include CONSUMER_GROUPS for a FIFO queue")
			}
		}
	}
	return nil
}

func createQueueQueue(d *schema.ResourceData, m interface{}) error {
	sync := &QueueQueueResourceCrud{}
	sync.D = d
	sync.Client = m.(*client.OracleClients).QueueAdminClient()

	if e := tfresource.CreateResource(d, sync); e != nil {
		return e
	}

	// Purging the queue immediately after creating is optional and is done if purge_trigger is set
	// Call purge_queue if "purge_trigger" exists
	if _, ok := sync.D.GetOk("purge_trigger"); ok {
		err := sync.PurgeQueue()
		if err != nil {
			return err
		}
	}

	return nil
}

func readQueueQueue(d *schema.ResourceData, m interface{}) error {
	sync := &QueueQueueResourceCrud{}
	sync.D = d
	sync.Client = m.(*client.OracleClients).QueueAdminClient()

	return tfresource.ReadResource(sync)
}

func updateQueueQueue(d *schema.ResourceData, m interface{}) error {
	sync := &QueueQueueResourceCrud{}
	sync.D = d
	sync.Client = m.(*client.OracleClients).QueueAdminClient()

	// Check if purge_trigger has a change and call purge_queue if the new value is greater than old value
	if _, ok := sync.D.GetOk("purge_trigger"); ok && sync.D.HasChange("purge_trigger") {
		oldRaw, newRaw := sync.D.GetChange("purge_trigger")
		oldValue := oldRaw.(int)
		newValue := newRaw.(int)
		if newValue > oldValue {
			err := sync.PurgeQueue()
			if err != nil {
				return err
			}
		} else {
			// Set the value back to the old value in Terraform state
			sync.D.Set("purge_trigger", oldRaw)
			return fmt.Errorf("new value of purge_trigger should be greater than the old value to trigger purge")
		}
	}

	if err := tfresource.UpdateResource(d, sync); err != nil {
		return err
	}

	return nil
}

func deleteQueueQueue(d *schema.ResourceData, m interface{}) error {
	sync := &QueueQueueResourceCrud{}
	sync.D = d
	sync.Client = m.(*client.OracleClients).QueueAdminClient()
	sync.DisableNotFoundRetries = true

	return tfresource.DeleteResource(d, sync)
}

type QueueQueueResourceCrud struct {
	tfresource.BaseCrud
	Client                 *oci_queue.QueueAdminClient
	Res                    *oci_queue.Queue
	DisableNotFoundRetries bool
}

func (s *QueueQueueResourceCrud) ID() string {
	return *s.Res.Id
}

func (s *QueueQueueResourceCrud) CreatedPending() []string {
	return []string{
		string(oci_queue.QueueLifecycleStateCreating),
	}
}

func (s *QueueQueueResourceCrud) CreatedTarget() []string {
	return []string{
		string(oci_queue.QueueLifecycleStateActive),
	}
}

func (s *QueueQueueResourceCrud) DeletedPending() []string {
	return []string{
		string(oci_queue.QueueLifecycleStateDeleting),
	}
}

func (s *QueueQueueResourceCrud) DeletedTarget() []string {
	return []string{
		string(oci_queue.QueueLifecycleStateDeleted),
	}
}

func (s *QueueQueueResourceCrud) Create() error {
	request := oci_queue.CreateQueueRequest{}

	if capabilities, ok := s.D.GetOkExists("capabilities"); ok {
		interfaces := capabilities.([]interface{})
		tmp := make([]oci_queue.CapabilityDetails, len(interfaces))
		for i := range interfaces {
			stateDataIndex := i
			fieldKeyFormat := fmt.Sprintf("%s.%d.%%s", "capabilities", stateDataIndex)
			converted, err := s.mapToCapabilityDetails(fieldKeyFormat)
			if err != nil {
				return err
			}
			tmp[i] = converted
		}
		if len(tmp) != 0 {
			request.Capabilities = tmp
		}
	}

	if channelConsumptionLimit, ok := s.D.GetOkExists("channel_consumption_limit"); ok {
		tmp := channelConsumptionLimit.(int)
		request.ChannelConsumptionLimit = &tmp
	}

	if compartmentId, ok := s.D.GetOkExists("compartment_id"); ok {
		tmp := compartmentId.(string)
		request.CompartmentId = &tmp
	}

	if customEncryptionKeyId, ok := s.D.GetOkExists("custom_encryption_key_id"); ok {
		tmp := customEncryptionKeyId.(string)
		request.CustomEncryptionKeyId = &tmp
	}

	if deadLetterQueueDeliveryCount, ok := s.D.GetOkExists("dead_letter_queue_delivery_count"); ok {
		tmp := deadLetterQueueDeliveryCount.(int)
		request.DeadLetterQueueDeliveryCount = &tmp
	}

	if definedTags, ok := s.D.GetOkExists("defined_tags"); ok {
		convertedDefinedTags, err := tfresource.MapToDefinedTags(definedTags.(map[string]interface{}))
		if err != nil {
			return err
		}
		request.DefinedTags = convertedDefinedTags
	}

	if displayName, ok := s.D.GetOkExists("display_name"); ok {
		tmp := displayName.(string)
		request.DisplayName = &tmp
	}

	if fifoConfig, ok := s.D.GetOkExists("fifo_config"); ok {
		if tmpList := fifoConfig.([]interface{}); len(tmpList) > 0 {
			fieldKeyFormat := fmt.Sprintf("%s.%d.%%s", "fifo_config", 0)
			tmp, err := s.mapToFifoQueueConfig(fieldKeyFormat)
			if err != nil {
				return err
			}
			request.FifoConfig = &tmp
		}
	}

	if freeformTags, ok := s.D.GetOkExists("freeform_tags"); ok {
		request.FreeformTags = tfresource.ObjectMapToStringMap(freeformTags.(map[string]interface{}))
	}

	if queueType, ok := s.D.GetOkExists("queue_type"); ok {
		request.QueueType = oci_queue.QueueTypeEnum(queueType.(string))
	}

	if retentionInSeconds, ok := s.D.GetOkExists("retention_in_seconds"); ok {
		tmp := retentionInSeconds.(int)
		request.RetentionInSeconds = &tmp
	}

	if timeoutInSeconds, ok := s.D.GetOkExists("timeout_in_seconds"); ok {
		tmp := timeoutInSeconds.(int)
		request.TimeoutInSeconds = &tmp
	}

	if visibilityInSeconds, ok := s.D.GetOkExists("visibility_in_seconds"); ok {
		tmp := visibilityInSeconds.(int)
		request.VisibilityInSeconds = &tmp
	}

	request.RequestMetadata.RetryPolicy = tfresource.GetRetryPolicy(s.DisableNotFoundRetries, "queue")

	response, err := s.Client.CreateQueue(context.Background(), request)
	if err != nil {
		return err
	}

	workId := response.OpcWorkRequestId
	workRequestResponse := oci_queue.GetWorkRequestResponse{}
	workRequestResponse, err = s.Client.GetWorkRequest(context.Background(),
		oci_queue.GetWorkRequestRequest{
			WorkRequestId: workId,
			RequestMetadata: oci_common.RequestMetadata{
				RetryPolicy: tfresource.GetRetryPolicy(s.DisableNotFoundRetries, "queue"),
			},
		})
	if err == nil {
		// The work request response contains an array of objects
		for _, res := range workRequestResponse.Resources {
			if res.EntityType != nil && strings.Contains(strings.ToLower(*res.EntityType), "queue") && res.Identifier != nil {
				s.D.SetId(*res.Identifier)
				break
			}
		}
	}
	return s.getQueueFromWorkRequest(workId, tfresource.GetRetryPolicy(s.DisableNotFoundRetries, "queue"), oci_queue.ActionTypeCreated, s.D.Timeout(schema.TimeoutCreate))
}

func (s *QueueQueueResourceCrud) getQueueFromWorkRequest(workId *string, retryPolicy *oci_common.RetryPolicy,
	actionTypeEnum oci_queue.ActionTypeEnum, timeout time.Duration) error {

	// Wait until it finishes
	queueId, err := queueWaitForWorkRequest(workId, "queue",
		actionTypeEnum, timeout, s.DisableNotFoundRetries, s.Client)

	if err != nil {
		return err
	}
	s.D.SetId(*queueId)

	return s.Get()
}

func queueWorkRequestShouldRetryFunc(timeout time.Duration) func(response oci_common.OCIOperationResponse) bool {
	startTime := time.Now()
	stopTime := startTime.Add(timeout)
	return func(response oci_common.OCIOperationResponse) bool {

		// Stop after timeout has elapsed
		if time.Now().After(stopTime) {
			return false
		}

		// Make sure we stop on default rules
		if tfresource.ShouldRetry(response, false, "queue", startTime) {
			return true
		}

		// Only stop if the time Finished is set
		if workRequestResponse, ok := response.Response.(oci_queue.GetWorkRequestResponse); ok {
			return workRequestResponse.TimeFinished == nil
		}
		return false
	}
}

func queueWaitForWorkRequest(wId *string, entityType string, action oci_queue.ActionTypeEnum,
	timeout time.Duration, disableFoundRetries bool, client *oci_queue.QueueAdminClient) (*string, error) {
	retryPolicy := tfresource.GetRetryPolicy(disableFoundRetries, "queue")
	retryPolicy.ShouldRetryOperation = queueWorkRequestShouldRetryFunc(timeout)

	response := oci_queue.GetWorkRequestResponse{}
	stateConf := &resource.StateChangeConf{
		Pending: []string{
			string(oci_queue.OperationStatusAccepted),
			string(oci_queue.OperationStatusInProgress),
			string(oci_queue.OperationStatusCanceling),
		},
		Target: []string{
			string(oci_queue.OperationStatusFailed),
			string(oci_queue.OperationStatusSucceeded),
			string(oci_queue.OperationStatusCanceled),
		},
		Refresh: func() (interface{}, string, error) {
			var err error
			response, err = client.GetWorkRequest(context.Background(),
				oci_queue.GetWorkRequestRequest{
					WorkRequestId: wId,
					RequestMetadata: oci_common.RequestMetadata{
						RetryPolicy: retryPolicy,
					},
				})
			wr := &response.WorkRequest
			return wr, string(wr.Status), err
		},
		Timeout: timeout,
	}
	if _, e := stateConf.WaitForState(); e != nil {
		return nil, e
	}

	var identifier *string
	// The work request response contains an array of objects that finished the operation
	for _, res := range response.Resources {
		if strings.Contains(strings.ToLower(*res.EntityType), entityType) {
			if res.ActionType == action {
				identifier = res.Identifier
				break
			}
		}
	}

	// The workrequest may have failed, check for errors if identifier is not found or work failed or got cancelled
	if identifier == nil || response.Status == oci_queue.OperationStatusFailed || response.Status == oci_queue.OperationStatusCanceled {
		return nil, getErrorFromQueueQueueWorkRequest(client, wId, retryPolicy, entityType, action)
	}

	return identifier, nil
}

func getErrorFromQueueQueueWorkRequest(client *oci_queue.QueueAdminClient, workId *string, retryPolicy *oci_common.RetryPolicy, entityType string, action oci_queue.ActionTypeEnum) error {
	response, err := client.ListWorkRequestErrors(context.Background(),
		oci_queue.ListWorkRequestErrorsRequest{
			WorkRequestId: workId,
			RequestMetadata: oci_common.RequestMetadata{
				RetryPolicy: retryPolicy,
			},
		})
	if err != nil {
		return err
	}

	allErrs := make([]string, 0)
	for _, wrkErr := range response.Items {
		allErrs = append(allErrs, *wrkErr.Message)
	}
	errorMessage := strings.Join(allErrs, "\n")

	workRequestErr := fmt.Errorf("work request did not succeed, workId: %s, entity: %s, action: %s. Message: %s", *workId, entityType, action, errorMessage)

	return workRequestErr
}

func (s *QueueQueueResourceCrud) Get() error {
	request := oci_queue.GetQueueRequest{}

	tmp := s.D.Id()
	request.QueueId = &tmp

	request.RequestMetadata.RetryPolicy = tfresource.GetRetryPolicy(s.DisableNotFoundRetries, "queue")

	response, err := s.Client.GetQueue(context.Background(), request)
	if err != nil {
		return err
	}

	s.Res = &response.Queue
	return nil
}

func (s *QueueQueueResourceCrud) Update() error {
	if compartment, ok := s.D.GetOkExists("compartment_id"); ok && s.D.HasChange("compartment_id") {
		oldRaw, newRaw := s.D.GetChange("compartment_id")
		if newRaw != "" && oldRaw != "" {
			err := s.updateCompartment(compartment)
			if err != nil {
				return err
			}
		}
	}
	request := oci_queue.UpdateQueueRequest{}

	if capabilities, ok := s.D.GetOkExists("capabilities"); ok {
		interfaces := capabilities.([]interface{})
		tmp := make([]oci_queue.CapabilityDetails, len(interfaces))
		for i := range interfaces {
			stateDataIndex := i
			fieldKeyFormat := fmt.Sprintf("%s.%d.%%s", "capabilities", stateDataIndex)
			converted, err := s.mapToCapabilityDetails(fieldKeyFormat)
			if err != nil {
				return err
			}
			tmp[i] = converted
		}
		if len(tmp) != 0 || s.D.HasChange("capabilities") {
			request.Capabilities = tmp
		}
	}

	if channelConsumptionLimit, ok := s.D.GetOkExists("channel_consumption_limit"); ok {
		tmp := channelConsumptionLimit.(int)
		request.ChannelConsumptionLimit = &tmp
	}

	if customEncryptionKeyId, ok := s.D.GetOkExists("custom_encryption_key_id"); ok {
		tmp := customEncryptionKeyId.(string)
		request.CustomEncryptionKeyId = &tmp
	}

	if deadLetterQueueDeliveryCount, ok := s.D.GetOkExists("dead_letter_queue_delivery_count"); ok {
		tmp := deadLetterQueueDeliveryCount.(int)
		request.DeadLetterQueueDeliveryCount = &tmp
	}

	if definedTags, ok := s.D.GetOkExists("defined_tags"); ok {
		convertedDefinedTags, err := tfresource.MapToDefinedTags(definedTags.(map[string]interface{}))
		if err != nil {
			return err
		}
		request.DefinedTags = convertedDefinedTags
	}

	if displayName, ok := s.D.GetOkExists("display_name"); ok {
		tmp := displayName.(string)
		request.DisplayName = &tmp
	}

	if fifoConfig, ok := s.D.GetOkExists("fifo_config"); ok {
		if tmpList := fifoConfig.([]interface{}); len(tmpList) > 0 {
			fieldKeyFormat := fmt.Sprintf("%s.%d.%%s", "fifo_config", 0)
			tmp, err := s.mapToFifoQueueConfig(fieldKeyFormat)
			if err != nil {
				return err
			}
			request.FifoConfig = &tmp
		}
	}

	if freeformTags, ok := s.D.GetOkExists("freeform_tags"); ok {
		request.FreeformTags = tfresource.ObjectMapToStringMap(freeformTags.(map[string]interface{}))
	}

	tmp := s.D.Id()
	request.QueueId = &tmp

	if queueType, ok := s.D.GetOkExists("queue_type"); ok {
		request.QueueType = oci_queue.QueueTypeEnum(queueType.(string))
	}

	if timeoutInSeconds, ok := s.D.GetOkExists("timeout_in_seconds"); ok {
		tmp := timeoutInSeconds.(int)
		request.TimeoutInSeconds = &tmp
	}

	if visibilityInSeconds, ok := s.D.GetOkExists("visibility_in_seconds"); ok {
		tmp := visibilityInSeconds.(int)
		request.VisibilityInSeconds = &tmp
	}

	request.RequestMetadata.RetryPolicy = tfresource.GetRetryPolicy(s.DisableNotFoundRetries, "queue")

	response, err := s.Client.UpdateQueue(context.Background(), request)
	if err != nil {
		return err
	}

	workId := response.OpcWorkRequestId
	return s.getQueueFromWorkRequest(workId, tfresource.GetRetryPolicy(s.DisableNotFoundRetries, "queue"), oci_queue.ActionTypeUpdated, s.D.Timeout(schema.TimeoutUpdate))
}

func (s *QueueQueueResourceCrud) Delete() error {
	request := oci_queue.DeleteQueueRequest{}

	tmp := s.D.Id()
	request.QueueId = &tmp

	request.RequestMetadata.RetryPolicy = tfresource.GetRetryPolicy(s.DisableNotFoundRetries, "queue")

	response, err := s.Client.DeleteQueue(context.Background(), request)
	if err != nil {
		return err
	}

	workId := response.OpcWorkRequestId
	// Wait until it finishes
	_, delWorkRequestErr := queueWaitForWorkRequest(workId, "queue",
		oci_queue.ActionTypeDeleted, s.D.Timeout(schema.TimeoutDelete), s.DisableNotFoundRetries, s.Client)
	return delWorkRequestErr
}

func (s *QueueQueueResourceCrud) SetData() error {
	capabilities := []interface{}{}
	for _, item := range s.Res.Capabilities {
		capabilities = append(capabilities, CapabilityDetailsToMap(item))
	}
	s.D.Set("capabilities", capabilities)

	if s.Res.ChannelConsumptionLimit != nil {
		s.D.Set("channel_consumption_limit", *s.Res.ChannelConsumptionLimit)
	}

	if s.Res.CompartmentId != nil {
		s.D.Set("compartment_id", *s.Res.CompartmentId)
	}

	if s.Res.CustomEncryptionKeyId != nil {
		s.D.Set("custom_encryption_key_id", *s.Res.CustomEncryptionKeyId)
	}

	if s.Res.DeadLetterQueueDeliveryCount != nil {
		s.D.Set("dead_letter_queue_delivery_count", *s.Res.DeadLetterQueueDeliveryCount)
	}

	if s.Res.DefinedTags != nil {
		s.D.Set("defined_tags", tfresource.DefinedTagsToMap(s.Res.DefinedTags))
	}

	if s.Res.DisplayName != nil {
		s.D.Set("display_name", *s.Res.DisplayName)
	}

	if s.Res.FifoConfig != nil {
		s.D.Set("fifo_config", []interface{}{FifoQueueConfigToMap(s.Res.FifoConfig)})
	} else {
		s.D.Set("fifo_config", nil)
	}

	s.D.Set("freeform_tags", s.Res.FreeformTags)

	if s.Res.LifecycleDetails != nil {
		s.D.Set("lifecycle_details", *s.Res.LifecycleDetails)
	}

	if s.Res.MessagesEndpoint != nil {
		s.D.Set("messages_endpoint", *s.Res.MessagesEndpoint)
	}

	s.D.Set("queue_type", s.Res.QueueType)

	if s.Res.RetentionInSeconds != nil {
		s.D.Set("retention_in_seconds", *s.Res.RetentionInSeconds)
	}

	s.D.Set("state", s.Res.LifecycleState)

	if s.Res.SystemTags != nil {
		s.D.Set("system_tags", tfresource.SystemTagsToMap(s.Res.SystemTags))
	}

	if s.Res.TimeCreated != nil {
		s.D.Set("time_created", s.Res.TimeCreated.String())
	}

	if s.Res.TimeUpdated != nil {
		s.D.Set("time_updated", s.Res.TimeUpdated.String())
	}

	if s.Res.TimeoutInSeconds != nil {
		s.D.Set("timeout_in_seconds", *s.Res.TimeoutInSeconds)
	}

	if s.Res.VisibilityInSeconds != nil {
		s.D.Set("visibility_in_seconds", *s.Res.VisibilityInSeconds)
	}

	return nil
}

func (s *QueueQueueResourceCrud) PurgeQueue() error {
	request := oci_queue.PurgeQueueRequest{}

	//This is an auto generated code for channelIds, may not be used since we wont be passing channel IDs in tests
	if channelIds, ok := s.D.GetOkExists("channel_ids"); ok {
		interfaces := channelIds.([]interface{})
		tmp := make([]string, len(interfaces))
		for i := range interfaces {
			if interfaces[i] != nil {
				tmp[i] = interfaces[i].(string)
			}
		}
		if len(tmp) != 0 || s.D.HasChange("channel_ids") {
			request.ChannelIds = tmp
		}
	}

	if consumerGroupId, ok := s.D.GetOkExists("consumer_group_id"); ok {
		tmp := consumerGroupId.(string)
		request.ConsumerGroupId = &tmp
	}

	if purgeType, ok := s.D.GetOkExists("purge_type"); ok {
		request.PurgeType, _ = oci_queue.GetMappingPurgeQueueDetailsPurgeTypeEnum(purgeType.(string))
	}

	// Check if "purge_type" exists in the state and set its value in the request, set default NORMAL
	if purgeType, ok := s.D.GetOk("purge_type"); ok {
		request.PurgeType, _ = oci_queue.GetMappingPurgeQueueDetailsPurgeTypeEnum(purgeType.(string))
	} else {
		request.PurgeType, _ = oci_queue.GetMappingPurgeQueueDetailsPurgeTypeEnum("NORMAL")
	}

	idTmp := s.D.Id()
	request.QueueId = &idTmp

	request.RequestMetadata.RetryPolicy = tfresource.GetRetryPolicy(s.DisableNotFoundRetries, "queue")

	response, err := s.Client.PurgeQueue(context.Background(), request)
	if err != nil {
		return err
	}

	if waitErr := tfresource.WaitForUpdatedState(s.D, s); waitErr != nil {
		return waitErr
	}

	workId := response.OpcWorkRequestId
	return s.getQueueFromWorkRequest(workId, tfresource.GetRetryPolicy(s.DisableNotFoundRetries, "queue"), oci_queue.ActionTypeUpdated, s.D.Timeout(schema.TimeoutUpdate))
}

func (s *QueueQueueResourceCrud) mapToCapabilityDetails(fieldKeyFormat string) (oci_queue.CapabilityDetails, error) {
	var baseObject oci_queue.CapabilityDetails
	//discriminator
	typeRaw, ok := s.D.GetOkExists(fmt.Sprintf(fieldKeyFormat, "type"))
	var type_ string
	if ok {
		type_ = typeRaw.(string)
	} else {
		type_ = "" // default value
	}
	switch strings.ToLower(type_) {
	case strings.ToLower("CONSUMER_GROUPS"):
		details := oci_queue.ConsumerGroupsCapabilityDetails{}
		if isPrimaryConsumerGroupEnabled, ok := s.D.GetOkExists(fmt.Sprintf(fieldKeyFormat, "is_primary_consumer_group_enabled")); ok {
			tmp := isPrimaryConsumerGroupEnabled.(bool)
			details.IsPrimaryConsumerGroupEnabled = &tmp
		}
		if primaryConsumerGroupDeadLetterQueueDeliveryCount, ok := s.D.GetOkExists(fmt.Sprintf(fieldKeyFormat, "primary_consumer_group_dead_letter_queue_delivery_count")); ok {
			tmp := primaryConsumerGroupDeadLetterQueueDeliveryCount.(int)
			details.PrimaryConsumerGroupDeadLetterQueueDeliveryCount = &tmp
		}
		if primaryConsumerGroupDisplayName, ok := s.D.GetOkExists(fmt.Sprintf(fieldKeyFormat, "primary_consumer_group_display_name")); ok {
			tmp := primaryConsumerGroupDisplayName.(string)
			details.PrimaryConsumerGroupDisplayName = &tmp
		}
		if primaryConsumerGroupFilter, ok := s.D.GetOkExists(fmt.Sprintf(fieldKeyFormat, "primary_consumer_group_filter")); ok {
			tmp := primaryConsumerGroupFilter.(string)
			details.PrimaryConsumerGroupFilter = &tmp
		}
		baseObject = details
	case strings.ToLower("LARGE_MESSAGES"):
		details := oci_queue.LargeMessagesCapabilityDetails{}
		baseObject = details
	default:
		return nil, fmt.Errorf("unknown type '%v' was specified", type_)
	}
	return baseObject, nil
}

func CapabilityDetailsToMap(obj oci_queue.CapabilityDetails) map[string]interface{} {
	result := map[string]interface{}{}
	switch v := (obj).(type) {
	case oci_queue.ConsumerGroupsCapabilityDetails:
		result["type"] = "CONSUMER_GROUPS"

		if v.IsPrimaryConsumerGroupEnabled != nil {
			result["is_primary_consumer_group_enabled"] = bool(*v.IsPrimaryConsumerGroupEnabled)
		}

		if v.PrimaryConsumerGroupDeadLetterQueueDeliveryCount != nil {
			result["primary_consumer_group_dead_letter_queue_delivery_count"] = int(*v.PrimaryConsumerGroupDeadLetterQueueDeliveryCount)
		}

		if v.PrimaryConsumerGroupDisplayName != nil {
			result["primary_consumer_group_display_name"] = string(*v.PrimaryConsumerGroupDisplayName)
		}

		if v.PrimaryConsumerGroupFilter != nil {
			result["primary_consumer_group_filter"] = string(*v.PrimaryConsumerGroupFilter)
		}
	case oci_queue.LargeMessagesCapabilityDetails:
		result["type"] = "LARGE_MESSAGES"
	default:
		log.Printf("[WARN] Received 'type' of unknown type %v", obj)
		return nil
	}

	return result
}

func (s *QueueQueueResourceCrud) mapToFifoQueueConfig(fieldKeyFormat string) (oci_queue.FifoQueueConfig, error) {
	result := oci_queue.FifoQueueConfig{}

	if deduplicationWindowSeconds, ok := s.D.GetOkExists(fmt.Sprintf(fieldKeyFormat, "deduplication_window_seconds")); ok {
		tmp := deduplicationWindowSeconds.(int)
		result.DeduplicationWindowSeconds = &tmp
	}

	if isContentBasedDedupEnabled, ok := s.D.GetOkExists(fmt.Sprintf(fieldKeyFormat, "is_content_based_dedup_enabled")); ok {
		result.IsContentBasedDedupEnabled = oci_queue.FifoQueueConfigIsContentBasedDedupEnabledEnum(isContentBasedDedupEnabled.(string))
	}

	if maxInflightPerChannel, ok := s.D.GetOkExists(fmt.Sprintf(fieldKeyFormat, "max_inflight_per_channel")); ok {
		tmp := maxInflightPerChannel.(int)
		result.MaxInflightPerChannel = &tmp
	}

	return result, nil
}

func FifoQueueConfigToMap(obj *oci_queue.FifoQueueConfig) map[string]interface{} {
	result := map[string]interface{}{}

	if obj.DeduplicationWindowSeconds != nil {
		result["deduplication_window_seconds"] = int(*obj.DeduplicationWindowSeconds)
	}

	result["is_content_based_dedup_enabled"] = string(obj.IsContentBasedDedupEnabled)

	if obj.MaxInflightPerChannel != nil {
		result["max_inflight_per_channel"] = int(*obj.MaxInflightPerChannel)
	}

	return result
}

func QueueSummaryToMap(obj oci_queue.QueueSummary) map[string]interface{} {
	result := map[string]interface{}{}

	result["capabilities"] = obj.Capabilities

	if obj.CompartmentId != nil {
		result["compartment_id"] = string(*obj.CompartmentId)
	}

	if obj.DefinedTags != nil {
		result["defined_tags"] = tfresource.DefinedTagsToMap(obj.DefinedTags)
	}

	if obj.DisplayName != nil {
		result["display_name"] = string(*obj.DisplayName)
	}

	if obj.FifoConfig != nil {
		result["fifo_config"] = []interface{}{FifoQueueConfigToMap(obj.FifoConfig)}
	}

	result["freeform_tags"] = obj.FreeformTags

	if obj.Id != nil {
		result["id"] = string(*obj.Id)
	}

	if obj.LifecycleDetails != nil {
		result["lifecycle_details"] = string(*obj.LifecycleDetails)
	}

	if obj.MessagesEndpoint != nil {
		result["messages_endpoint"] = string(*obj.MessagesEndpoint)
	}

	result["queue_type"] = string(obj.QueueType)

	result["state"] = string(obj.LifecycleState)

	if obj.SystemTags != nil {
		result["system_tags"] = tfresource.SystemTagsToMap(obj.SystemTags)
	}

	if obj.TimeCreated != nil {
		result["time_created"] = obj.TimeCreated.String()
	}

	if obj.TimeUpdated != nil {
		result["time_updated"] = obj.TimeUpdated.String()
	}

	return result
}

func (s *QueueQueueResourceCrud) updateCompartment(compartment interface{}) error {
	changeCompartmentRequest := oci_queue.ChangeQueueCompartmentRequest{}

	compartmentTmp := compartment.(string)
	changeCompartmentRequest.CompartmentId = &compartmentTmp

	idTmp := s.D.Id()
	changeCompartmentRequest.QueueId = &idTmp

	changeCompartmentRequest.RequestMetadata.RetryPolicy = tfresource.GetRetryPolicy(s.DisableNotFoundRetries, "queue")

	response, err := s.Client.ChangeQueueCompartment(context.Background(), changeCompartmentRequest)
	if err != nil {
		return err
	}

	workId := response.OpcWorkRequestId
	return s.getQueueFromWorkRequest(workId, tfresource.GetRetryPolicy(s.DisableNotFoundRetries, "queue"), oci_queue.ActionTypeUpdated, s.D.Timeout(schema.TimeoutUpdate))
}
