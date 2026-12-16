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

func CapacityManagementOccmDemandSignalNotificationConfDataSource() *schema.Resource {
	fieldMap := make(map[string]*schema.Schema)
	fieldMap["occm_demand_signal_notification_conf_id"] = &schema.Schema{
		Type:     schema.TypeString,
		Required: true,
	}
	return tfresource.GetSingularDataSourceItemSchemaWithContext(CapacityManagementOccmDemandSignalNotificationConfResource(), fieldMap, readSingularCapacityManagementOccmDemandSignalNotificationConfWithContext)
}

func readSingularCapacityManagementOccmDemandSignalNotificationConfWithContext(ctx context.Context, d *schema.ResourceData, m interface{}) diag.Diagnostics {
	sync := &CapacityManagementOccmDemandSignalNotificationConfDataSourceCrud{}
	sync.D = d
	sync.Client = m.(*client.OracleClients).DemandSignalClient()

	return tfresource.HandleDiagError(m, tfresource.ReadResourceWithContext(ctx, sync))
}

type CapacityManagementOccmDemandSignalNotificationConfDataSourceCrud struct {
	D      *schema.ResourceData
	Client *oci_capacity_management.DemandSignalClient
	Res    *oci_capacity_management.GetOccmDemandSignalNotificationConfResponse
}

func (s *CapacityManagementOccmDemandSignalNotificationConfDataSourceCrud) VoidState() {
	s.D.SetId("")
}

func (s *CapacityManagementOccmDemandSignalNotificationConfDataSourceCrud) GetWithContext(ctx context.Context) error {
	request := oci_capacity_management.GetOccmDemandSignalNotificationConfRequest{}

	if occmDemandSignalNotificationConfId, ok := s.D.GetOkExists("occm_demand_signal_notification_conf_id"); ok {
		tmp := occmDemandSignalNotificationConfId.(string)
		request.OccmDemandSignalNotificationConfId = &tmp
	}

	request.RequestMetadata.RetryPolicy = tfresource.GetRetryPolicy(false, "capacity_management")

	response, err := s.Client.GetOccmDemandSignalNotificationConf(ctx, request)
	if err != nil {
		return err
	}

	s.Res = &response
	return nil
}

func (s *CapacityManagementOccmDemandSignalNotificationConfDataSourceCrud) SetData() error {
	if s.Res == nil {
		return nil
	}

	s.D.SetId(*s.Res.Id)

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
