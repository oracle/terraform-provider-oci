// Copyright (c) 2017, 2024, Oracle and/or its affiliates. All rights reserved.
// Licensed under the Mozilla Public License v2.0

package jms

import (
	"context"

	"github.com/hashicorp/terraform-plugin-sdk/v2/diag"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	oci_jms "github.com/oracle/oci-go-sdk/v65/jms"

	"github.com/oracle/terraform-provider-oci/internal/client"
	"github.com/oracle/terraform-provider-oci/internal/tfresource"
)

func JmsFleetLabelDataSource() *schema.Resource {
	fieldMap := make(map[string]*schema.Schema)
	fieldMap["fleet_id"] = &schema.Schema{
		Type:     schema.TypeString,
		Required: true,
	}
	fieldMap["label_key"] = &schema.Schema{
		Type:     schema.TypeString,
		Required: true,
	}
	return tfresource.GetSingularDataSourceItemSchemaWithContext(JmsFleetLabelResource(), fieldMap, readSingularJmsFleetLabelWithContext)
}

func readSingularJmsFleetLabelWithContext(ctx context.Context, d *schema.ResourceData, m interface{}) diag.Diagnostics {
	sync := &JmsFleetLabelDataSourceCrud{}
	sync.D = d
	sync.Client = m.(*client.OracleClients).JavaManagementServiceClient()

	return tfresource.HandleDiagError(m, tfresource.ReadResourceWithContext(ctx, sync))
}

type JmsFleetLabelDataSourceCrud struct {
	D      *schema.ResourceData
	Client *oci_jms.JavaManagementServiceClient
	Res    *oci_jms.GetLabelResponse
}

func (s *JmsFleetLabelDataSourceCrud) VoidState() {
	s.D.SetId("")
}

func (s *JmsFleetLabelDataSourceCrud) GetWithContext(ctx context.Context) error {
	request := oci_jms.GetLabelRequest{}

	if fleetId, ok := s.D.GetOkExists("fleet_id"); ok {
		tmp := fleetId.(string)
		request.FleetId = &tmp
	}

	if labelKey, ok := s.D.GetOkExists("label_key"); ok {
		tmp := labelKey.(string)
		request.LabelKey = &tmp
	}

	request.RequestMetadata.RetryPolicy = tfresource.GetRetryPolicy(false, "jms")

	response, err := s.Client.GetLabel(ctx, request)
	if err != nil {
		return err
	}

	s.Res = &response
	return nil
}

func (s *JmsFleetLabelDataSourceCrud) SetData() error {
	if s.Res == nil {
		return nil
	}

	s.D.SetId(tfresource.GenerateDataSourceHashID("JmsFleetLabelDataSource-", JmsFleetLabelDataSource(), s.D))

	if s.Res.AssignedApplicationCount != nil {
		s.D.Set("assigned_application_count", *s.Res.AssignedApplicationCount)
	}

	if s.Res.AssignedDeployedApplicationCount != nil {
		s.D.Set("assigned_deployed_application_count", *s.Res.AssignedDeployedApplicationCount)
	}

	if s.Res.Description != nil {
		s.D.Set("description", *s.Res.Description)
	}

	if s.Res.DisplayName != nil {
		s.D.Set("display_name", *s.Res.DisplayName)
	}

	ruleSets := []interface{}{}
	for _, item := range s.Res.RuleSets {
		ruleSets = append(ruleSets, LabelRuleSetToMap(item))
	}
	s.D.Set("rule_sets", ruleSets)

	if s.Res.TimeCreated != nil {
		s.D.Set("time_created", s.Res.TimeCreated.String())
	}

	if s.Res.TimeLastModified != nil {
		s.D.Set("time_last_modified", s.Res.TimeLastModified.String())
	}

	return nil
}
