// Copyright (c) 2017, 2024, Oracle and/or its affiliates. All rights reserved.
// Licensed under the Mozilla Public License v2.0

package network_firewall

import (
	"context"

	"github.com/hashicorp/terraform-plugin-sdk/v2/diag"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	oci_network_firewall "github.com/oracle/oci-go-sdk/v65/networkfirewall"

	"github.com/oracle/terraform-provider-oci/internal/client"
	"github.com/oracle/terraform-provider-oci/internal/tfresource"
)

func NetworkFirewallNetworkFirewallPolicyProfileUrlFilteringDataSource() *schema.Resource {
	fieldMap := make(map[string]*schema.Schema)
	fieldMap["name"] = &schema.Schema{
		Type:     schema.TypeString,
		Required: true,
	}
	fieldMap["network_firewall_policy_id"] = &schema.Schema{
		Type:     schema.TypeString,
		Required: true,
	}
	return tfresource.GetSingularDataSourceItemSchemaWithContext(NetworkFirewallNetworkFirewallPolicyProfileUrlFilteringResource(), fieldMap, readSingularNetworkFirewallNetworkFirewallPolicyProfileUrlFilteringWithContext)
}

func readSingularNetworkFirewallNetworkFirewallPolicyProfileUrlFilteringWithContext(ctx context.Context, d *schema.ResourceData, m interface{}) diag.Diagnostics {
	sync := &NetworkFirewallNetworkFirewallPolicyProfileUrlFilteringDataSourceCrud{}
	sync.D = d
	sync.Client = m.(*client.OracleClients).NetworkFirewallClient()

	if err := sync.GetWithContext(ctx); err != nil {
		return tfresource.HandleDiagError(m, err)
	}
	return tfresource.HandleDiagError(m, sync.SetData())
}

type NetworkFirewallNetworkFirewallPolicyProfileUrlFilteringDataSourceCrud struct {
	D      *schema.ResourceData
	Client *oci_network_firewall.NetworkFirewallClient
	Res    *oci_network_firewall.GetUrlFilteringProfileResponse
}

func (s *NetworkFirewallNetworkFirewallPolicyProfileUrlFilteringDataSourceCrud) VoidState() {
	s.D.SetId("")
}

func (s *NetworkFirewallNetworkFirewallPolicyProfileUrlFilteringDataSourceCrud) GetWithContext(ctx context.Context) error {
	if err := urlFilteringProfileNameError(s.D.Get("name").(string)); err != nil {
		return err
	}
	request := oci_network_firewall.GetUrlFilteringProfileRequest{}

	if name, ok := s.D.GetOkExists("name"); ok {
		tmp := urlFilteringProfileNameForSDKPath(name.(string))
		request.UrlFilteringProfileName = &tmp
	}

	if networkFirewallPolicyId, ok := s.D.GetOkExists("network_firewall_policy_id"); ok {
		tmp := networkFirewallPolicyId.(string)
		request.NetworkFirewallPolicyId = &tmp
	}

	request.RequestMetadata.RetryPolicy = tfresource.GetRetryPolicy(false, "network_firewall")

	response, err := s.Client.GetUrlFilteringProfile(ctx, request)
	if err != nil {
		return err
	}

	s.Res = &response
	return nil
}

func (s *NetworkFirewallNetworkFirewallPolicyProfileUrlFilteringDataSourceCrud) SetData() error {
	if s.Res == nil {
		return nil
	}

	s.D.SetId(tfresource.GenerateDataSourceHashID("NetworkFirewallNetworkFirewallPolicyProfileUrlFilteringDataSource-", NetworkFirewallNetworkFirewallPolicyProfileUrlFilteringDataSource(), s.D))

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

	if s.Res.ParentResourceId != nil {
		s.D.Set("parent_resource_id", *s.Res.ParentResourceId)
	}

	if s.Res.SafeSearchEnabled != nil {
		s.D.Set("safe_search_enabled", *s.Res.SafeSearchEnabled)
	}

	return nil
}
