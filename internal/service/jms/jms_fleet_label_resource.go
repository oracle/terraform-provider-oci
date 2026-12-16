// Copyright (c) 2017, 2024, Oracle and/or its affiliates. All rights reserved.
// Licensed under the Mozilla Public License v2.0

package jms

import (
	"context"
	"fmt"
	"log"
	"net/url"
	"regexp"
	"strings"

	"github.com/hashicorp/terraform-plugin-sdk/v2/diag"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	oci_jms "github.com/oracle/oci-go-sdk/v65/jms"

	"github.com/oracle/terraform-provider-oci/internal/client"
	"github.com/oracle/terraform-provider-oci/internal/tfresource"
)

func JmsFleetLabelResource() *schema.Resource {
	return &schema.Resource{
		Importer: &schema.ResourceImporter{
			State: schema.ImportStatePassthrough,
		},
		Timeouts:      tfresource.DefaultTimeout,
		CreateContext: createJmsFleetLabelWithContext,
		ReadContext:   readJmsFleetLabelWithContext,
		UpdateContext: updateJmsFleetLabelWithContext,
		DeleteContext: deleteJmsFleetLabelWithContext,
		Schema: map[string]*schema.Schema{
			// Required
			"display_name": {
				Type:     schema.TypeString,
				Required: true,
			},
			"fleet_id": {
				Type:     schema.TypeString,
				Required: true,
				ForceNew: true,
			},
			// Optional
			"description": {
				Type:     schema.TypeString,
				Optional: true,
			},
			"rule_sets": {
				Type:     schema.TypeList,
				Optional: true,
				Elem: &schema.Resource{
					Schema: map[string]*schema.Schema{
						"rules": {
							Type:     schema.TypeList,
							Required: true,
							Elem: &schema.Resource{
								Schema: map[string]*schema.Schema{
									"attribute": {
										Type:     schema.TypeString,
										Required: true,
									},
									"operator": {
										Type:     schema.TypeString,
										Required: true,
									},
									"value": {
										Type:     schema.TypeString,
										Required: true,
									},
								},
							},
						},
					},
				},
			},
			// Computed
			"assigned_application_count": {
				Type:     schema.TypeInt,
				Computed: true,
			},
			"assigned_deployed_application_count": {
				Type:     schema.TypeInt,
				Computed: true,
			},
			"label_key": {
				Type:     schema.TypeString,
				Computed: true,
			},
			"time_created": {
				Type:     schema.TypeString,
				Computed: true,
			},
			"time_last_modified": {
				Type:     schema.TypeString,
				Computed: true,
			},
		},
	}
}

func createJmsFleetLabelWithContext(ctx context.Context, d *schema.ResourceData, m interface{}) diag.Diagnostics {
	sync := &JmsFleetLabelResourceCrud{}
	sync.D = d
	sync.Client = m.(*client.OracleClients).JavaManagementServiceClient()

	return tfresource.HandleDiagError(m, tfresource.CreateResourceWithContext(ctx, d, sync))
}

func readJmsFleetLabelWithContext(ctx context.Context, d *schema.ResourceData, m interface{}) diag.Diagnostics {
	sync := &JmsFleetLabelResourceCrud{}
	sync.D = d
	sync.Client = m.(*client.OracleClients).JavaManagementServiceClient()

	return tfresource.HandleDiagError(m, tfresource.ReadResourceWithContext(ctx, sync))
}

func updateJmsFleetLabelWithContext(ctx context.Context, d *schema.ResourceData, m interface{}) diag.Diagnostics {
	sync := &JmsFleetLabelResourceCrud{}
	sync.D = d
	sync.Client = m.(*client.OracleClients).JavaManagementServiceClient()

	return tfresource.HandleDiagError(m, tfresource.UpdateResourceWithContext(ctx, d, sync))
}

func deleteJmsFleetLabelWithContext(ctx context.Context, d *schema.ResourceData, m interface{}) diag.Diagnostics {
	sync := &JmsFleetLabelResourceCrud{}
	sync.D = d
	sync.Client = m.(*client.OracleClients).JavaManagementServiceClient()
	sync.DisableNotFoundRetries = true

	return tfresource.HandleDiagError(m, tfresource.DeleteResourceWithContext(ctx, d, sync))
}

type JmsFleetLabelResourceCrud struct {
	tfresource.BaseCrud
	Client                 *oci_jms.JavaManagementServiceClient
	Res                    *oci_jms.Label
	DisableNotFoundRetries bool
}

func (s *JmsFleetLabelResourceCrud) ID() string {
	labelKey := s.D.Get("label_key").(string)
	if s.Res != nil && s.Res.LabelKey != nil {
		labelKey = *s.Res.LabelKey
	}
	return GetFleetLabelCompositeId(s.D.Get("fleet_id").(string), labelKey)
}

func (s *JmsFleetLabelResourceCrud) CreateWithContext(ctx context.Context) error {
	request := oci_jms.CreateLabelRequest{}

	if description, ok := s.D.GetOkExists("description"); ok {
		tmp := description.(string)
		request.Description = &tmp
	}

	if displayName, ok := s.D.GetOkExists("display_name"); ok {
		tmp := displayName.(string)
		request.DisplayName = &tmp
	}

	if fleetId, ok := s.D.GetOkExists("fleet_id"); ok {
		tmp := fleetId.(string)
		request.FleetId = &tmp
	}

	if ruleSets, ok := s.D.GetOkExists("rule_sets"); ok {
		interfaces := ruleSets.([]interface{})
		tmp := make([]oci_jms.LabelRuleSet, len(interfaces))
		for i := range interfaces {
			stateDataIndex := i
			fieldKeyFormat := fmt.Sprintf("%s.%d.%%s", "rule_sets", stateDataIndex)
			converted, err := s.mapToLabelRuleSet(fieldKeyFormat)
			if err != nil {
				return err
			}
			tmp[i] = converted
		}
		if len(tmp) != 0 || s.D.HasChange("rule_sets") {
			request.RuleSets = tmp
		}
	}

	request.RequestMetadata.RetryPolicy = tfresource.GetRetryPolicy(s.DisableNotFoundRetries, "jms")

	response, err := s.Client.CreateLabel(ctx, request)
	if err != nil {
		return err
	}

	s.Res = &response.Label
	return nil
}

func (s *JmsFleetLabelResourceCrud) GetWithContext(ctx context.Context) error {
	request := oci_jms.GetLabelRequest{}

	if fleetId, ok := s.D.GetOkExists("fleet_id"); ok {
		tmp := fleetId.(string)
		request.FleetId = &tmp
	}

	if labelKey, ok := s.D.GetOkExists("label_key"); ok {
		tmp := labelKey.(string)
		request.LabelKey = &tmp
	}

	fleetId, labelKey, err := parseFleetLabelCompositeId(s.D.Id())
	if err == nil {
		request.FleetId = &fleetId
		request.LabelKey = &labelKey
	} else {
		log.Printf("[WARN] Get() unable to parse current ID: %s", s.D.Id())
	}

	request.RequestMetadata.RetryPolicy = tfresource.GetRetryPolicy(s.DisableNotFoundRetries, "jms")

	response, err := s.Client.GetLabel(ctx, request)
	if err != nil {
		return err
	}

	s.Res = &response.Label
	return nil
}

func (s *JmsFleetLabelResourceCrud) UpdateWithContext(ctx context.Context) error {
	request := oci_jms.UpdateLabelRequest{}

	if description, ok := s.D.GetOkExists("description"); ok {
		tmp := description.(string)
		request.Description = &tmp
	}

	if displayName, ok := s.D.GetOkExists("display_name"); ok {
		tmp := displayName.(string)
		request.DisplayName = &tmp
	}

	if fleetId, ok := s.D.GetOkExists("fleet_id"); ok {
		tmp := fleetId.(string)
		request.FleetId = &tmp
	}

	if labelKey, ok := s.D.GetOkExists("label_key"); ok {
		tmp := labelKey.(string)
		request.LabelKey = &tmp
	}

	if ruleSets, ok := s.D.GetOkExists("rule_sets"); ok {
		interfaces := ruleSets.([]interface{})
		tmp := make([]oci_jms.LabelRuleSet, len(interfaces))
		for i := range interfaces {
			stateDataIndex := i
			fieldKeyFormat := fmt.Sprintf("%s.%d.%%s", "rule_sets", stateDataIndex)
			converted, err := s.mapToLabelRuleSet(fieldKeyFormat)
			if err != nil {
				return err
			}
			tmp[i] = converted
		}
		if len(tmp) != 0 || s.D.HasChange("rule_sets") {
			request.RuleSets = tmp
		}
	}

	request.RequestMetadata.RetryPolicy = tfresource.GetRetryPolicy(s.DisableNotFoundRetries, "jms")

	response, err := s.Client.UpdateLabel(ctx, request)
	if err != nil {
		return err
	}

	s.Res = &response.Label
	return nil
}

func (s *JmsFleetLabelResourceCrud) DeleteWithContext(ctx context.Context) error {
	request := oci_jms.DeleteLabelRequest{}

	if fleetId, ok := s.D.GetOkExists("fleet_id"); ok {
		tmp := fleetId.(string)
		request.FleetId = &tmp
	}

	if labelKey, ok := s.D.GetOkExists("label_key"); ok {
		tmp := labelKey.(string)
		request.LabelKey = &tmp
	}

	request.RequestMetadata.RetryPolicy = tfresource.GetRetryPolicy(s.DisableNotFoundRetries, "jms")

	_, err := s.Client.DeleteLabel(ctx, request)
	return err
}

func (s *JmsFleetLabelResourceCrud) SetData() error {

	fleetId, labelKey, err := parseFleetLabelCompositeId(s.D.Id())
	if err == nil {
		s.D.Set("fleet_id", &fleetId)
		s.D.Set("label_key", &labelKey)
	} else {
		log.Printf("[WARN] SetData() unable to parse current ID: %s", s.D.Id())
	}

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

	if s.Res.FleetId != nil {
		s.D.Set("fleet_id", *s.Res.FleetId)
	}

	if s.Res.LabelKey != nil {
		s.D.Set("label_key", *s.Res.LabelKey)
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

func GetFleetLabelCompositeId(fleetId string, labelKey string) string {
	fleetId = url.PathEscape(fleetId)
	labelKey = url.PathEscape(labelKey)
	compositeId := "fleets/" + fleetId + "/labels/" + labelKey
	return compositeId
}

func parseFleetLabelCompositeId(compositeId string) (fleetId string, labelKey string, err error) {
	parts := strings.Split(compositeId, "/")
	match, _ := regexp.MatchString("fleets/.*/labels/.*", compositeId)
	if !match || len(parts) != 4 {
		err = fmt.Errorf("illegal compositeId %s encountered", compositeId)
		return
	}
	fleetId, _ = url.PathUnescape(parts[1])
	labelKey, _ = url.PathUnescape(parts[3])

	return
}

func (s *JmsFleetLabelResourceCrud) mapToLabelRule(fieldKeyFormat string) (oci_jms.LabelRule, error) {
	result := oci_jms.LabelRule{}

	if attribute, ok := s.D.GetOkExists(fmt.Sprintf(fieldKeyFormat, "attribute")); ok {
		result.Attribute = oci_jms.LabelRuleAttributeEnum(attribute.(string))
	}

	if operator, ok := s.D.GetOkExists(fmt.Sprintf(fieldKeyFormat, "operator")); ok {
		result.Operator = oci_jms.LabelRuleOperatorEnum(operator.(string))
	}

	if value, ok := s.D.GetOkExists(fmt.Sprintf(fieldKeyFormat, "value")); ok {
		tmp := value.(string)
		result.Value = &tmp
	}

	return result, nil
}

func LabelRuleToMap(obj oci_jms.LabelRule) map[string]interface{} {
	result := map[string]interface{}{}

	result["attribute"] = string(obj.Attribute)

	result["operator"] = string(obj.Operator)

	if obj.Value != nil {
		result["value"] = string(*obj.Value)
	}

	return result
}

func (s *JmsFleetLabelResourceCrud) mapToLabelRuleSet(fieldKeyFormat string) (oci_jms.LabelRuleSet, error) {
	result := oci_jms.LabelRuleSet{}

	if rules, ok := s.D.GetOkExists(fmt.Sprintf(fieldKeyFormat, "rules")); ok {
		interfaces := rules.([]interface{})
		tmp := make([]oci_jms.LabelRule, len(interfaces))
		for i := range interfaces {
			stateDataIndex := i
			fieldKeyFormatNextLevel := fmt.Sprintf("%s.%d.%%s", fmt.Sprintf(fieldKeyFormat, "rules"), stateDataIndex)
			converted, err := s.mapToLabelRule(fieldKeyFormatNextLevel)
			if err != nil {
				return result, err
			}
			tmp[i] = converted
		}
		if len(tmp) != 0 || s.D.HasChange(fmt.Sprintf(fieldKeyFormat, "rules")) {
			result.Rules = tmp
		}
	}

	return result, nil
}

func LabelRuleSetToMap(obj oci_jms.LabelRuleSet) map[string]interface{} {
	result := map[string]interface{}{}

	rules := []interface{}{}
	for _, item := range obj.Rules {
		rules = append(rules, LabelRuleToMap(item))
	}
	result["rules"] = rules

	return result
}

func LabelSummaryToMap(obj oci_jms.LabelSummary) map[string]interface{} {
	result := map[string]interface{}{}

	if obj.AssignedApplicationCount != nil {
		result["assigned_application_count"] = int(*obj.AssignedApplicationCount)
	}

	if obj.AssignedDeployedApplicationCount != nil {
		result["assigned_deployed_application_count"] = int(*obj.AssignedDeployedApplicationCount)
	}

	if obj.Description != nil {
		result["description"] = string(*obj.Description)
	}

	if obj.DisplayName != nil {
		result["display_name"] = string(*obj.DisplayName)
	}

	if obj.FleetId != nil {
		result["fleet_id"] = string(*obj.FleetId)
	}

	if obj.LabelKey != nil {
		result["label_key"] = string(*obj.LabelKey)
	}

	ruleSets := []interface{}{}
	for _, item := range obj.RuleSets {
		ruleSets = append(ruleSets, LabelRuleSetToMap(item))
	}
	result["rule_sets"] = ruleSets

	if obj.TimeCreated != nil {
		result["time_created"] = obj.TimeCreated.String()
	}

	if obj.TimeLastModified != nil {
		result["time_last_modified"] = obj.TimeLastModified.String()
	}

	return result
}
