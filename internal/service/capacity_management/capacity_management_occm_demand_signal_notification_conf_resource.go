// Copyright (c) 2017, 2024, Oracle and/or its affiliates. All rights reserved.
// Licensed under the Mozilla Public License v2.0

package capacity_management

import (
	"context"

	"github.com/hashicorp/terraform-plugin-sdk/v2/diag"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	oci_capacity_management "github.com/oracle/oci-go-sdk/v65/capacitymanagement"

	"github.com/oracle/terraform-provider-oci/internal/client"
	"github.com/oracle/terraform-provider-oci/internal/tfresource"
)

func CapacityManagementOccmDemandSignalNotificationConfResource() *schema.Resource {
	return &schema.Resource{
		Importer: &schema.ResourceImporter{
			State: schema.ImportStatePassthrough,
		},
		Timeouts:      tfresource.DefaultTimeout,
		CreateContext: createCapacityManagementOccmDemandSignalNotificationConfWithContext,
		ReadContext:   readCapacityManagementOccmDemandSignalNotificationConfWithContext,
		UpdateContext: updateCapacityManagementOccmDemandSignalNotificationConfWithContext,
		DeleteContext: deleteCapacityManagementOccmDemandSignalNotificationConfWithContext,
		Schema: map[string]*schema.Schema{
			// Required
			"compartment_id": {
				Type:     schema.TypeString,
				Required: true,
				ForceNew: true,
			},
			"notification_type": {
				Type:     schema.TypeString,
				Required: true,
			},
			"region": {
				Type:     schema.TypeString,
				Required: true,
			},
			"topic_compartment_id": {
				Type:     schema.TypeString,
				Required: true,
			},
			"topic_id": {
				Type:     schema.TypeString,
				Required: true,
			},
			// Optional
			"defined_tags": {
				Type:             schema.TypeMap,
				Optional:         true,
				Computed:         true,
				DiffSuppressFunc: tfresource.DefinedTagsDiffSuppressFunction,
				Elem:             schema.TypeString,
			},
			"freeform_tags": {
				Type:     schema.TypeMap,
				Optional: true,
				Computed: true,
				Elem:     schema.TypeString,
			},
			// Computed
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
			"validation_status": {
				Type:     schema.TypeString,
				Computed: true,
			},
			"warning": {
				Type:     schema.TypeString,
				Computed: true,
			},
		},
	}
}

func createCapacityManagementOccmDemandSignalNotificationConfWithContext(ctx context.Context, d *schema.ResourceData, m interface{}) diag.Diagnostics {
	sync := &CapacityManagementOccmDemandSignalNotificationConfResourceCrud{}
	sync.D = d
	sync.Client = m.(*client.OracleClients).DemandSignalClient()

	return tfresource.HandleDiagError(m, tfresource.CreateResourceWithContext(ctx, d, sync))
}

func readCapacityManagementOccmDemandSignalNotificationConfWithContext(ctx context.Context, d *schema.ResourceData, m interface{}) diag.Diagnostics {
	sync := &CapacityManagementOccmDemandSignalNotificationConfResourceCrud{}
	sync.D = d
	sync.Client = m.(*client.OracleClients).DemandSignalClient()

	return tfresource.HandleDiagError(m, tfresource.ReadResourceWithContext(ctx, sync))
}

func updateCapacityManagementOccmDemandSignalNotificationConfWithContext(ctx context.Context, d *schema.ResourceData, m interface{}) diag.Diagnostics {
	sync := &CapacityManagementOccmDemandSignalNotificationConfResourceCrud{}
	sync.D = d
	sync.Client = m.(*client.OracleClients).DemandSignalClient()

	return tfresource.HandleDiagError(m, tfresource.UpdateResourceWithContext(ctx, d, sync))
}

func deleteCapacityManagementOccmDemandSignalNotificationConfWithContext(ctx context.Context, d *schema.ResourceData, m interface{}) diag.Diagnostics {
	sync := &CapacityManagementOccmDemandSignalNotificationConfResourceCrud{}
	sync.D = d
	sync.Client = m.(*client.OracleClients).DemandSignalClient()
	sync.DisableNotFoundRetries = true

	return tfresource.HandleDiagError(m, tfresource.DeleteResourceWithContext(ctx, d, sync))
}

type CapacityManagementOccmDemandSignalNotificationConfResourceCrud struct {
	tfresource.BaseCrud
	Client                 *oci_capacity_management.DemandSignalClient
	Res                    *oci_capacity_management.OccmDemandSignalNotificationConf
	DisableNotFoundRetries bool
}

func (s *CapacityManagementOccmDemandSignalNotificationConfResourceCrud) ID() string {
	return *s.Res.Id
}

func (s *CapacityManagementOccmDemandSignalNotificationConfResourceCrud) CreatedPending() []string {
	return []string{
		string(oci_capacity_management.OccmDemandSignalNotificationConfLifecycleStateCreating),
	}
}

func (s *CapacityManagementOccmDemandSignalNotificationConfResourceCrud) CreatedTarget() []string {
	return []string{
		string(oci_capacity_management.OccmDemandSignalNotificationConfLifecycleStateActive),
	}
}

// Delete returns HTTP 204 synchronously; no lifecycle polling is required.

func (s *CapacityManagementOccmDemandSignalNotificationConfResourceCrud) CreateWithContext(ctx context.Context) error {
	request := oci_capacity_management.CreateOccmDemandSignalNotificationConfRequest{}

	if compartmentId, ok := s.D.GetOkExists("compartment_id"); ok {
		tmp := compartmentId.(string)
		request.CompartmentId = &tmp
	}

	if definedTags, ok := s.D.GetOkExists("defined_tags"); ok {
		convertedDefinedTags, err := tfresource.MapToDefinedTags(definedTags.(map[string]interface{}))
		if err != nil {
			return err
		}
		request.DefinedTags = convertedDefinedTags
	}

	if freeformTags, ok := s.D.GetOkExists("freeform_tags"); ok {
		request.FreeformTags = tfresource.ObjectMapToStringMap(freeformTags.(map[string]interface{}))
	}

	if notificationType, ok := s.D.GetOkExists("notification_type"); ok {
		request.NotificationType = oci_capacity_management.OccmDemandSignalNotificationConfNotificationTypeEnum(notificationType.(string))
	}

	if region, ok := s.D.GetOkExists("region"); ok {
		tmp := region.(string)
		request.Region = &tmp
	}

	if topicCompartmentId, ok := s.D.GetOkExists("topic_compartment_id"); ok {
		tmp := topicCompartmentId.(string)
		request.TopicCompartmentId = &tmp
	}

	if topicId, ok := s.D.GetOkExists("topic_id"); ok {
		tmp := topicId.(string)
		request.TopicId = &tmp
	}

	request.RequestMetadata.RetryPolicy = tfresource.GetRetryPolicy(s.DisableNotFoundRetries, "capacity_management")

	response, err := s.Client.CreateOccmDemandSignalNotificationConf(ctx, request)
	if err != nil {
		return err
	}

	s.Res = &response.OccmDemandSignalNotificationConf
	return nil
}

func (s *CapacityManagementOccmDemandSignalNotificationConfResourceCrud) GetWithContext(ctx context.Context) error {
	request := oci_capacity_management.GetOccmDemandSignalNotificationConfRequest{}

	tmp := s.D.Id()
	request.OccmDemandSignalNotificationConfId = &tmp

	request.RequestMetadata.RetryPolicy = tfresource.GetRetryPolicy(s.DisableNotFoundRetries, "capacity_management")

	response, err := s.Client.GetOccmDemandSignalNotificationConf(ctx, request)
	if err != nil {
		return err
	}

	s.Res = &response.OccmDemandSignalNotificationConf
	return nil
}

func (s *CapacityManagementOccmDemandSignalNotificationConfResourceCrud) UpdateWithContext(ctx context.Context) error {
	request := oci_capacity_management.UpdateOccmDemandSignalNotificationConfRequest{}

	if definedTags, ok := s.D.GetOkExists("defined_tags"); ok {
		convertedDefinedTags, err := tfresource.MapToDefinedTags(definedTags.(map[string]interface{}))
		if err != nil {
			return err
		}
		request.DefinedTags = convertedDefinedTags
	}

	if freeformTags, ok := s.D.GetOkExists("freeform_tags"); ok {
		request.FreeformTags = tfresource.ObjectMapToStringMap(freeformTags.(map[string]interface{}))
	}

	if notificationType, ok := s.D.GetOkExists("notification_type"); ok {
		request.NotificationType = oci_capacity_management.OccmDemandSignalNotificationConfNotificationTypeEnum(notificationType.(string))
	}

	tmp := s.D.Id()
	request.OccmDemandSignalNotificationConfId = &tmp

	if region, ok := s.D.GetOkExists("region"); ok {
		tmp := region.(string)
		request.Region = &tmp
	}

	if topicCompartmentId, ok := s.D.GetOkExists("topic_compartment_id"); ok {
		tmp := topicCompartmentId.(string)
		request.TopicCompartmentId = &tmp
	}

	if topicId, ok := s.D.GetOkExists("topic_id"); ok {
		tmp := topicId.(string)
		request.TopicId = &tmp
	}

	request.RequestMetadata.RetryPolicy = tfresource.GetRetryPolicy(s.DisableNotFoundRetries, "capacity_management")

	response, err := s.Client.UpdateOccmDemandSignalNotificationConf(ctx, request)
	if err != nil {
		return err
	}

	s.Res = &response.OccmDemandSignalNotificationConf
	return nil
}

func (s *CapacityManagementOccmDemandSignalNotificationConfResourceCrud) DeleteWithContext(ctx context.Context) error {
	request := oci_capacity_management.DeleteOccmDemandSignalNotificationConfRequest{}

	tmp := s.D.Id()
	request.OccmDemandSignalNotificationConfId = &tmp

	request.RequestMetadata.RetryPolicy = tfresource.GetRetryPolicy(s.DisableNotFoundRetries, "capacity_management")

	_, err := s.Client.DeleteOccmDemandSignalNotificationConf(ctx, request)
	return err
}

func (s *CapacityManagementOccmDemandSignalNotificationConfResourceCrud) SetData() error {
	if s.Res.CompartmentId != nil {
		s.D.Set("compartment_id", *s.Res.CompartmentId)
	}

	if s.Res.DefinedTags != nil {
		s.D.Set("defined_tags", tfresource.DefinedTagsToMap(s.Res.DefinedTags))
	}

	s.D.Set("freeform_tags", s.Res.FreeformTags)

	s.D.Set("notification_type", s.Res.NotificationType)

	if s.Res.Region != nil {
		s.D.Set("region", *s.Res.Region)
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

	if s.Res.TopicCompartmentId != nil {
		s.D.Set("topic_compartment_id", *s.Res.TopicCompartmentId)
	}

	if s.Res.TopicId != nil {
		s.D.Set("topic_id", *s.Res.TopicId)
	}

	s.D.Set("validation_status", s.Res.ValidationStatus)

	if s.Res.Warning != nil {
		s.D.Set("warning", *s.Res.Warning)
	}

	return nil
}

func OccmDemandSignalNotificationConfSummaryToMap(obj oci_capacity_management.OccmDemandSignalNotificationConfSummary) map[string]interface{} {
	result := map[string]interface{}{}

	if obj.CompartmentId != nil {
		result["compartment_id"] = string(*obj.CompartmentId)
	}

	if obj.DefinedTags != nil {
		result["defined_tags"] = tfresource.DefinedTagsToMap(obj.DefinedTags)
	}

	result["freeform_tags"] = obj.FreeformTags

	if obj.Id != nil {
		result["id"] = string(*obj.Id)
	}

	result["notification_type"] = string(obj.NotificationType)

	if obj.Region != nil {
		result["region"] = string(*obj.Region)
	}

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

	if obj.TopicCompartmentId != nil {
		result["topic_compartment_id"] = string(*obj.TopicCompartmentId)
	}

	if obj.TopicId != nil {
		result["topic_id"] = string(*obj.TopicId)
	}

	result["validation_status"] = string(obj.ValidationStatus)

	return result
}
