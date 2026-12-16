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

func CapacityManagementOccmDemandSignalDeliveryFulfillmentDataSource() *schema.Resource {
	return &schema.Resource{
		ReadContext: readSingularCapacityManagementOccmDemandSignalDeliveryFulfillmentWithContext,
		Schema: map[string]*schema.Schema{
			"occm_demand_signal_delivery_id": {
				Type:     schema.TypeString,
				Required: true,
			},
			// Computed
			"compartment_id": {
				Type:     schema.TypeString,
				Computed: true,
			},
			"delayed_quantity": {
				Type:     schema.TypeString,
				Computed: true,
			},
			"demand_signal_delivery_id": {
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
			"oci_committed_quantity": {
				Type:     schema.TypeString,
				Computed: true,
			},
			"overdue_quantity": {
				Type:     schema.TypeString,
				Computed: true,
			},
			"pending_supply_quantity": {
				Type:     schema.TypeString,
				Computed: true,
			},
			"remaining_quantity": {
				Type:     schema.TypeString,
				Computed: true,
			},
			"requestable_quantity": {
				Type:     schema.TypeString,
				Computed: true,
			},
			"status": {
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
		},
	}
}

func readSingularCapacityManagementOccmDemandSignalDeliveryFulfillmentWithContext(ctx context.Context, d *schema.ResourceData, m interface{}) diag.Diagnostics {
	sync := &CapacityManagementOccmDemandSignalDeliveryFulfillmentDataSourceCrud{}
	sync.D = d
	sync.Client = m.(*client.OracleClients).DemandSignalClient()

	return tfresource.HandleDiagError(m, tfresource.ReadResourceWithContext(ctx, sync))
}

type CapacityManagementOccmDemandSignalDeliveryFulfillmentDataSourceCrud struct {
	D      *schema.ResourceData
	Client *oci_capacity_management.DemandSignalClient
	Res    *oci_capacity_management.GetOccmDemandSignalDeliveryFulfillmentResponse
}

func (s *CapacityManagementOccmDemandSignalDeliveryFulfillmentDataSourceCrud) VoidState() {
	s.D.SetId("")
}

func (s *CapacityManagementOccmDemandSignalDeliveryFulfillmentDataSourceCrud) GetWithContext(ctx context.Context) error {
	request := oci_capacity_management.GetOccmDemandSignalDeliveryFulfillmentRequest{}

	if occmDemandSignalDeliveryId, ok := s.D.GetOkExists("occm_demand_signal_delivery_id"); ok {
		tmp := occmDemandSignalDeliveryId.(string)
		request.OccmDemandSignalDeliveryId = &tmp
	}

	request.RequestMetadata.RetryPolicy = tfresource.GetRetryPolicy(false, "capacity_management")

	response, err := s.Client.GetOccmDemandSignalDeliveryFulfillment(ctx, request)
	if err != nil {
		return err
	}

	s.Res = &response
	return nil
}

func (s *CapacityManagementOccmDemandSignalDeliveryFulfillmentDataSourceCrud) SetData() error {
	if s.Res == nil {
		return nil
	}

	s.D.SetId(tfresource.GenerateDataSourceHashID("CapacityManagementOccmDemandSignalDeliveryFulfillmentDataSource-", CapacityManagementOccmDemandSignalDeliveryFulfillmentDataSource(), s.D))

	if s.Res.CompartmentId != nil {
		s.D.Set("compartment_id", *s.Res.CompartmentId)
	}

	if s.Res.DelayedQuantity != nil {
		s.D.Set("delayed_quantity", strconv.FormatInt(*s.Res.DelayedQuantity, 10))
	}

	if s.Res.DemandSignalDeliveryId != nil {
		s.D.Set("demand_signal_delivery_id", *s.Res.DemandSignalDeliveryId)
	}

	if s.Res.DemandSignalId != nil {
		s.D.Set("demand_signal_id", *s.Res.DemandSignalId)
	}

	if s.Res.DemandSignalItemId != nil {
		s.D.Set("demand_signal_item_id", *s.Res.DemandSignalItemId)
	}

	if s.Res.OciCommittedQuantity != nil {
		s.D.Set("oci_committed_quantity", strconv.FormatInt(*s.Res.OciCommittedQuantity, 10))
	}

	if s.Res.OverdueQuantity != nil {
		s.D.Set("overdue_quantity", strconv.FormatInt(*s.Res.OverdueQuantity, 10))
	}

	if s.Res.PendingSupplyQuantity != nil {
		s.D.Set("pending_supply_quantity", strconv.FormatInt(*s.Res.PendingSupplyQuantity, 10))
	}

	if s.Res.RemainingQuantity != nil {
		s.D.Set("remaining_quantity", strconv.FormatInt(*s.Res.RemainingQuantity, 10))
	}

	if s.Res.RequestableQuantity != nil {
		s.D.Set("requestable_quantity", strconv.FormatInt(*s.Res.RequestableQuantity, 10))
	}

	s.D.Set("status", s.Res.Status)

	if s.Res.SuppliedQuantity != nil {
		s.D.Set("supplied_quantity", strconv.FormatInt(*s.Res.SuppliedQuantity, 10))
	}

	if s.Res.SystemTags != nil {
		s.D.Set("system_tags", tfresource.SystemTagsToMap(s.Res.SystemTags))
	}

	return nil
}
