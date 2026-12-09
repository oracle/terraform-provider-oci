// Copyright (c) 2017, 2024, Oracle and/or its affiliates. All rights reserved.
// Licensed under the Mozilla Public License v2.0

package load_balancer

import (
	"context"
	"fmt"
	"log"
	"net/url"
	"regexp"
	"strings"

	"github.com/hashicorp/go-cty/cty"
	"github.com/hashicorp/terraform-plugin-sdk/v2/diag"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	oci_common "github.com/oracle/oci-go-sdk/v65/common"
	oci_load_balancer "github.com/oracle/oci-go-sdk/v65/loadbalancer"

	"github.com/oracle/terraform-provider-oci/internal/client"
	"github.com/oracle/terraform-provider-oci/internal/tfresource"
)

func LoadBalancerLoadBalancerIcmpConfigResource() *schema.Resource {
	return &schema.Resource{
		Importer: &schema.ResourceImporter{
			State: schema.ImportStatePassthrough,
		},
		Timeouts:      tfresource.DefaultTimeout,
		CreateContext: createLoadBalancerLoadBalancerIcmpConfigWithContext,
		ReadContext:   readLoadBalancerLoadBalancerIcmpConfigWithContext,
		UpdateContext: updateLoadBalancerLoadBalancerIcmpConfigWithContext,
		DeleteContext: deleteLoadBalancerLoadBalancerIcmpConfigWithContext,
		Schema: map[string]*schema.Schema{
			// Required
			"load_balancer_id": {
				Type:     schema.TypeString,
				Required: true,
				ForceNew: true,
			},

			// Optional
			"icmp_backend_set_names": {
				Type:     schema.TypeList,
				Optional: true,
				Computed: true,
				MaxItems: 1,
				Elem: &schema.Schema{
					Type: schema.TypeString,
				},
			},

			// Computed
			"icmp_response_based_on": {
				Type:     schema.TypeString,
				Computed: true,
			},
			// internal for work request access
			"state": {
				Type:     schema.TypeString,
				Computed: true,
			},
		},
	}
}

func createLoadBalancerLoadBalancerIcmpConfigWithContext(ctx context.Context, d *schema.ResourceData, m interface{}) diag.Diagnostics {
	sync := &LoadBalancerLoadBalancerIcmpConfigResourceCrud{}
	sync.D = d
	sync.Client = m.(*client.OracleClients).LoadBalancerClient()

	return tfresource.HandleDiagError(m, tfresource.CreateResourceWithContext(ctx, d, sync))
}

func readLoadBalancerLoadBalancerIcmpConfigWithContext(ctx context.Context, d *schema.ResourceData, m interface{}) diag.Diagnostics {
	sync := &LoadBalancerLoadBalancerIcmpConfigResourceCrud{}
	sync.D = d
	sync.Client = m.(*client.OracleClients).LoadBalancerClient()

	return tfresource.HandleDiagError(m, tfresource.ReadResourceWithContext(ctx, sync))
}

func updateLoadBalancerLoadBalancerIcmpConfigWithContext(ctx context.Context, d *schema.ResourceData, m interface{}) diag.Diagnostics {
	sync := &LoadBalancerLoadBalancerIcmpConfigResourceCrud{}
	sync.D = d
	sync.Client = m.(*client.OracleClients).LoadBalancerClient()

	return tfresource.HandleDiagError(m, tfresource.UpdateResourceWithContext(ctx, d, sync))
}

func deleteLoadBalancerLoadBalancerIcmpConfigWithContext(ctx context.Context, d *schema.ResourceData, m interface{}) diag.Diagnostics {
	sync := &LoadBalancerLoadBalancerIcmpConfigResourceCrud{}
	sync.D = d
	sync.Client = m.(*client.OracleClients).LoadBalancerClient()

	return tfresource.HandleDiagError(m, tfresource.DeleteResourceWithContext(ctx, d, sync))
}

type LoadBalancerLoadBalancerIcmpConfigResourceCrud struct {
	tfresource.BaseCrud
	Client                 *oci_load_balancer.LoadBalancerClient
	Res                    *oci_load_balancer.IcmpConfig
	DisableNotFoundRetries bool
	WorkRequest            *oci_load_balancer.WorkRequest
}

func (s *LoadBalancerLoadBalancerIcmpConfigResourceCrud) ID() string {
	if loadBalancerId, ok := s.D.GetOkExists("load_balancer_id"); ok && loadBalancerId.(string) != "" {
		return GetLoadBalancerIcmpConfigCompositeId(loadBalancerId.(string))
	}

	if s.WorkRequest != nil {
		if s.WorkRequest.LifecycleState == oci_load_balancer.WorkRequestLifecycleStateSucceeded {
			return GetLoadBalancerIcmpConfigCompositeId(s.D.Get("load_balancer_id").(string))
		} else {
			return *s.WorkRequest.Id
		}
	}
	return ""
}

func (s *LoadBalancerLoadBalancerIcmpConfigResourceCrud) CreatedPending() []string {
	return []string{
		string(oci_load_balancer.WorkRequestLifecycleStateInProgress),
		string(oci_load_balancer.WorkRequestLifecycleStateAccepted),
	}
}

func (s *LoadBalancerLoadBalancerIcmpConfigResourceCrud) CreatedTarget() []string {
	return []string{
		string(oci_load_balancer.WorkRequestLifecycleStateSucceeded),
		string(oci_load_balancer.WorkRequestLifecycleStateFailed),
	}
}

func (s *LoadBalancerLoadBalancerIcmpConfigResourceCrud) DeletedPending() []string {
	return []string{
		string(oci_load_balancer.WorkRequestLifecycleStateInProgress),
		string(oci_load_balancer.WorkRequestLifecycleStateAccepted),
	}
}

func (s *LoadBalancerLoadBalancerIcmpConfigResourceCrud) DeletedTarget() []string {
	return []string{
		string(oci_load_balancer.WorkRequestLifecycleStateSucceeded),
		string(oci_load_balancer.WorkRequestLifecycleStateFailed),
	}
}

func (s *LoadBalancerLoadBalancerIcmpConfigResourceCrud) CreateWithContext(ctx context.Context) error {
	request := oci_load_balancer.UpdateIcmpConfigRequest{}

	if loadBalancerId, ok := s.D.GetOkExists("load_balancer_id"); ok {
		tmp := loadBalancerId.(string)
		request.LoadBalancerId = &tmp
	}

	icmpBackendSetNames, configured := getConfiguredIcmpBackendSetNames(s.D)
	if !configured {
		if request.LoadBalancerId == nil {
			return fmt.Errorf("missing load_balancer_id")
		}
		s.D.SetId(GetLoadBalancerIcmpConfigCompositeId(*request.LoadBalancerId))
		if err := s.GetWithContext(ctx); err != nil {
			return err
		}
		s.WorkRequest = &oci_load_balancer.WorkRequest{
			LifecycleState: oci_load_balancer.WorkRequestLifecycleStateSucceeded,
		}
		return nil
	}
	request.IcmpBackendSetNames = icmpBackendSetNames

	request.RequestMetadata.RetryPolicy = tfresource.GetRetryPolicy(s.DisableNotFoundRetries, "load_balancer")

	response, err := s.Client.UpdateIcmpConfig(ctx, request)
	if err != nil {
		return err
	}

	workReqID := response.OpcWorkRequestId
	getWorkRequestRequest := oci_load_balancer.GetWorkRequestRequest{}
	getWorkRequestRequest.WorkRequestId = workReqID
	getWorkRequestRequest.RequestMetadata.RetryPolicy = tfresource.GetRetryPolicy(s.DisableNotFoundRetries, "load_balancer")
	workRequestResponse, err := s.Client.GetWorkRequest(ctx, getWorkRequestRequest)
	if err != nil {
		return err
	}
	s.WorkRequest = &workRequestResponse.WorkRequest
	err = loadBalancerWaitForWorkRequest(ctx, s.Client, s.D, s.WorkRequest, tfresource.GetRetryPolicy(s.DisableNotFoundRetries, "load_balancer"))
	if err != nil {
		return err
	}
	return nil
}

func (s *LoadBalancerLoadBalancerIcmpConfigResourceCrud) GetWithContext(ctx context.Context) error {
	_, stillWorking, err := loadBalancerResourceGet(ctx, s.Client, s.D, s.WorkRequest, tfresource.GetRetryPolicy(s.DisableNotFoundRetries, "load_balancer"))
	if err != nil {
		return err
	}
	if stillWorking {
		return nil
	}
	request := oci_load_balancer.GetIcmpConfigRequest{}

	if loadBalancerId, ok := s.D.GetOkExists("load_balancer_id"); ok {
		tmp := loadBalancerId.(string)
		request.LoadBalancerId = &tmp
	}

	if !strings.HasPrefix(s.D.Id(), "ocid1.loadbalancerworkrequest.") {
		loadBalancerId, err := parseLoadBalancerIcmpConfigCompositeId(s.D.Id())
		if err == nil {
			request.LoadBalancerId = &loadBalancerId
		} else {
			log.Printf("[WARN] Get() unable to parse current ID: %s", s.D.Id())
		}
	}

	request.RequestMetadata.RetryPolicy = tfresource.GetRetryPolicy(s.DisableNotFoundRetries, "load_balancer")

	response, err := s.Client.GetIcmpConfig(ctx, request)
	if err != nil {
		if isLoadBalancerIcmpConfigNotFound(err) && request.LoadBalancerId != nil {
			getLoadBalancerRequest := oci_load_balancer.GetLoadBalancerRequest{}
			getLoadBalancerRequest.LoadBalancerId = request.LoadBalancerId
			getLoadBalancerRequest.RequestMetadata.RetryPolicy = tfresource.GetRetryPolicy(s.DisableNotFoundRetries, "load_balancer")
			if _, getLoadBalancerErr := s.Client.GetLoadBalancer(ctx, getLoadBalancerRequest); getLoadBalancerErr == nil {
				s.Res = &oci_load_balancer.IcmpConfig{
					IcmpResponseBasedOn: oci_load_balancer.IcmpConfigIcmpResponseBasedOnVip,
					IcmpBackendSetNames: []string{},
				}
				return nil
			}
		}
		return err
	}

	s.Res = &response.IcmpConfig
	return nil
}

func (s *LoadBalancerLoadBalancerIcmpConfigResourceCrud) UpdateWithContext(ctx context.Context) error {
	request := oci_load_balancer.UpdateIcmpConfigRequest{}

	if loadBalancerId, ok := s.D.GetOkExists("load_balancer_id"); ok {
		tmp := loadBalancerId.(string)
		request.LoadBalancerId = &tmp
	}

	icmpBackendSetNames, configured := getConfiguredIcmpBackendSetNames(s.D)
	if !configured {
		if err := s.GetWithContext(ctx); err != nil {
			return err
		}
		s.WorkRequest = &oci_load_balancer.WorkRequest{
			LifecycleState: oci_load_balancer.WorkRequestLifecycleStateSucceeded,
		}
		return nil
	}
	request.IcmpBackendSetNames = icmpBackendSetNames

	request.RequestMetadata.RetryPolicy = tfresource.GetRetryPolicy(s.DisableNotFoundRetries, "load_balancer")

	response, err := s.Client.UpdateIcmpConfig(ctx, request)
	if err != nil {
		return err
	}

	workReqID := response.OpcWorkRequestId
	getWorkRequestRequest := oci_load_balancer.GetWorkRequestRequest{}
	getWorkRequestRequest.WorkRequestId = workReqID
	getWorkRequestRequest.RequestMetadata.RetryPolicy = tfresource.GetRetryPolicy(s.DisableNotFoundRetries, "load_balancer")
	workRequestResponse, err := s.Client.GetWorkRequest(ctx, getWorkRequestRequest)
	if err != nil {
		return err
	}
	s.WorkRequest = &workRequestResponse.WorkRequest
	err = loadBalancerWaitForWorkRequest(ctx, s.Client, s.D, s.WorkRequest, tfresource.GetRetryPolicy(s.DisableNotFoundRetries, "load_balancer"))
	if err != nil {
		return err
	}
	return s.GetWithContext(ctx)
}

func (s *LoadBalancerLoadBalancerIcmpConfigResourceCrud) DeleteWithContext(ctx context.Context) error {
	request := oci_load_balancer.UpdateIcmpConfigRequest{}

	if loadBalancerId, ok := s.D.GetOkExists("load_balancer_id"); ok {
		tmp := loadBalancerId.(string)
		request.LoadBalancerId = &tmp
	}

	if !strings.HasPrefix(s.D.Id(), "ocid1.loadbalancerworkrequest.") {
		loadBalancerId, err := parseLoadBalancerIcmpConfigCompositeId(s.D.Id())
		if err == nil {
			request.LoadBalancerId = &loadBalancerId
		} else {
			log.Printf("[WARN] Delete() unable to parse current ID: %s", s.D.Id())
		}
	}

	request.IcmpBackendSetNames = []string{}
	request.RequestMetadata.RetryPolicy = tfresource.GetRetryPolicy(s.DisableNotFoundRetries, "load_balancer")

	response, err := s.Client.UpdateIcmpConfig(ctx, request)
	if err != nil {
		return err
	}

	workReqID := response.OpcWorkRequestId
	getWorkRequestRequest := oci_load_balancer.GetWorkRequestRequest{}
	getWorkRequestRequest.WorkRequestId = workReqID
	getWorkRequestRequest.RequestMetadata.RetryPolicy = tfresource.GetRetryPolicy(s.DisableNotFoundRetries, "load_balancer")
	workRequestResponse, err := s.Client.GetWorkRequest(ctx, getWorkRequestRequest)
	if err != nil {
		return err
	}
	s.WorkRequest = &workRequestResponse.WorkRequest
	err = loadBalancerWaitForWorkRequest(ctx, s.Client, s.D, s.WorkRequest, tfresource.GetRetryPolicy(s.DisableNotFoundRetries, "load_balancer"))
	if err != nil {
		return err
	}

	return nil
}

func (s *LoadBalancerLoadBalancerIcmpConfigResourceCrud) SetData() error {
	if s.Res == nil {
		return nil
	}

	loadBalancerId, err := parseLoadBalancerIcmpConfigCompositeId(s.D.Id())
	if err == nil {
		s.D.Set("load_balancer_id", &loadBalancerId)
	} else {
		log.Printf("[WARN] SetData() unable to parse current ID: %s", s.D.Id())
	}

	s.D.Set("icmp_backend_set_names", s.Res.IcmpBackendSetNames)

	s.D.Set("icmp_response_based_on", s.Res.IcmpResponseBasedOn)

	return nil
}

func GetLoadBalancerIcmpConfigCompositeId(loadBalancerId string) string {
	loadBalancerId = url.PathEscape(loadBalancerId)
	compositeId := "loadBalancers/" + loadBalancerId + "/icmpConfig"
	return compositeId
}

func parseLoadBalancerIcmpConfigCompositeId(compositeId string) (loadBalancerId string, err error) {
	parts := strings.Split(compositeId, "/")
	match, _ := regexp.MatchString("loadBalancers/.*/icmpConfig", compositeId)
	if !match || len(parts) != 3 {
		err = fmt.Errorf("illegal compositeId %s encountered", compositeId)
		return
	}
	loadBalancerId, _ = url.PathUnescape(parts[1])

	return
}

func getConfiguredIcmpBackendSetNames(d *schema.ResourceData) ([]string, bool) {
	rawValue, diags := d.GetRawConfigAt(cty.GetAttrPath("icmp_backend_set_names"))
	if diags.HasError() || rawValue.IsNull() {
		return nil, false
	}

	interfaces := d.Get("icmp_backend_set_names").([]interface{})
	tmp := make([]string, len(interfaces))
	for i := range interfaces {
		if interfaces[i] != nil {
			tmp[i] = interfaces[i].(string)
		}
	}
	return tmp, true
}

func isLoadBalancerIcmpConfigNotFound(err error) bool {
	serviceErr, ok := err.(oci_common.ServiceError)
	return ok && serviceErr.GetHTTPStatusCode() == 404
}
