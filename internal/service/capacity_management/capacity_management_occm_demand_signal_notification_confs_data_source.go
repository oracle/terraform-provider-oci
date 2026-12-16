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

func CapacityManagementOccmDemandSignalNotificationConfsDataSource() *schema.Resource {
	return &schema.Resource{
		ReadContext: readCapacityManagementOccmDemandSignalNotificationConfsWithContext,
		Schema: map[string]*schema.Schema{
			"filter": tfresource.DataSourceFiltersSchema(),
			"compartment_id": {
				Type:     schema.TypeString,
				Required: true,
			},
			"notification_type": {
				Type:     schema.TypeString,
				Optional: true,
			},
			"state": {
				Type:     schema.TypeString,
				Optional: true,
			},
			"topic_id": {
				Type:     schema.TypeString,
				Optional: true,
			},
			"occm_demand_signal_notification_conf_collection": {
				Type:     schema.TypeList,
				Computed: true,
				Elem: &schema.Resource{
					Schema: map[string]*schema.Schema{

						"items": {
							Type:     schema.TypeList,
							Computed: true,
							Elem:     tfresource.GetDataSourceItemSchema(CapacityManagementOccmDemandSignalNotificationConfResource()),
						},
					},
				},
			},
		},
	}
}

func readCapacityManagementOccmDemandSignalNotificationConfsWithContext(ctx context.Context, d *schema.ResourceData, m interface{}) diag.Diagnostics {
	sync := &CapacityManagementOccmDemandSignalNotificationConfsDataSourceCrud{}
	sync.D = d
	sync.Client = m.(*client.OracleClients).DemandSignalClient()

	return tfresource.HandleDiagError(m, tfresource.ReadResourceWithContext(ctx, sync))
}

type CapacityManagementOccmDemandSignalNotificationConfsDataSourceCrud struct {
	D      *schema.ResourceData
	Client *oci_capacity_management.DemandSignalClient
	Res    *oci_capacity_management.ListOccmDemandSignalNotificationConfsResponse
}

func (s *CapacityManagementOccmDemandSignalNotificationConfsDataSourceCrud) VoidState() {
	s.D.SetId("")
}

func (s *CapacityManagementOccmDemandSignalNotificationConfsDataSourceCrud) GetWithContext(ctx context.Context) error {
	request := oci_capacity_management.ListOccmDemandSignalNotificationConfsRequest{}

	if compartmentId, ok := s.D.GetOkExists("compartment_id"); ok {
		tmp := compartmentId.(string)
		request.CompartmentId = &tmp
	}

	if notificationType, ok := s.D.GetOkExists("notification_type"); ok {
		request.NotificationType = oci_capacity_management.OccmDemandSignalNotificationConfNotificationTypeEnum(notificationType.(string))
	}

	if state, ok := s.D.GetOkExists("state"); ok {
		request.LifecycleState = oci_capacity_management.OccmDemandSignalNotificationConfLifecycleStateEnum(state.(string))
	}

	if topicId, ok := s.D.GetOkExists("topic_id"); ok {
		tmp := topicId.(string)
		request.TopicId = &tmp
	}

	request.RequestMetadata.RetryPolicy = tfresource.GetRetryPolicy(false, "capacity_management")

	response, err := s.Client.ListOccmDemandSignalNotificationConfs(ctx, request)
	if err != nil {
		return err
	}

	s.Res = &response
	request.Page = s.Res.OpcNextPage

	for request.Page != nil {
		listResponse, err := s.Client.ListOccmDemandSignalNotificationConfs(ctx, request)
		if err != nil {
			return err
		}

		s.Res.Items = append(s.Res.Items, listResponse.Items...)
		request.Page = listResponse.OpcNextPage
	}

	return nil
}

func (s *CapacityManagementOccmDemandSignalNotificationConfsDataSourceCrud) SetData() error {
	if s.Res == nil {
		return nil
	}

	s.D.SetId(tfresource.GenerateDataSourceHashID("CapacityManagementOccmDemandSignalNotificationConfsDataSource-", CapacityManagementOccmDemandSignalNotificationConfsDataSource(), s.D))
	resources := []map[string]interface{}{}
	occmDemandSignalNotificationConf := map[string]interface{}{}

	items := []interface{}{}
	for _, item := range s.Res.Items {
		items = append(items, OccmDemandSignalNotificationConfSummaryToMap(item))
	}
	occmDemandSignalNotificationConf["items"] = items

	if f, fOk := s.D.GetOkExists("filter"); fOk {
		items = tfresource.ApplyFiltersInCollection(f.(*schema.Set), items, CapacityManagementOccmDemandSignalNotificationConfsDataSource().Schema["occm_demand_signal_notification_conf_collection"].Elem.(*schema.Resource).Schema)
		occmDemandSignalNotificationConf["items"] = items
	}

	resources = append(resources, occmDemandSignalNotificationConf)
	if err := s.D.Set("occm_demand_signal_notification_conf_collection", resources); err != nil {
		return err
	}

	return nil
}
