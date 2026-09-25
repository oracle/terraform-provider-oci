// Copyright (c) 2017, 2024, Oracle and/or its affiliates. All rights reserved.
// Licensed under the Mozilla Public License v2.0

package redis

import (
	"context"
	"fmt"
	"log"
	"strings"
	"time"

	"github.com/hashicorp/terraform-plugin-sdk/v2/diag"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/retry"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	oci_common "github.com/oracle/oci-go-sdk/v65/common"
	oci_redis "github.com/oracle/oci-go-sdk/v65/redis"

	"github.com/oracle/terraform-provider-oci/internal/client"
	"github.com/oracle/terraform-provider-oci/internal/tfresource"
)

func RedisRedisClusterResource() *schema.Resource {
	return &schema.Resource{
		Importer: &schema.ResourceImporter{
			State: schema.ImportStatePassthrough,
		},
		Timeouts: &schema.ResourceTimeout{
			Create: schema.DefaultTimeout(60 * time.Minute),
			Update: schema.DefaultTimeout(60 * time.Minute),
			Delete: schema.DefaultTimeout(60 * time.Minute),
		},
		CreateContext: createRedisRedisClusterWithContext,
		ReadContext:   readRedisRedisClusterWithContext,
		UpdateContext: updateRedisRedisClusterWithContext,
		DeleteContext: deleteRedisRedisClusterWithContext,
		Schema: map[string]*schema.Schema{
			// Required
			"compartment_id": {
				Type:     schema.TypeString,
				Required: true,
			},
			"display_name": {
				Type:     schema.TypeString,
				Required: true,
			},
			"node_count": {
				Type:     schema.TypeInt,
				Required: true,
			},
			"node_memory_in_gbs": {
				Type:     schema.TypeFloat,
				Required: true,
			},
			"software_version": {
				Type:     schema.TypeString,
				Required: true,
			},
			"subnet_id": {
				Type:     schema.TypeString,
				Required: true,
				ForceNew: true,
			},

			// Optional
			"backup_id": {
				Type:     schema.TypeString,
				Optional: true,
				Computed: true,
				ForceNew: true,
			},
			"cluster_mode": {
				Type:     schema.TypeString,
				Optional: true,
				Computed: true,
				ForceNew: true,
			},
			"defined_tags": {
				Type:             schema.TypeMap,
				Optional:         true,
				Computed:         true,
				DiffSuppressFunc: tfresource.DefinedTagsDiffSuppressFunction,
				Elem:             schema.TypeString,
			},
			"freeform_tags": {
				Type:     schema.TypeMap,
				Optional: true,
				Computed: true,
				Elem:     schema.TypeString,
			},
			"import_from_object_storage_details": {
				Type:     schema.TypeList,
				Optional: true,
				Computed: true,
				ForceNew: true,
				MaxItems: 1,
				MinItems: 1,
				Elem: &schema.Resource{
					Schema: map[string]*schema.Schema{
						// Required
						"bucket": {
							Type:     schema.TypeString,
							Required: true,
							ForceNew: true,
						},
						"namespace": {
							Type:     schema.TypeString,
							Required: true,
							ForceNew: true,
						},
						"objects": {
							Type:     schema.TypeList,
							Required: true,
							ForceNew: true,
							Elem: &schema.Resource{
								Schema: map[string]*schema.Schema{
									// Required
									"object": {
										Type:     schema.TypeString,
										Required: true,
										ForceNew: true,
									},

									// Optional

									// Computed
								},
							},
						},

						// Optional

						// Computed
					},
				},
			},
			"nsg_ids": {
				Type:     schema.TypeSet,
				Optional: true,
				Computed: true,
				Set:      tfresource.LiteralTypeHashCodeForSets,
				Elem: &schema.Schema{
					Type: schema.TypeString,
				},
			},
			"oci_cache_config_set_id": {
				Type:     schema.TypeString,
				Optional: true,
				Computed: true,
			},
			"primary_cluster_id": {
				Type:     schema.TypeString,
				Optional: true,
			},
			"security_attributes": {
				Type:     schema.TypeMap,
				Optional: true,
				Computed: true,
				Elem:     schema.TypeString,
			},
			"shard_count": {
				Type:     schema.TypeInt,
				Optional: true,
				Computed: true,
			},

			// Computed
			"cluster_replication_topology": {
				Type:     schema.TypeList,
				Computed: true,
				Elem: &schema.Resource{
					Schema: map[string]*schema.Schema{
						// Required

						// Optional

						// Computed
						"primary_cluster": {
							Type:     schema.TypeList,
							Computed: true,
							Elem: &schema.Resource{
								Schema: map[string]*schema.Schema{
									// Required

									// Optional

									// Computed
									"oci_cache_cluster_id": {
										Type:     schema.TypeString,
										Computed: true,
									},
									"region": {
										Type:     schema.TypeString,
										Computed: true,
									},
								},
							},
						},
						"secondary_clusters": {
							Type:     schema.TypeList,
							Computed: true,
							Elem: &schema.Resource{
								Schema: map[string]*schema.Schema{
									// Required

									// Optional

									// Computed
									"oci_cache_cluster_id": {
										Type:     schema.TypeString,
										Computed: true,
									},
									"region": {
										Type:     schema.TypeString,
										Computed: true,
									},
								},
							},
						},
					},
				},
			},
			"cluster_role": {
				Type:     schema.TypeString,
				Computed: true,
			},
			"discovery_endpoint_ip_address": {
				Type:     schema.TypeString,
				Computed: true,
			},
			"discovery_endpoint_ipv6address": {
				Type:     schema.TypeString,
				Computed: true,
			},
			"discovery_fqdn": {
				Type:     schema.TypeString,
				Computed: true,
			},
			"lifecycle_details": {
				Type:     schema.TypeString,
				Computed: true,
			},
			"node_collection": {
				Type:     schema.TypeList,
				Computed: true,
				Elem: &schema.Resource{
					Schema: map[string]*schema.Schema{
						// Required

						// Optional

						// Computed
						"items": {
							Type:     schema.TypeList,
							Computed: true,
							Elem: &schema.Resource{
								Schema: map[string]*schema.Schema{
									// Required

									// Optional

									// Computed
									"display_name": {
										Type:     schema.TypeString,
										Computed: true,
									},
									"private_endpoint_fqdn": {
										Type:     schema.TypeString,
										Computed: true,
									},
									"private_endpoint_ip_address": {
										Type:     schema.TypeString,
										Computed: true,
									},
								},
							},
						},
					},
				},
			},
			"primary_endpoint_ip_address": {
				Type:     schema.TypeString,
				Computed: true,
			},
			"primary_endpoint_ipv6address": {
				Type:     schema.TypeString,
				Computed: true,
			},
			"primary_fqdn": {
				Type:     schema.TypeString,
				Computed: true,
			},
			"replicas_endpoint_ip_address": {
				Type:     schema.TypeString,
				Computed: true,
			},
			"replicas_endpoint_ipv6address": {
				Type:     schema.TypeString,
				Computed: true,
			},
			"replicas_fqdn": {
				Type:     schema.TypeString,
				Computed: true,
			},
			"state": {
				Type:     schema.TypeString,
				Computed: true,
			},
			"system_tags": {
				Type:     schema.TypeMap,
				Computed: true,
				Elem:     schema.TypeString,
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

func createRedisRedisClusterWithContext(ctx context.Context, d *schema.ResourceData, m interface{}) diag.Diagnostics {
	sync := &RedisRedisClusterResourceCrud{}
	sync.D = d
	sync.Client = m.(*client.OracleClients).RedisClusterClient()

	return tfresource.HandleDiagError(m, tfresource.CreateResourceWithContext(ctx, d, sync))
}

func readRedisRedisClusterWithContext(ctx context.Context, d *schema.ResourceData, m interface{}) diag.Diagnostics {
	sync := &RedisRedisClusterResourceCrud{}
	sync.D = d
	sync.Client = m.(*client.OracleClients).RedisClusterClient()

	return tfresource.HandleDiagError(m, tfresource.ReadResourceWithContext(ctx, sync))
}

func updateRedisRedisClusterWithContext(ctx context.Context, d *schema.ResourceData, m interface{}) diag.Diagnostics {
	sync := &RedisRedisClusterResourceCrud{}
	sync.D = d
	sync.Client = m.(*client.OracleClients).RedisClusterClient()

	return tfresource.HandleDiagError(m, tfresource.UpdateResourceWithContext(ctx, d, sync))
}

func deleteRedisRedisClusterWithContext(ctx context.Context, d *schema.ResourceData, m interface{}) diag.Diagnostics {
	sync := &RedisRedisClusterResourceCrud{}
	sync.D = d
	sync.Client = m.(*client.OracleClients).RedisClusterClient()
	sync.DisableNotFoundRetries = true

	return tfresource.HandleDiagError(m, tfresource.DeleteResourceWithContext(ctx, d, sync))
}

type RedisRedisClusterResourceCrud struct {
	tfresource.BaseCrud
	Client                 *oci_redis.RedisClusterClient
	Res                    *oci_redis.RedisCluster
	DisableNotFoundRetries bool
}

func (s *RedisRedisClusterResourceCrud) ID() string {
	return *s.Res.Id
}

func (s *RedisRedisClusterResourceCrud) CreatedPending() []string {
	return []string{
		string(oci_redis.RedisClusterLifecycleStateCreating),
	}
}

func (s *RedisRedisClusterResourceCrud) CreatedTarget() []string {
	return []string{
		string(oci_redis.RedisClusterLifecycleStateActive),
	}
}

func (s *RedisRedisClusterResourceCrud) DeletedPending() []string {
	return []string{
		string(oci_redis.RedisClusterLifecycleStateDeleting),
	}
}

func (s *RedisRedisClusterResourceCrud) DeletedTarget() []string {
	return []string{
		string(oci_redis.RedisClusterLifecycleStateDeleted),
	}
}

func (s *RedisRedisClusterResourceCrud) CreateWithContext(ctx context.Context) error {
	request := oci_redis.CreateRedisClusterRequest{}

	if backupId, ok := s.D.GetOkExists("backup_id"); ok {
		tmp := backupId.(string)
		request.BackupId = &tmp
	}

	if clusterMode, ok := s.D.GetOkExists("cluster_mode"); ok {
		request.ClusterMode = oci_redis.RedisClusterClusterModeEnum(clusterMode.(string))
	}

	if compartmentId, ok := s.D.GetOkExists("compartment_id"); ok {
		tmp := compartmentId.(string)
		request.CompartmentId = &tmp
	}

	if definedTags, ok := s.D.GetOkExists("defined_tags"); ok {
		convertedDefinedTags, err := tfresource.MapToDefinedTags(definedTags.(map[string]interface{}))
		if err != nil {
			return err
		}
		request.DefinedTags = convertedDefinedTags
	}

	if displayName, ok := s.D.GetOkExists("display_name"); ok {
		tmp := displayName.(string)
		request.DisplayName = &tmp
	}

	if freeformTags, ok := s.D.GetOkExists("freeform_tags"); ok {
		request.FreeformTags = tfresource.ObjectMapToStringMap(freeformTags.(map[string]interface{}))
	}

	if importFromObjectStorageDetails, ok := s.D.GetOkExists("import_from_object_storage_details"); ok {
		if tmpList := importFromObjectStorageDetails.([]interface{}); len(tmpList) > 0 {
			fieldKeyFormat := fmt.Sprintf("%s.%d.%%s", "import_from_object_storage_details", 0)
			tmp, err := s.mapToImportOciCacheFromObjectStorageDetails(fieldKeyFormat)
			if err != nil {
				return err
			}
			request.ImportFromObjectStorageDetails = &tmp
		}
	}

	if nodeCount, ok := s.D.GetOkExists("node_count"); ok {
		tmp := nodeCount.(int)
		request.NodeCount = &tmp
	}

	if nodeMemoryInGBs, ok := s.D.GetOkExists("node_memory_in_gbs"); ok {
		tmp, ok := nodeMemoryInGBs.(float32)
		if !ok {
			tmp = float32(nodeMemoryInGBs.(float64))
		}
		request.NodeMemoryInGBs = &tmp
	}

	if nsgIds, ok := s.D.GetOkExists("nsg_ids"); ok {
		set := nsgIds.(*schema.Set)
		interfaces := set.List()
		tmp := make([]string, len(interfaces))
		for i := range interfaces {
			if interfaces[i] != nil {
				tmp[i] = interfaces[i].(string)
			}
		}
		if len(tmp) != 0 || s.D.HasChange("nsg_ids") {
			request.NsgIds = tmp
		}
	}

	if ociCacheConfigSetId, ok := s.D.GetOkExists("oci_cache_config_set_id"); ok {
		tmp := ociCacheConfigSetId.(string)
		request.OciCacheConfigSetId = &tmp
	}

	if primaryClusterId, ok := s.D.GetOkExists("primary_cluster_id"); ok {
		tmp := primaryClusterId.(string)
		request.PrimaryClusterId = &tmp
	}

	if securityAttributes, ok := s.D.GetOkExists("security_attributes"); ok {
		request.SecurityAttributes = securityAttributes.(map[string]map[string]interface{})
	}

	if shardCount, ok := s.D.GetOkExists("shard_count"); ok {
		tmp := shardCount.(int)
		request.ShardCount = &tmp
	}

	if softwareVersion, ok := s.D.GetOkExists("software_version"); ok {
		request.SoftwareVersion = oci_redis.RedisClusterSoftwareVersionEnum(softwareVersion.(string))
	}

	if subnetId, ok := s.D.GetOkExists("subnet_id"); ok {
		tmp := subnetId.(string)
		request.SubnetId = &tmp
	}

	request.RequestMetadata.RetryPolicy = tfresource.GetRetryPolicy(s.DisableNotFoundRetries, "redis")

	response, err := s.Client.CreateRedisCluster(ctx, request)
	if err != nil {
		return err
	}

	workId := response.OpcWorkRequestId
	workRequestResponse := oci_redis.GetWorkRequestResponse{}
	workRequestResponse, err = s.Client.GetWorkRequest(ctx,
		oci_redis.GetWorkRequestRequest{
			WorkRequestId: workId,
			RequestMetadata: oci_common.RequestMetadata{
				RetryPolicy: tfresource.GetRetryPolicy(s.DisableNotFoundRetries, "redis"),
			},
		})
	if err == nil {
		// The work request response contains an array of objects
		for _, res := range workRequestResponse.Resources {
			if res.EntityType != nil && strings.Contains(strings.ToLower(*res.EntityType), "cluster") && res.Identifier != nil {
				s.D.SetId(*res.Identifier)
				break
			}
		}
	}
	return s.getRedisClusterFromWorkRequest(ctx, workId, tfresource.GetRetryPolicy(s.DisableNotFoundRetries, "redis"), oci_redis.ActionTypeCreated, s.D.Timeout(schema.TimeoutCreate))
}

func (s *RedisRedisClusterResourceCrud) getRedisClusterFromWorkRequest(ctx context.Context, workId *string, retryPolicy *oci_common.RetryPolicy,
	actionTypeEnum oci_redis.ActionTypeEnum, timeout time.Duration) error {

	// Wait until it finishes
	redisClusterId, err := redisClusterWaitForWorkRequest(ctx, workId, "cluster",
		actionTypeEnum, timeout, s.DisableNotFoundRetries, s.Client)

	if err != nil {
		// Try to cancel the work request
		log.Printf("[DEBUG] creation failed, attempting to cancel the workrequest: %v for identifier: %v\n", workId, redisClusterId)
		_, cancelErr := s.Client.CancelWorkRequest(ctx,
			oci_redis.CancelWorkRequestRequest{
				WorkRequestId: workId,
				RequestMetadata: oci_common.RequestMetadata{
					RetryPolicy: retryPolicy,
				},
			})
		if cancelErr != nil {
			log.Printf("[DEBUG] cleanup cancelWorkRequest failed with the error: %v\n", cancelErr)
		}
		return err
	}
	s.D.SetId(*redisClusterId)

	return s.GetWithContext(ctx)
}

func redisClusterWorkRequestShouldRetryFunc(timeout time.Duration) func(response oci_common.OCIOperationResponse) bool {
	startTime := time.Now()
	stopTime := startTime.Add(timeout)
	return func(response oci_common.OCIOperationResponse) bool {

		// Stop after timeout has elapsed
		if time.Now().After(stopTime) {
			return false
		}

		// Make sure we stop on default rules
		if tfresource.ShouldRetry(response, false, "redis", startTime) {
			return true
		}

		// Only stop if the time Finished is set
		if workRequestResponse, ok := response.Response.(oci_redis.GetWorkRequestResponse); ok {
			return workRequestResponse.TimeFinished == nil
		}
		return false
	}
}

func redisClusterWaitForWorkRequest(ctx context.Context, wId *string, entityType string, action oci_redis.ActionTypeEnum,
	timeout time.Duration, disableFoundRetries bool, client *oci_redis.RedisClusterClient) (*string, error) {
	retryPolicy := tfresource.GetRetryPolicy(disableFoundRetries, "redis")
	retryPolicy.ShouldRetryOperation = redisClusterWorkRequestShouldRetryFunc(timeout)

	response := oci_redis.GetWorkRequestResponse{}
	stateConf := &retry.StateChangeConf{
		Pending: []string{
			string(oci_redis.OperationStatusInProgress),
			string(oci_redis.OperationStatusAccepted),
			string(oci_redis.OperationStatusCanceling),
		},
		Target: []string{
			string(oci_redis.OperationStatusSucceeded),
			string(oci_redis.OperationStatusFailed),
			string(oci_redis.OperationStatusCanceled),
		},
		Refresh: func() (interface{}, string, error) {
			var err error
			response, err = client.GetWorkRequest(ctx,
				oci_redis.GetWorkRequestRequest{
					WorkRequestId: wId,
					RequestMetadata: oci_common.RequestMetadata{
						RetryPolicy: retryPolicy,
					},
				})
			wr := &response.WorkRequest
			return wr, string(wr.Status), err
		},
		Timeout: timeout,
	}
	if _, e := stateConf.WaitForState(); e != nil {
		return nil, e
	}

	var identifier *string
	// The work request response contains an array of objects that finished the operation
	for _, res := range response.Resources {
		if strings.Contains(strings.ToLower(*res.EntityType), entityType) {
			if res.ActionType == action {
				identifier = res.Identifier
				break
			}
		}
	}

	// The workrequest may have failed, check for errors if identifier is not found or work failed or got cancelled
	if identifier == nil || response.Status == oci_redis.OperationStatusFailed || response.Status == oci_redis.OperationStatusCanceled {
		return nil, getErrorFromRedisRedisClusterWorkRequest(ctx, client, wId, retryPolicy, entityType, action)
	}

	return identifier, nil
}

func getErrorFromRedisRedisClusterWorkRequest(ctx context.Context, client *oci_redis.RedisClusterClient, workId *string, retryPolicy *oci_common.RetryPolicy, entityType string, action oci_redis.ActionTypeEnum) error {
	response, err := client.ListWorkRequestErrors(ctx,
		oci_redis.ListWorkRequestErrorsRequest{
			WorkRequestId: workId,
			RequestMetadata: oci_common.RequestMetadata{
				RetryPolicy: retryPolicy,
			},
		})
	if err != nil {
		return err
	}

	allErrs := make([]string, 0)
	for _, wrkErr := range response.Items {
		allErrs = append(allErrs, *wrkErr.Message)
	}
	errorMessage := strings.Join(allErrs, "\n")

	workRequestErr := fmt.Errorf("work request did not succeed, workId: %s, entity: %s, action: %s. Message: %s", *workId, entityType, action, errorMessage)

	return workRequestErr
}

func (s *RedisRedisClusterResourceCrud) GetWithContext(ctx context.Context) error {
	request := oci_redis.GetRedisClusterRequest{}

	tmp := s.D.Id()
	request.RedisClusterId = &tmp

	request.RequestMetadata.RetryPolicy = tfresource.GetRetryPolicy(s.DisableNotFoundRetries, "redis")

	response, err := s.Client.GetRedisCluster(ctx, request)
	if err != nil {
		return err
	}

	s.Res = &response.RedisCluster
	return nil
}

func (s *RedisRedisClusterResourceCrud) UpdateWithContext(ctx context.Context) error {
	if compartment, ok := s.D.GetOkExists("compartment_id"); ok && s.D.HasChange("compartment_id") {
		oldRaw, newRaw := s.D.GetChange("compartment_id")
		if newRaw != "" && oldRaw != "" {
			err := s.updateCompartment(ctx, compartment)
			if err != nil {
				return err
			}
		}
	}

	if definedTags, ok := s.D.GetOkExists("defined_tags"); ok && s.D.HasChange("defined_tags") {
		convertedDefinedTags, err := tfresource.MapToDefinedTags(definedTags.(map[string]interface{}))
		if err != nil {
			return err
		}
		request := oci_redis.UpdateRedisClusterRequest{}
		request.DefinedTags = convertedDefinedTags
		err = s.updateRedisCluster(ctx, request)
		if err != nil {
			return err
		}
	}

	if displayName, ok := s.D.GetOkExists("display_name"); ok && s.D.HasChange("display_name") {
		oldDisplayName, newDisplayName := s.D.GetChange("display_name")
		if oldDisplayName != "" && newDisplayName != "" {
			request := oci_redis.UpdateRedisClusterRequest{}
			tmp := displayName.(string)
			request.DisplayName = &tmp
			err := s.updateRedisCluster(ctx, request)
			if err != nil {
				return err
			}
		}
	}

	if freeformTags, ok := s.D.GetOkExists("freeform_tags"); ok && s.D.HasChange("freeform_tags") {
		request := oci_redis.UpdateRedisClusterRequest{}
		request.FreeformTags = tfresource.ObjectMapToStringMap(freeformTags.(map[string]interface{}))
		err := s.updateRedisCluster(ctx, request)
		if err != nil {
			return err
		}
	}

	if nsgIds, ok := s.D.GetOkExists("nsg_ids"); ok {
		request := oci_redis.UpdateRedisClusterRequest{}
		set := nsgIds.(*schema.Set)
		interfaces := set.List()
		tmp := make([]string, len(interfaces))
		for i := range interfaces {
			if interfaces[i] != nil {
				tmp[i] = interfaces[i].(string)
			}
		}
		if len(tmp) != 0 || s.D.HasChange("nsg_ids") {
			request.NsgIds = tmp
			err := s.updateRedisCluster(ctx, request)
			if err != nil {
				return err
			}
		}
	}

	// A version upgrade and its compatible config set must be sent together below.
	if ociCacheConfigSetId, ok := s.D.GetOkExists("oci_cache_config_set_id"); ok && s.D.HasChange("oci_cache_config_set_id") && !s.D.HasChange("software_version") {
		tmp := ociCacheConfigSetId.(string)
		request := oci_redis.UpdateRedisClusterRequest{}
		request.OciCacheConfigSetId = &tmp
		err := s.updateRedisCluster(ctx, request)
		if err != nil {
			return err
		}
	}

	if nodeMemoryInGBs, ok := s.D.GetOkExists("node_memory_in_gbs"); ok && s.D.HasChange("node_memory_in_gbs") {
		request := oci_redis.UpdateRedisClusterRequest{}
		tmp, ok := nodeMemoryInGBs.(float32)
		if !ok {
			tmp = float32(nodeMemoryInGBs.(float64))
		}
		request.NodeMemoryInGBs = &tmp
		err := s.updateRedisCluster(ctx, request)
		if err != nil {
			return err
		}
	}

	if nodeCount, ok := s.D.GetOkExists("node_count"); ok && s.D.HasChange("node_count") {
		request := oci_redis.UpdateRedisClusterRequest{}
		tmp := nodeCount.(int)
		request.NodeCount = &tmp
		err := s.updateRedisCluster(ctx, request)
		if err != nil {
			return err
		}
	}

	if shardCount, ok := s.D.GetOkExists("shard_count"); ok && s.D.HasChange("shard_count") {
		request := oci_redis.UpdateRedisClusterRequest{}
		tmp := shardCount.(int)
		request.ShardCount = &tmp
		err := s.updateRedisCluster(ctx, request)
		if err != nil {
			return err
		}
	}

	if softwareVersion, ok := s.D.GetOkExists("software_version"); ok && s.D.HasChange("software_version") {
		request := oci_redis.UpdateRedisClusterRequest{}
		request.SoftwareVersion = oci_redis.RedisClusterSoftwareVersionEnum(softwareVersion.(string))
		if ociCacheConfigSetId, ok := s.D.GetOkExists("oci_cache_config_set_id"); ok && s.D.HasChange("oci_cache_config_set_id") {
			tmp := ociCacheConfigSetId.(string)
			request.OciCacheConfigSetId = &tmp
		}
		err := s.updateRedisCluster(ctx, request)
		if err != nil {
			return err
		}
	}

	// Run the CRR topology-changing action after all regular cluster updates have succeeded.
	if s.D.HasChange("primary_cluster_id") {
		oldRaw, newRaw := s.D.GetChange("primary_cluster_id")
		oldPrimaryClusterID, _ := oldRaw.(string)
		newPrimaryClusterID, _ := newRaw.(string)

		switch {
		case oldPrimaryClusterID == "" && newPrimaryClusterID != "":
			if err := s.convertToSecondaryCluster(ctx, newPrimaryClusterID); err != nil {
				return err
			}
		case oldPrimaryClusterID != "" && newPrimaryClusterID == "":
			if err := s.convertToStandaloneCluster(ctx); err != nil {
				return err
			}
		case oldPrimaryClusterID != "" && newPrimaryClusterID != "":
			return fmt.Errorf("changing primary_cluster_id from one primary cluster to another is not supported; first remove primary_cluster_id and apply to convert the cluster to standalone")
		}
	}

	return nil
}

func (s *RedisRedisClusterResourceCrud) DeleteWithContext(ctx context.Context) error {
	request := oci_redis.DeleteRedisClusterRequest{}

	tmp := s.D.Id()
	request.RedisClusterId = &tmp

	request.RequestMetadata.RetryPolicy = tfresource.GetRetryPolicy(s.DisableNotFoundRetries, "redis")

	response, err := s.Client.DeleteRedisCluster(ctx, request)
	if err != nil {
		return err
	}

	workId := response.OpcWorkRequestId
	// Wait until it finishes
	_, delWorkRequestErr := redisClusterWaitForWorkRequest(ctx, workId, "cluster",
		oci_redis.ActionTypeDeleted, s.D.Timeout(schema.TimeoutDelete), s.DisableNotFoundRetries, s.Client)
	return delWorkRequestErr
}

func (s *RedisRedisClusterResourceCrud) SetData() error {
	if s.Res.BackupId != nil {
		s.D.Set("backup_id", *s.Res.BackupId)
	}

	s.D.Set("cluster_mode", s.Res.ClusterMode)

	if s.Res.ClusterReplicationTopology != nil {
		s.D.Set("cluster_replication_topology", []interface{}{ClusterReplicationTopologyToMap(s.Res.ClusterReplicationTopology)})
	} else {
		s.D.Set("cluster_replication_topology", nil)
	}

	s.D.Set("cluster_role", s.Res.ClusterRole)

	if s.Res.CompartmentId != nil {
		s.D.Set("compartment_id", *s.Res.CompartmentId)
	}

	if s.Res.DefinedTags != nil {
		s.D.Set("defined_tags", tfresource.DefinedTagsToMap(s.Res.DefinedTags))
	}

	if s.Res.DiscoveryEndpointIpAddress != nil {
		s.D.Set("discovery_endpoint_ip_address", *s.Res.DiscoveryEndpointIpAddress)
	}

	if s.Res.DiscoveryEndpointIpv6Address != nil {
		s.D.Set("discovery_endpoint_ipv6address", *s.Res.DiscoveryEndpointIpv6Address)
	}

	if s.Res.DiscoveryFqdn != nil {
		s.D.Set("discovery_fqdn", *s.Res.DiscoveryFqdn)
	}

	if s.Res.DisplayName != nil {
		s.D.Set("display_name", *s.Res.DisplayName)
	}

	s.D.Set("freeform_tags", s.Res.FreeformTags)

	if s.Res.ImportFromObjectStorageDetails != nil {
		s.D.Set("import_from_object_storage_details", []interface{}{ImportOciCacheFromObjectStorageDetailsToMap(s.Res.ImportFromObjectStorageDetails)})
	} else {
		s.D.Set("import_from_object_storage_details", nil)
	}

	if s.Res.LifecycleDetails != nil {
		s.D.Set("lifecycle_details", *s.Res.LifecycleDetails)
	}

	if s.Res.NodeCollection != nil {
		s.D.Set("node_collection", []interface{}{NodeCollectionToMap(s.Res.NodeCollection)})
	} else {
		s.D.Set("node_collection", nil)
	}

	if s.Res.NodeCount != nil {
		s.D.Set("node_count", *s.Res.NodeCount)
	}

	if s.Res.NodeMemoryInGBs != nil {
		s.D.Set("node_memory_in_gbs", *s.Res.NodeMemoryInGBs)
	}

	nsgIds := []interface{}{}
	for _, item := range s.Res.NsgIds {
		nsgIds = append(nsgIds, item)
	}
	s.D.Set("nsg_ids", schema.NewSet(tfresource.LiteralTypeHashCodeForSets, nsgIds))

	if s.Res.OciCacheConfigSetId != nil {
		s.D.Set("oci_cache_config_set_id", *s.Res.OciCacheConfigSetId)
	}

	if s.Res.PrimaryClusterId != nil {
		s.D.Set("primary_cluster_id", *s.Res.PrimaryClusterId)
	} else {
		s.D.Set("primary_cluster_id", nil)
	}

	if s.Res.PrimaryEndpointIpAddress != nil {
		s.D.Set("primary_endpoint_ip_address", *s.Res.PrimaryEndpointIpAddress)
	}

	if s.Res.PrimaryEndpointIpv6Address != nil {
		s.D.Set("primary_endpoint_ipv6address", *s.Res.PrimaryEndpointIpv6Address)
	}

	if s.Res.PrimaryFqdn != nil {
		s.D.Set("primary_fqdn", *s.Res.PrimaryFqdn)
	}

	if s.Res.ReplicasEndpointIpAddress != nil {
		s.D.Set("replicas_endpoint_ip_address", *s.Res.ReplicasEndpointIpAddress)
	}

	if s.Res.ReplicasEndpointIpv6Address != nil {
		s.D.Set("replicas_endpoint_ipv6address", *s.Res.ReplicasEndpointIpv6Address)
	}

	if s.Res.ReplicasFqdn != nil {
		s.D.Set("replicas_fqdn", *s.Res.ReplicasFqdn)
	}

	if s.Res.SecurityAttributes != nil {
		s.D.Set("security_attributes", s.Res.SecurityAttributes)
	} else {
		s.D.Set("security_attributes", map[string]interface{}{})
	}

	if s.Res.ShardCount != nil {
		s.D.Set("shard_count", *s.Res.ShardCount)
	}

	s.D.Set("software_version", s.Res.SoftwareVersion)

	s.D.Set("state", s.Res.LifecycleState)

	if s.Res.SubnetId != nil {
		s.D.Set("subnet_id", *s.Res.SubnetId)
	}

	if s.Res.SystemTags != nil {
		s.D.Set("system_tags", tfresource.SystemTagsToMap(s.Res.SystemTags))
	}

	if s.Res.TimeCreated != nil {
		s.D.Set("time_created", s.Res.TimeCreated.String())
	}

	if s.Res.TimeUpdated != nil {
		s.D.Set("time_updated", s.Res.TimeUpdated.String())
	}

	return nil
}

func ClusterReplicationTopologyToMap(obj *oci_redis.ClusterReplicationTopology) map[string]interface{} {
	result := map[string]interface{}{}

	if obj.PrimaryCluster != nil {
		result["primary_cluster"] = []interface{}{MemberClusterToMap(obj.PrimaryCluster)}
	}

	secondaryClusters := []interface{}{}
	for _, item := range obj.SecondaryClusters {
		secondaryClusters = append(secondaryClusters, MemberClusterToMap(&item))
	}
	result["secondary_clusters"] = secondaryClusters

	return result
}

func (s *RedisRedisClusterResourceCrud) mapToImportOciCacheFromObjectStorageDetails(fieldKeyFormat string) (oci_redis.ImportOciCacheFromObjectStorageDetails, error) {
	result := oci_redis.ImportOciCacheFromObjectStorageDetails{}

	if bucket, ok := s.D.GetOkExists(fmt.Sprintf(fieldKeyFormat, "bucket")); ok {
		tmp := bucket.(string)
		result.BucketName = &tmp
	}

	if namespace, ok := s.D.GetOkExists(fmt.Sprintf(fieldKeyFormat, "namespace")); ok {
		tmp := namespace.(string)
		result.NamespaceName = &tmp
	}

	if objects, ok := s.D.GetOkExists(fmt.Sprintf(fieldKeyFormat, "objects")); ok {
		interfaces := objects.([]interface{})
		tmp := make([]oci_redis.ImportOciCacheFromObjectStorageObject, len(interfaces))
		for i := range interfaces {
			stateDataIndex := i
			fieldKeyFormatNextLevel := fmt.Sprintf("%s.%d.%%s", fmt.Sprintf(fieldKeyFormat, "objects"), stateDataIndex)
			converted, err := s.mapToImportOciCacheFromObjectStorageObject(fieldKeyFormatNextLevel)
			if err != nil {
				return result, err
			}
			tmp[i] = converted
		}
		if len(tmp) != 0 || s.D.HasChange(fmt.Sprintf(fieldKeyFormat, "objects")) {
			result.Objects = tmp
		}
	}

	return result, nil
}

func ImportOciCacheFromObjectStorageDetailsToMap(obj *oci_redis.ImportOciCacheFromObjectStorageDetails) map[string]interface{} {
	result := map[string]interface{}{}

	if obj.BucketName != nil {
		result["bucket"] = string(*obj.BucketName)
	}

	if obj.NamespaceName != nil {
		result["namespace"] = string(*obj.NamespaceName)
	}

	objects := []interface{}{}
	for _, item := range obj.Objects {
		objects = append(objects, ImportOciCacheFromObjectStorageObjectToMap(item))
	}
	result["objects"] = objects

	return result
}

func (s *RedisRedisClusterResourceCrud) mapToImportOciCacheFromObjectStorageObject(fieldKeyFormat string) (oci_redis.ImportOciCacheFromObjectStorageObject, error) {
	result := oci_redis.ImportOciCacheFromObjectStorageObject{}

	if object, ok := s.D.GetOkExists(fmt.Sprintf(fieldKeyFormat, "object")); ok {
		tmp := object.(string)
		result.ObjectName = &tmp
	}

	return result, nil
}

func ImportOciCacheFromObjectStorageObjectToMap(obj oci_redis.ImportOciCacheFromObjectStorageObject) map[string]interface{} {
	result := map[string]interface{}{}

	if obj.ObjectName != nil {
		result["object"] = string(*obj.ObjectName)
	}

	return result
}

func MemberClusterToMap(obj *oci_redis.MemberCluster) map[string]interface{} {
	result := map[string]interface{}{}

	if obj.OciCacheClusterId != nil {
		result["oci_cache_cluster_id"] = string(*obj.OciCacheClusterId)
	}

	if obj.Region != nil {
		result["region"] = string(*obj.Region)
	}

	return result
}

func NodeToMap(obj oci_redis.Node) map[string]interface{} {
	result := map[string]interface{}{}

	if obj.DisplayName != nil {
		result["display_name"] = string(*obj.DisplayName)
	}

	if obj.PrivateEndpointFqdn != nil {
		result["private_endpoint_fqdn"] = string(*obj.PrivateEndpointFqdn)
	}

	if obj.PrivateEndpointIpAddress != nil {
		result["private_endpoint_ip_address"] = string(*obj.PrivateEndpointIpAddress)
	}

	return result
}

func NodeCollectionToMap(obj *oci_redis.NodeCollection) map[string]interface{} {
	result := map[string]interface{}{}

	items := []interface{}{}
	for _, item := range obj.Items {
		items = append(items, NodeToMap(item))
	}
	result["items"] = items

	return result
}

func RedisClusterSummaryToMap(obj oci_redis.RedisClusterSummary, datasource bool) map[string]interface{} {
	result := map[string]interface{}{}

	if obj.BackupId != nil {
		result["backup_id"] = string(*obj.BackupId)
	}

	result["cluster_mode"] = string(obj.ClusterMode)

	result["cluster_role"] = string(obj.ClusterRole)

	if obj.CompartmentId != nil {
		result["compartment_id"] = string(*obj.CompartmentId)
	}

	if obj.DefinedTags != nil {
		result["defined_tags"] = tfresource.DefinedTagsToMap(obj.DefinedTags)
	}

	if obj.DiscoveryEndpointIpAddress != nil {
		result["discovery_endpoint_ip_address"] = string(*obj.DiscoveryEndpointIpAddress)
	}

	if obj.DiscoveryEndpointIpv6Address != nil {
		result["discovery_endpoint_ipv6address"] = string(*obj.DiscoveryEndpointIpv6Address)
	}

	if obj.DiscoveryFqdn != nil {
		result["discovery_fqdn"] = string(*obj.DiscoveryFqdn)
	}

	if obj.DisplayName != nil {
		result["display_name"] = string(*obj.DisplayName)
	}

	result["freeform_tags"] = obj.FreeformTags

	if obj.Id != nil {
		result["id"] = string(*obj.Id)
	}

	if obj.LifecycleDetails != nil {
		result["lifecycle_details"] = string(*obj.LifecycleDetails)
	}

	if obj.NodeCount != nil {
		result["node_count"] = int(*obj.NodeCount)
	}

	if obj.NodeMemoryInGBs != nil {
		result["node_memory_in_gbs"] = float32(*obj.NodeMemoryInGBs)
	}

	nsgIds := []interface{}{}
	for _, item := range obj.NsgIds {
		nsgIds = append(nsgIds, item)
	}
	if datasource {
		result["nsg_ids"] = nsgIds
	} else {
		result["nsg_ids"] = schema.NewSet(tfresource.LiteralTypeHashCodeForSets, nsgIds)
	}

	if obj.OciCacheConfigSetId != nil {
		result["oci_cache_config_set_id"] = string(*obj.OciCacheConfigSetId)
	}

	if obj.PrimaryClusterId != nil {
		result["primary_cluster_id"] = string(*obj.PrimaryClusterId)
	}

	if obj.PrimaryEndpointIpAddress != nil {
		result["primary_endpoint_ip_address"] = string(*obj.PrimaryEndpointIpAddress)
	}

	if obj.PrimaryEndpointIpv6Address != nil {
		result["primary_endpoint_ipv6address"] = string(*obj.PrimaryEndpointIpv6Address)
	}

	if obj.PrimaryFqdn != nil {
		result["primary_fqdn"] = string(*obj.PrimaryFqdn)
	}

	if obj.ReplicasEndpointIpAddress != nil {
		result["replicas_endpoint_ip_address"] = string(*obj.ReplicasEndpointIpAddress)
	}

	if obj.ReplicasEndpointIpv6Address != nil {
		result["replicas_endpoint_ipv6address"] = string(*obj.ReplicasEndpointIpv6Address)
	}

	if obj.ReplicasFqdn != nil {
		result["replicas_fqdn"] = string(*obj.ReplicasFqdn)
	}

	if obj.SecurityAttributes != nil {
		result["security_attributes"] = obj.SecurityAttributes
	} else {
		result["security_attributes"] = map[string]interface{}{}
	}

	if obj.ShardCount != nil {
		result["shard_count"] = int(*obj.ShardCount)
	}

	result["software_version"] = string(obj.SoftwareVersion)

	result["state"] = string(obj.LifecycleState)

	if obj.SubnetId != nil {
		result["subnet_id"] = string(*obj.SubnetId)
	}

	if obj.SystemTags != nil {
		result["system_tags"] = tfresource.SystemTagsToMap(obj.SystemTags)
	}

	if obj.TimeCreated != nil {
		result["time_created"] = obj.TimeCreated.String()
	}

	if obj.TimeUpdated != nil {
		result["time_updated"] = obj.TimeUpdated.String()
	}

	return result
}

func (s *RedisRedisClusterResourceCrud) updateCompartment(ctx context.Context, compartment interface{}) error {
	changeCompartmentRequest := oci_redis.ChangeRedisClusterCompartmentRequest{}

	compartmentTmp := compartment.(string)
	changeCompartmentRequest.CompartmentId = &compartmentTmp

	idTmp := s.D.Id()
	changeCompartmentRequest.RedisClusterId = &idTmp

	changeCompartmentRequest.RequestMetadata.RetryPolicy = tfresource.GetRetryPolicy(s.DisableNotFoundRetries, "redis")

	response, err := s.Client.ChangeRedisClusterCompartment(ctx, changeCompartmentRequest)
	if err != nil {
		return err
	}

	workId := response.OpcWorkRequestId
	return s.getRedisClusterFromWorkRequest(ctx, workId, tfresource.GetRetryPolicy(s.DisableNotFoundRetries, "redis"), oci_redis.ActionTypeUpdated, s.D.Timeout(schema.TimeoutUpdate))
}

func (s *RedisRedisClusterResourceCrud) updateRedisCluster(ctx context.Context, request oci_redis.UpdateRedisClusterRequest) error {
	tmp := s.D.Id()
	request.RedisClusterId = &tmp

	request.RequestMetadata.RetryPolicy = tfresource.GetRetryPolicy(s.DisableNotFoundRetries, "redis")

	response, err := s.Client.UpdateRedisCluster(context.Background(), request)
	if err != nil {
		return err
	}

	workId := response.OpcWorkRequestId
	return s.getRedisClusterFromWorkRequest(ctx, workId, tfresource.GetRetryPolicy(s.DisableNotFoundRetries, "redis"), oci_redis.ActionTypeUpdated, s.D.Timeout(schema.TimeoutUpdate))
}

func (s *RedisRedisClusterResourceCrud) convertToSecondaryCluster(ctx context.Context, primaryClusterID string) error {
	if err := s.GetWithContext(ctx); err != nil {
		return err
	}
	if s.Res.ClusterRole != oci_redis.RedisClusterClusterRoleStandalone {
		return fmt.Errorf("primary_cluster_id can only be added to a standalone cluster; current cluster role is %s", s.Res.ClusterRole)
	}

	request := oci_redis.ConvertToSecondaryClusterRequest{
		ConvertToSecondaryClusterDetails: oci_redis.ConvertToSecondaryClusterDetails{
			PrimaryClusterId: &primaryClusterID,
		},
	}
	id := s.D.Id()
	request.RedisClusterId = &id
	request.RequestMetadata.RetryPolicy = tfresource.GetRetryPolicy(s.DisableNotFoundRetries, "redis")

	response, err := s.Client.ConvertToSecondaryCluster(ctx, request)
	if err != nil {
		return err
	}

	return s.getRedisClusterFromWorkRequest(ctx, response.OpcWorkRequestId, tfresource.GetRetryPolicy(s.DisableNotFoundRetries, "redis"), oci_redis.ActionTypeUpdated, s.D.Timeout(schema.TimeoutUpdate))
}

func (s *RedisRedisClusterResourceCrud) convertToStandaloneCluster(ctx context.Context) error {
	if err := s.GetWithContext(ctx); err != nil {
		return err
	}
	if s.Res.ClusterRole != oci_redis.RedisClusterClusterRoleSecondary {
		return fmt.Errorf("primary_cluster_id can only be removed from a secondary cluster; current cluster role is %s", s.Res.ClusterRole)
	}

	request := oci_redis.ConvertToStandaloneClusterRequest{}
	id := s.D.Id()
	request.RedisClusterId = &id
	request.RequestMetadata.RetryPolicy = tfresource.GetRetryPolicy(s.DisableNotFoundRetries, "redis")

	response, err := s.Client.ConvertToStandaloneCluster(ctx, request)
	if err != nil {
		return err
	}

	return s.getRedisClusterFromWorkRequest(ctx, response.OpcWorkRequestId, tfresource.GetRetryPolicy(s.DisableNotFoundRetries, "redis"), oci_redis.ActionTypeUpdated, s.D.Timeout(schema.TimeoutUpdate))
}
