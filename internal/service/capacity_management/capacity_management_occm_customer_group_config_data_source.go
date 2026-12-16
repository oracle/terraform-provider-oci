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

func CapacityManagementOccmCustomerGroupConfigDataSource() *schema.Resource {
	return &schema.Resource{
		ReadContext: readSingularCapacityManagementOccmCustomerGroupConfigWithContext,
		Schema: map[string]*schema.Schema{
			"compartment_id": {
				Type:     schema.TypeString,
				Required: true,
			},
			// Computed
			"items": {
				Type:     schema.TypeList,
				Computed: true,
				Elem: &schema.Resource{
					Schema: map[string]*schema.Schema{
						"item": {
							Type:     schema.TypeString,
							Computed: true,
						},
						"item_properties": {
							Type:     schema.TypeMap,
							Computed: true,
							Elem:     schema.TypeString,
						},
					},
				},
			},
		},
	}
}

func readSingularCapacityManagementOccmCustomerGroupConfigWithContext(ctx context.Context, d *schema.ResourceData, m interface{}) diag.Diagnostics {
	sync := &CapacityManagementOccmCustomerGroupConfigDataSourceCrud{}
	sync.D = d
	sync.Client = m.(*client.OracleClients).DemandSignalClient()

	return tfresource.HandleDiagError(m, tfresource.ReadResourceWithContext(ctx, sync))
}

type CapacityManagementOccmCustomerGroupConfigDataSourceCrud struct {
	D      *schema.ResourceData
	Client *oci_capacity_management.DemandSignalClient
	Res    *oci_capacity_management.GetOccmCustomerGroupConfigResponse
}

func (s *CapacityManagementOccmCustomerGroupConfigDataSourceCrud) VoidState() {
	s.D.SetId("")
}

func (s *CapacityManagementOccmCustomerGroupConfigDataSourceCrud) GetWithContext(ctx context.Context) error {
	request := oci_capacity_management.GetOccmCustomerGroupConfigRequest{}

	if compartmentId, ok := s.D.GetOkExists("compartment_id"); ok {
		tmp := compartmentId.(string)
		request.CompartmentId = &tmp
	}

	request.RequestMetadata.RetryPolicy = tfresource.GetRetryPolicy(false, "capacity_management")

	response, err := s.Client.GetOccmCustomerGroupConfig(ctx, request)
	if err != nil {
		return err
	}

	s.Res = &response
	return nil
}

func (s *CapacityManagementOccmCustomerGroupConfigDataSourceCrud) SetData() error {
	if s.Res == nil {
		return nil
	}

	s.D.SetId(tfresource.GenerateDataSourceHashID("CapacityManagementOccmCustomerGroupConfigDataSource-", CapacityManagementOccmCustomerGroupConfigDataSource(), s.D))

	items := []interface{}{}
	for _, item := range s.Res.Items {
		items = append(items, OccmCustomerGroupConfigToMap(item))
	}
	s.D.Set("items", items)

	return nil
}

func OccmCustomerGroupConfigToMap(obj oci_capacity_management.OccmCustomerGroupConfig) map[string]interface{} {
	result := map[string]interface{}{}

	if obj.Item != nil {
		result["item"] = string(*obj.Item)
	}

	result["item_properties"] = obj.ItemProperties

	return result
}
