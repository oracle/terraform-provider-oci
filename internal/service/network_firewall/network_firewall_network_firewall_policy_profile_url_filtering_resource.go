// Copyright (c) 2017, 2024, Oracle and/or its affiliates. All rights reserved.
// Licensed under the Mozilla Public License v2.0

package network_firewall

import (
	"context"
	"fmt"
	"log"
	"net/url"
	"strings"

	"github.com/hashicorp/terraform-plugin-sdk/v2/diag"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	oci_common "github.com/oracle/oci-go-sdk/v65/common"
	oci_network_firewall "github.com/oracle/oci-go-sdk/v65/networkfirewall"

	"github.com/oracle/terraform-provider-oci/internal/client"
	"github.com/oracle/terraform-provider-oci/internal/tfresource"
)

func NetworkFirewallNetworkFirewallPolicyProfileUrlFilteringResource() *schema.Resource {
	return &schema.Resource{
		Importer: &schema.ResourceImporter{
			State: func(d *schema.ResourceData, meta interface{}) ([]*schema.ResourceData, error) {
				if _, _, err := parseNetworkFirewallPolicyProfileUrlFilteringCompositeId(d.Id()); err != nil {
					return nil, err
				}
				return []*schema.ResourceData{d}, nil
			},
		},
		Timeouts:      tfresource.DefaultTimeout,
		CreateContext: createNetworkFirewallNetworkFirewallPolicyProfileUrlFilteringWithContext,
		ReadContext:   readNetworkFirewallNetworkFirewallPolicyProfileUrlFilteringWithContext,
		UpdateContext: updateNetworkFirewallNetworkFirewallPolicyProfileUrlFilteringWithContext,
		DeleteContext: deleteNetworkFirewallNetworkFirewallPolicyProfileUrlFilteringWithContext,
		Schema: map[string]*schema.Schema{
			// Required
			"actions": {
				Type:     schema.TypeList,
				Required: true,
				Elem: &schema.Resource{
					Schema: map[string]*schema.Schema{
						"action": {
							Type:     schema.TypeString,
							Required: true,
						},
						"name": {
							Type:     schema.TypeString,
							Required: true,
						},
						"type": {
							Type:     schema.TypeString,
							Required: true,
						},
					},
				},
			},
			"name": {
				Type:     schema.TypeString,
				Required: true,
				ForceNew: true,
			},
			"network_firewall_policy_id": {
				Type:     schema.TypeString,
				Required: true,
				ForceNew: true,
			},
			// Optional
			"description": {
				Type:     schema.TypeString,
				Optional: true,
			},
			"is_log_container_page_only": {
				Type:     schema.TypeBool,
				Optional: true,
				Default:  true,
			},
			"log_http_headers": {
				Type:     schema.TypeList,
				Optional: true,
				Elem: &schema.Schema{
					Type: schema.TypeString,
				},
			},
			"safe_search_enabled": {
				Type:     schema.TypeBool,
				Optional: true,
			},
			// Computed
			"parent_resource_id": {
				Type:     schema.TypeString,
				Computed: true,
			},
		},
	}
}

func createNetworkFirewallNetworkFirewallPolicyProfileUrlFilteringWithContext(ctx context.Context, d *schema.ResourceData, m interface{}) diag.Diagnostics {
	sync := &NetworkFirewallNetworkFirewallPolicyProfileUrlFilteringResourceCrud{}
	sync.D = d
	sync.Client = m.(*client.OracleClients).NetworkFirewallClient()

	return tfresource.HandleDiagError(m, tfresource.CreateResourceWithContext(ctx, d, sync))
}

func readNetworkFirewallNetworkFirewallPolicyProfileUrlFilteringWithContext(ctx context.Context, d *schema.ResourceData, m interface{}) diag.Diagnostics {
	sync := &NetworkFirewallNetworkFirewallPolicyProfileUrlFilteringResourceCrud{}
	sync.D = d
	sync.Client = m.(*client.OracleClients).NetworkFirewallClient()

	return tfresource.HandleDiagError(m, tfresource.ReadResourceWithContext(ctx, sync))
}

func updateNetworkFirewallNetworkFirewallPolicyProfileUrlFilteringWithContext(ctx context.Context, d *schema.ResourceData, m interface{}) diag.Diagnostics {
	sync := &NetworkFirewallNetworkFirewallPolicyProfileUrlFilteringResourceCrud{}
	sync.D = d
	sync.Client = m.(*client.OracleClients).NetworkFirewallClient()

	return tfresource.HandleDiagError(m, tfresource.UpdateResourceWithContext(ctx, d, sync))
}

func deleteNetworkFirewallNetworkFirewallPolicyProfileUrlFilteringWithContext(ctx context.Context, d *schema.ResourceData, m interface{}) diag.Diagnostics {
	sync := &NetworkFirewallNetworkFirewallPolicyProfileUrlFilteringResourceCrud{}
	sync.D = d
	sync.Client = m.(*client.OracleClients).NetworkFirewallClient()
	sync.DisableNotFoundRetries = true

	return tfresource.HandleDiagError(m, tfresource.DeleteResourceWithContext(ctx, d, sync))
}

type NetworkFirewallNetworkFirewallPolicyProfileUrlFilteringResourceCrud struct {
	tfresource.BaseCrud
	Client                 *oci_network_firewall.NetworkFirewallClient
	Res                    *oci_network_firewall.UrlFilteringProfile
	DisableNotFoundRetries bool
}

func (s *NetworkFirewallNetworkFirewallPolicyProfileUrlFilteringResourceCrud) ID() string {
	return GetNetworkFirewallPolicyProfileUrlFilteringCompositeId(s.D.Get("name").(string), s.D.Get("network_firewall_policy_id").(string))
}

func (s *NetworkFirewallNetworkFirewallPolicyProfileUrlFilteringResourceCrud) CreateWithContext(ctx context.Context) error {
	if err := s.validateProfileIdentity(); err != nil {
		return err
	}
	request := oci_network_firewall.CreateUrlFilteringProfileRequest{}

	if actions, ok := s.D.GetOkExists("actions"); ok {
		interfaces := actions.([]interface{})
		tmp := make([]oci_network_firewall.UrlCategoryAction, len(interfaces))
		for i := range interfaces {
			stateDataIndex := i
			fieldKeyFormat := fmt.Sprintf("%s.%d.%%s", "actions", stateDataIndex)
			converted, err := s.mapToUrlCategoryAction(fieldKeyFormat)
			if err != nil {
				return err
			}
			tmp[i] = converted
		}
		if len(tmp) != 0 || s.D.HasChange("actions") {
			request.Actions = tmp
		}
	}

	if description, ok := s.D.GetOkExists("description"); ok {
		tmp := description.(string)
		request.Description = &tmp
	}

	if isLogContainerPageOnly, ok := s.D.GetOkExists("is_log_container_page_only"); ok {
		tmp := isLogContainerPageOnly.(bool)
		request.IsLogContainerPageOnly = &tmp
	}

	if logHttpHeaders, ok := s.D.GetOkExists("log_http_headers"); ok {
		interfaces := logHttpHeaders.([]interface{})
		tmp := make([]oci_network_firewall.HttpHeaderEnum, len(interfaces))
		for i := range interfaces {
			if interfaces[i] != nil {
				tmp[i] = oci_network_firewall.HttpHeaderEnum(interfaces[i].(string))
			}
		}
		if len(tmp) != 0 || s.D.HasChange("log_http_headers") {
			request.LogHttpHeaders = tmp
		}
	}

	if name, ok := s.D.GetOkExists("name"); ok {
		tmp := name.(string)
		request.Name = &tmp
	}

	if networkFirewallPolicyId, ok := s.D.GetOkExists("network_firewall_policy_id"); ok {
		tmp := networkFirewallPolicyId.(string)
		request.NetworkFirewallPolicyId = &tmp
	}

	if safeSearchEnabled, ok := s.D.GetOkExists("safe_search_enabled"); ok {
		tmp := safeSearchEnabled.(bool)
		request.SafeSearchEnabled = &tmp
	}

	request.RequestMetadata.RetryPolicy = tfresource.GetRetryPolicy(s.DisableNotFoundRetries, "network_firewall")

	response, err := s.Client.CreateUrlFilteringProfile(ctx, request)
	if err != nil {
		return err
	}

	s.Res = &response.UrlFilteringProfile
	return nil
}

func (s *NetworkFirewallNetworkFirewallPolicyProfileUrlFilteringResourceCrud) GetWithContext(ctx context.Context) error {
	if err := s.validateProfileIdentity(); err != nil {
		return err
	}
	request := oci_network_firewall.GetUrlFilteringProfileRequest{}

	name, networkFirewallPolicyId, err := parseNetworkFirewallPolicyProfileUrlFilteringCompositeId(s.D.Id())
	if err == nil {
		request.UrlFilteringProfileName = &name
		request.NetworkFirewallPolicyId = &networkFirewallPolicyId
	} else {
		return err
	}

	if request.UrlFilteringProfileName != nil {
		name := urlFilteringProfileNameForSDKPath(*request.UrlFilteringProfileName)
		request.UrlFilteringProfileName = &name
	}

	request.RequestMetadata.RetryPolicy = tfresource.GetRetryPolicy(s.DisableNotFoundRetries, "network_firewall")

	response, err := s.Client.GetUrlFilteringProfile(ctx, request)
	if err != nil {
		return err
	}

	s.Res = &response.UrlFilteringProfile
	return nil
}

func (s *NetworkFirewallNetworkFirewallPolicyProfileUrlFilteringResourceCrud) UpdateWithContext(ctx context.Context) error {
	if err := s.validateProfileIdentity(); err != nil {
		return err
	}
	oldHeaders, newHeaders := s.D.GetChange("log_http_headers")
	if len(oldHeaders.([]interface{})) > 0 && len(newHeaders.([]interface{})) == 0 {
		return fmt.Errorf("Clearing log_http_headers on an existing URL filtering profile is not supported by the API.")
	}
	request := oci_network_firewall.UpdateUrlFilteringProfileRequest{}

	if actions, ok := s.D.GetOkExists("actions"); ok {
		interfaces := actions.([]interface{})
		tmp := make([]oci_network_firewall.UrlCategoryAction, len(interfaces))
		for i := range interfaces {
			stateDataIndex := i
			fieldKeyFormat := fmt.Sprintf("%s.%d.%%s", "actions", stateDataIndex)
			converted, err := s.mapToUrlCategoryAction(fieldKeyFormat)
			if err != nil {
				return err
			}
			tmp[i] = converted
		}
		if len(tmp) != 0 || s.D.HasChange("actions") {
			request.Actions = tmp
		}
	}

	if description, ok := s.D.GetOkExists("description"); ok {
		tmp := description.(string)
		request.Description = &tmp
	}

	if isLogContainerPageOnly, ok := s.D.GetOkExists("is_log_container_page_only"); ok {
		tmp := isLogContainerPageOnly.(bool)
		request.IsLogContainerPageOnly = &tmp
	}

	if logHttpHeaders, ok := s.D.GetOkExists("log_http_headers"); ok {
		interfaces := logHttpHeaders.([]interface{})
		tmp := make([]oci_network_firewall.HttpHeaderEnum, len(interfaces))
		for i := range interfaces {
			if interfaces[i] != nil {
				tmp[i] = oci_network_firewall.HttpHeaderEnum(interfaces[i].(string))
			}
		}
		if len(tmp) != 0 || s.D.HasChange("log_http_headers") {
			request.LogHttpHeaders = tmp
		}
	}

	if name, ok := s.D.GetOkExists("name"); ok {
		tmp := urlFilteringProfileNameForSDKPath(name.(string))
		request.UrlFilteringProfileName = &tmp
	}

	if networkFirewallPolicyId, ok := s.D.GetOkExists("network_firewall_policy_id"); ok {
		tmp := networkFirewallPolicyId.(string)
		request.NetworkFirewallPolicyId = &tmp
	}

	if safeSearchEnabled, ok := s.D.GetOkExists("safe_search_enabled"); ok {
		tmp := safeSearchEnabled.(bool)
		request.SafeSearchEnabled = &tmp
	}

	request.RequestMetadata.RetryPolicy = tfresource.GetRetryPolicy(s.DisableNotFoundRetries, "network_firewall")

	response, err := s.Client.UpdateUrlFilteringProfile(ctx, request)
	if err != nil {
		return err
	}

	s.Res = &response.UrlFilteringProfile
	return nil
}

func (s *NetworkFirewallNetworkFirewallPolicyProfileUrlFilteringResourceCrud) DeleteWithContext(ctx context.Context) error {
	if err := s.validateProfileIdentity(); err != nil {
		return err
	}
	request := oci_network_firewall.DeleteUrlFilteringProfileRequest{}

	if name, ok := s.D.GetOkExists("name"); ok {
		tmp := urlFilteringProfileNameForSDKPath(name.(string))
		request.UrlFilteringProfileName = &tmp
	}

	if networkFirewallPolicyId, ok := s.D.GetOkExists("network_firewall_policy_id"); ok {
		tmp := networkFirewallPolicyId.(string)
		request.NetworkFirewallPolicyId = &tmp
	}

	request.RequestMetadata.RetryPolicy = tfresource.GetRetryPolicy(s.DisableNotFoundRetries, "network_firewall")

	_, err := s.Client.DeleteUrlFilteringProfile(ctx, request)
	return err
}

func (s *NetworkFirewallNetworkFirewallPolicyProfileUrlFilteringResourceCrud) SetData() error {

	name, networkFirewallPolicyId, err := parseNetworkFirewallPolicyProfileUrlFilteringCompositeId(s.D.Id())
	if err == nil {
		s.D.Set("name", &name)
		s.D.Set("network_firewall_policy_id", &networkFirewallPolicyId)
	} else {
		log.Printf("[WARN] SetData() unable to parse current ID: %s", s.D.Id())
	}

	actions := []interface{}{}
	for _, item := range s.Res.Actions {
		actions = append(actions, UrlCategoryActionToMap(item))
	}
	s.D.Set("actions", actions)

	if s.Res.Description != nil {
		s.D.Set("description", *s.Res.Description)
	} else {
		s.D.Set("description", nil)
	}

	if s.Res.IsLogContainerPageOnly != nil {
		s.D.Set("is_log_container_page_only", *s.Res.IsLogContainerPageOnly)
	}

	s.D.Set("log_http_headers", s.Res.LogHttpHeaders)

	if s.Res.Name != nil {
		s.D.Set("name", *s.Res.Name)
	}

	if s.Res.ParentResourceId != nil {
		s.D.Set("parent_resource_id", *s.Res.ParentResourceId)
	}

	if s.Res.SafeSearchEnabled != nil {
		s.D.Set("safe_search_enabled", *s.Res.SafeSearchEnabled)
	}

	return nil
}

// The SDK's default path marshaller expects escaped parameter values. When its
// opt-in encoding is enabled, pass the raw name so it is not encoded twice.
// Apply this only to request paths; JSON names and Terraform state stay raw.
func urlFilteringProfileNameForSDKPath(name string) string {
	if oci_common.IsEnvVarTrue(oci_common.EncodePathParamsEnvVar) {
		return name
	}
	return url.PathEscape(name)
}

// Dot-only names cannot be addressed through the API gateway. Reject them
// before creation so Terraform cannot create a resource it cannot manage.
func urlFilteringProfileNameError(name string) error {
	if name == "." || name == ".." {
		return fmt.Errorf("URL filtering profile name %q is unsupported: the API gateway rejects dot-only path segments; use another name", name)
	}
	return nil
}

// Validate configured names and existing state before any API request.
// Preserve state and return an error instead of dispatching a cleaned URL.
func (s *NetworkFirewallNetworkFirewallPolicyProfileUrlFilteringResourceCrud) validateProfileIdentity() error {
	if err := urlFilteringProfileNameError(s.D.Get("name").(string)); err != nil {
		return err
	}
	if s.D.Id() != "" {
		_, _, err := parseNetworkFirewallPolicyProfileUrlFilteringCompositeId(s.D.Id())
		return err
	}
	return nil
}

func GetNetworkFirewallPolicyProfileUrlFilteringCompositeId(name string, networkFirewallPolicyId string) string {
	name = url.PathEscape(name)
	networkFirewallPolicyId = url.PathEscape(networkFirewallPolicyId)
	compositeId := "networkFirewallPolicies/" + networkFirewallPolicyId + "/profiles/urlFiltering/" + name
	return compositeId
}

func parseNetworkFirewallPolicyProfileUrlFilteringCompositeId(compositeId string) (name string, networkFirewallPolicyId string, err error) {
	parts := strings.Split(compositeId, "/")
	if len(parts) != 5 || parts[0] != "networkFirewallPolicies" || parts[1] == "" || parts[2] != "profiles" || parts[3] != "urlFiltering" || parts[4] == "" {
		err = fmt.Errorf("illegal compositeId %s encountered", compositeId)
		return
	}
	networkFirewallPolicyId, err = url.PathUnescape(parts[1])
	if err != nil {
		err = fmt.Errorf("illegal compositeId %s encountered: %w", compositeId, err)
		return
	}
	name, err = url.PathUnescape(parts[4])
	if err != nil {
		err = fmt.Errorf("illegal compositeId %s encountered: %w", compositeId, err)
		return
	}
	if err = urlFilteringProfileNameError(name); err != nil {
		return
	}

	return
}

func (s *NetworkFirewallNetworkFirewallPolicyProfileUrlFilteringResourceCrud) mapToUrlCategoryAction(fieldKeyFormat string) (oci_network_firewall.UrlCategoryAction, error) {
	result := oci_network_firewall.UrlCategoryAction{}

	if action, ok := s.D.GetOkExists(fmt.Sprintf(fieldKeyFormat, "action")); ok {
		result.Action = oci_network_firewall.UrlFilteringActionTypeEnum(action.(string))
	}

	if name, ok := s.D.GetOkExists(fmt.Sprintf(fieldKeyFormat, "name")); ok {
		tmp := name.(string)
		result.Name = &tmp
	}

	if type_, ok := s.D.GetOkExists(fmt.Sprintf(fieldKeyFormat, "type")); ok {
		result.Type = oci_network_firewall.UrlCategoryTypeEnum(type_.(string))
	}

	return result, nil
}

func UrlCategoryActionToMap(obj oci_network_firewall.UrlCategoryAction) map[string]interface{} {
	result := map[string]interface{}{}

	result["action"] = string(obj.Action)

	if obj.Name != nil {
		result["name"] = string(*obj.Name)
	}

	result["type"] = string(obj.Type)

	return result
}

func UrlFilteringProfileSummaryToMap(obj oci_network_firewall.UrlFilteringProfileSummary) map[string]interface{} {
	result := map[string]interface{}{}

	if obj.Description != nil {
		result["description"] = string(*obj.Description)
	}

	if obj.Name != nil {
		result["name"] = string(*obj.Name)
	}

	if obj.ParentResourceId != nil {
		result["parent_resource_id"] = string(*obj.ParentResourceId)
	}

	return result
}
