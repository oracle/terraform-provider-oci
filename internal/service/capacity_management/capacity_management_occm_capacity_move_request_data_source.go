// Copyright (c) 2017, 2024, Oracle and/or its affiliates. All rights reserved.
// Licensed under the Mozilla Public License v2.0

package capacity_management

import (
	"context"
	"strconv"

	"github.com/hashicorp/terraform-plugin-sdk/v2/diag"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	oci_capacity_management "github.com/oracle/oci-go-sdk/v65/capacitymanagement"

	"github.com/oracle/terraform-provider-oci/internal/client"
	"github.com/oracle/terraform-provider-oci/internal/tfresource"
)

func CapacityManagementOccmCapacityMoveRequestDataSource() *schema.Resource {
	return &schema.Resource{
		ReadContext: readSingularCapacityManagementOccmCapacityMoveRequestWithContext,
		Schema: map[string]*schema.Schema{
			"occm_capacity_move_request_id": {
				Type:     schema.TypeString,
				Required: true,
			},
			// Computed
			"capacity_move_request_id": {
				Type:     schema.TypeString,
				Computed: true,
			},
			"compartment_id": {
				Type:     schema.TypeString,
				Computed: true,
			},
			"demand_signal_id": {
				Type:     schema.TypeString,
				Computed: true,
			},
			"demand_signal_item_id": {
				Type:     schema.TypeString,
				Computed: true,
			},
			"lifecycle_details": {
				Type:     schema.TypeString,
				Computed: true,
			},
			"outstanding_quantity": {
				Type:     schema.TypeString,
				Computed: true,
			},
			"request_reason": {
				Type:     schema.TypeString,
				Computed: true,
			},
			"requested_quantity": {
				Type:     schema.TypeString,
				Computed: true,
			},
			"state": {
				Type:     schema.TypeString,
				Computed: true,
			},
			"supplied_quantity": {
				Type:     schema.TypeString,
				Computed: true,
			},
			"system_tags": {
				Type:     schema.TypeMap,
				Computed: true,
				Elem:     schema.TypeString,
			},
			"time_completed": {
				Type:     schema.TypeString,
				Computed: true,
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

func readSingularCapacityManagementOccmCapacityMoveRequestWithContext(ctx context.Context, d *schema.ResourceData, m interface{}) diag.Diagnostics {
	sync := &CapacityManagementOccmCapacityMoveRequestDataSourceCrud{}
	sync.D = d
	sync.Client = m.(*client.OracleClients).DemandSignalClient()

	return tfresource.HandleDiagError(m, tfresource.ReadResourceWithContext(ctx, sync))
}

type CapacityManagementOccmCapacityMoveRequestDataSourceCrud struct {
	D      *schema.ResourceData
	Client *oci_capacity_management.DemandSignalClient
	Res    *oci_capacity_management.GetOccmCapacityMoveRequestResponse
}

func (s *CapacityManagementOccmCapacityMoveRequestDataSourceCrud) VoidState() {
	s.D.SetId("")
}

func (s *CapacityManagementOccmCapacityMoveRequestDataSourceCrud) GetWithContext(ctx context.Context) error {
	request := oci_capacity_management.GetOccmCapacityMoveRequestRequest{}

	if occmCapacityMoveRequestId, ok := s.D.GetOkExists("occm_capacity_move_request_id"); ok {
		tmp := occmCapacityMoveRequestId.(string)
		request.OccmCapacityMoveRequestId = &tmp
	}

	request.RequestMetadata.RetryPolicy = tfresource.GetRetryPolicy(false, "capacity_management")

	response, err := s.Client.GetOccmCapacityMoveRequest(ctx, request)
	if err != nil {
		return err
	}

	s.Res = &response
	return nil
}

func (s *CapacityManagementOccmCapacityMoveRequestDataSourceCrud) SetData() error {
	if s.Res == nil {
		return nil
	}

	s.D.SetId(tfresource.GenerateDataSourceHashID("CapacityManagementOccmCapacityMoveRequestDataSource-", CapacityManagementOccmCapacityMoveRequestDataSource(), s.D))

	if s.Res.CapacityMoveRequestId != nil {
		s.D.Set("capacity_move_request_id", *s.Res.CapacityMoveRequestId)
	}

	if s.Res.CompartmentId != nil {
		s.D.Set("compartment_id", *s.Res.CompartmentId)
	}

	if s.Res.DemandSignalId != nil {
		s.D.Set("demand_signal_id", *s.Res.DemandSignalId)
	}

	if s.Res.DemandSignalItemId != nil {
		s.D.Set("demand_signal_item_id", *s.Res.DemandSignalItemId)
	}

	if s.Res.LifecycleDetails != nil {
		s.D.Set("lifecycle_details", *s.Res.LifecycleDetails)
	}

	if s.Res.OutstandingQuantity != nil {
		s.D.Set("outstanding_quantity", strconv.FormatInt(*s.Res.OutstandingQuantity, 10))
	}

	s.D.Set("request_reason", s.Res.RequestReason)

	if s.Res.RequestedQuantity != nil {
		s.D.Set("requested_quantity", strconv.FormatInt(*s.Res.RequestedQuantity, 10))
	}

	s.D.Set("state", s.Res.LifecycleState)

	if s.Res.SuppliedQuantity != nil {
		s.D.Set("supplied_quantity", strconv.FormatInt(*s.Res.SuppliedQuantity, 10))
	}

	if s.Res.SystemTags != nil {
		s.D.Set("system_tags", tfresource.SystemTagsToMap(s.Res.SystemTags))
	}

	if s.Res.TimeCompleted != nil {
		s.D.Set("time_completed", s.Res.TimeCompleted.String())
	}

	if s.Res.TimeCreated != nil {
		s.D.Set("time_created", s.Res.TimeCreated.String())
	}

	if s.Res.TimeUpdated != nil {
		s.D.Set("time_updated", s.Res.TimeUpdated.String())
	}

	return nil
}
