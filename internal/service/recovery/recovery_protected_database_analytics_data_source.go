// Copyright (c) 2017, 2024, Oracle and/or its affiliates. All rights reserved.
// Licensed under the Mozilla Public License v2.0

package recovery

import (
	"context"

	"github.com/hashicorp/terraform-plugin-sdk/v2/diag"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	oci_recovery "github.com/oracle/oci-go-sdk/v65/recovery"

	"github.com/oracle/terraform-provider-oci/internal/client"
	"github.com/oracle/terraform-provider-oci/internal/tfresource"
)

func RecoveryProtectedDatabaseAnalyticsDataSource() *schema.Resource {
	return &schema.Resource{
		ReadContext: readRecoveryProtectedDatabaseAnalyticsWithContext,
		Schema: map[string]*schema.Schema{
			"filter": tfresource.DataSourceFiltersSchema(),
			"compartment_id": {
				Type:     schema.TypeString,
				Optional: true,
			},
			"group_by": {
				Type:     schema.TypeList,
				Optional: true,
				Elem: &schema.Schema{
					Type: schema.TypeString,
				},
			},
			"metric_name": {
				Type:     schema.TypeList,
				Optional: true,
				Elem: &schema.Schema{
					Type: schema.TypeString,
				},
			},
			"should_include_deleted": {
				Type:     schema.TypeBool,
				Optional: true,
			},
			"protected_database_analytics_collection": {
				Type:     schema.TypeList,
				Computed: true,
				Elem: &schema.Resource{
					Schema: map[string]*schema.Schema{
						"items": {
							Type:     schema.TypeList,
							Computed: true,
							Elem: &schema.Resource{
								Schema: map[string]*schema.Schema{
									"dimensions": {
										Type:     schema.TypeMap,
										Computed: true,
										Elem:     schema.TypeString,
									},
									"metadata": {
										Type:     schema.TypeList,
										Computed: true,
										Elem: &schema.Resource{
											Schema: map[string]*schema.Schema{
												"display_name": {
													Type:     schema.TypeString,
													Computed: true,
												},
												"is_predefined_policy": {
													Type:     schema.TypeBool,
													Computed: true,
												},
												"retention_days": {
													Type:     schema.TypeInt,
													Computed: true,
												},
											},
										},
									},
									"metric_name": {
										Type:     schema.TypeString,
										Computed: true,
									},
									"value": {
										Type:     schema.TypeFloat,
										Computed: true,
									},
								},
							},
						},
					},
				},
			},
		},
	}
}

func readRecoveryProtectedDatabaseAnalyticsWithContext(ctx context.Context, d *schema.ResourceData, m interface{}) diag.Diagnostics {
	sync := &RecoveryProtectedDatabaseAnalyticsDataSourceCrud{}
	sync.D = d
	sync.Client = m.(*client.OracleClients).DatabaseRecoveryClient()

	return tfresource.HandleDiagError(m, tfresource.ReadResourceWithContext(ctx, sync))
}

type RecoveryProtectedDatabaseAnalyticsDataSourceCrud struct {
	D      *schema.ResourceData
	Client *oci_recovery.DatabaseRecoveryClient
	Res    *oci_recovery.SummarizeProtectedDatabaseAnalyticsResponse
}

func (s *RecoveryProtectedDatabaseAnalyticsDataSourceCrud) VoidState() {
	s.D.SetId("")
}

func (s *RecoveryProtectedDatabaseAnalyticsDataSourceCrud) GetWithContext(ctx context.Context) error {
	request := oci_recovery.SummarizeProtectedDatabaseAnalyticsRequest{}

	if compartmentId, ok := s.D.GetOkExists("compartment_id"); ok {
		tmp := compartmentId.(string)
		request.CompartmentId = &tmp
	}

	if groupBy, ok := s.D.GetOkExists("group_by"); ok {
		interfaces := groupBy.([]interface{})
		tmp := make([]oci_recovery.ProtectedDatabaseAnalyticsGroupByEnum, len(interfaces))
		for i := range interfaces {
			if interfaces[i] != nil {
				tmp[i] = oci_recovery.ProtectedDatabaseAnalyticsGroupByEnum(interfaces[i].(string))
			}
		}
		if len(tmp) != 0 || s.D.HasChange("group_by") {
			request.GroupBy = tmp
		}
	}

	if metricName, ok := s.D.GetOkExists("metric_name"); ok {
		interfaces := metricName.([]interface{})
		tmp := make([]oci_recovery.ProtectedDatabaseAnalyticsMetricEnum, len(interfaces))
		for i := range interfaces {
			if interfaces[i] != nil {
				tmp[i] = oci_recovery.ProtectedDatabaseAnalyticsMetricEnum(interfaces[i].(string))
			}
		}
		if len(tmp) != 0 || s.D.HasChange("metric_name") {
			request.MetricName = tmp
		}
	}

	if shouldIncludeDeleted, ok := s.D.GetOkExists("should_include_deleted"); ok {
		tmp := shouldIncludeDeleted.(bool)
		request.ShouldIncludeDeleted = &tmp
	}

	request.RequestMetadata.RetryPolicy = tfresource.GetRetryPolicy(false, "recovery")

	response, err := s.Client.SummarizeProtectedDatabaseAnalytics(ctx, request)
	if err != nil {
		return err
	}

	s.Res = &response
	request.Page = s.Res.OpcNextPage

	for request.Page != nil {
		listResponse, err := s.Client.SummarizeProtectedDatabaseAnalytics(ctx, request)
		if err != nil {
			return err
		}

		s.Res.Items = append(s.Res.Items, listResponse.Items...)
		request.Page = listResponse.OpcNextPage
	}

	return nil
}

func (s *RecoveryProtectedDatabaseAnalyticsDataSourceCrud) SetData() error {
	if s.Res == nil {
		return nil
	}

	s.D.SetId(tfresource.GenerateDataSourceHashID("RecoveryProtectedDatabaseAnalyticsDataSource-", RecoveryProtectedDatabaseAnalyticsDataSource(), s.D))
	resources := []map[string]interface{}{}
	protectedDatabaseAnalytic := map[string]interface{}{}

	items := []interface{}{}
	for _, item := range s.Res.Items {
		items = append(items, ProtectedDatabaseAggregationToMap(item))
	}
	protectedDatabaseAnalytic["items"] = items

	if f, fOk := s.D.GetOkExists("filter"); fOk {
		items = tfresource.ApplyFiltersInCollection(f.(*schema.Set), items, RecoveryProtectedDatabaseAnalyticsDataSource().Schema["protected_database_analytics_collection"].Elem.(*schema.Resource).Schema)
		protectedDatabaseAnalytic["items"] = items
	}

	resources = append(resources, protectedDatabaseAnalytic)
	if err := s.D.Set("protected_database_analytics_collection", resources); err != nil {
		return err
	}

	return nil
}

func ProtectedDatabaseAggregationToMap(obj oci_recovery.ProtectedDatabaseAggregation) map[string]interface{} {
	result := map[string]interface{}{}

	result["dimensions"] = obj.Dimensions

	if obj.Metadata != nil {
		result["metadata"] = []interface{}{ProtectedDatabaseAnalyticsMetadataToMap(obj.Metadata)}
	}

	result["metric_name"] = string(obj.MetricName)

	if obj.Value != nil {
		result["value"] = float64(*obj.Value)
	}

	return result
}

func ProtectedDatabaseAnalyticsMetadataToMap(obj *oci_recovery.ProtectedDatabaseAnalyticsMetadata) map[string]interface{} {
	result := map[string]interface{}{}

	if obj.DisplayName != nil {
		result["display_name"] = string(*obj.DisplayName)
	}

	if obj.IsPredefinedPolicy != nil {
		result["is_predefined_policy"] = bool(*obj.IsPredefinedPolicy)
	}

	if obj.RetentionDays != nil {
		result["retention_days"] = int(*obj.RetentionDays)
	}

	return result
}
