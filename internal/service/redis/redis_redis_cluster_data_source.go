// Copyright (c) 2017, 2024, Oracle and/or its affiliates. All rights reserved.
// Licensed under the Mozilla Public License v2.0

package redis

import (
	"context"

	"github.com/hashicorp/terraform-plugin-sdk/v2/diag"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	oci_redis "github.com/oracle/oci-go-sdk/v65/redis"

	"github.com/oracle/terraform-provider-oci/internal/client"
	"github.com/oracle/terraform-provider-oci/internal/tfresource"
)

func RedisRedisClusterDataSource() *schema.Resource {
	fieldMap := make(map[string]*schema.Schema)
	fieldMap["redis_cluster_id"] = &schema.Schema{
		Type:     schema.TypeString,
		Required: true,
	}
	return tfresource.GetSingularDataSourceItemSchemaWithContext(RedisRedisClusterResource(), fieldMap, readSingularRedisRedisClusterWithContext)
}

func readSingularRedisRedisClusterWithContext(ctx context.Context, d *schema.ResourceData, m interface{}) diag.Diagnostics {
	sync := &RedisRedisClusterDataSourceCrud{}
	sync.D = d
	sync.Client = m.(*client.OracleClients).RedisClusterClient()

	return tfresource.HandleDiagError(m, tfresource.ReadResourceWithContext(ctx, sync))
}

type RedisRedisClusterDataSourceCrud struct {
	D      *schema.ResourceData
	Client *oci_redis.RedisClusterClient
	Res    *oci_redis.GetRedisClusterResponse
}

func (s *RedisRedisClusterDataSourceCrud) VoidState() {
	s.D.SetId("")
}

func (s *RedisRedisClusterDataSourceCrud) GetWithContext(ctx context.Context) error {
	request := oci_redis.GetRedisClusterRequest{}

	if redisClusterId, ok := s.D.GetOkExists("redis_cluster_id"); ok {
		tmp := redisClusterId.(string)
		request.RedisClusterId = &tmp
	}

	request.RequestMetadata.RetryPolicy = tfresource.GetRetryPolicy(false, "redis")

	response, err := s.Client.GetRedisCluster(ctx, request)
	if err != nil {
		return err
	}

	s.Res = &response
	return nil
}

func (s *RedisRedisClusterDataSourceCrud) SetData() error {
	if s.Res == nil {
		return nil
	}

	s.D.SetId(*s.Res.Id)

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

	s.D.Set("nsg_ids", s.Res.NsgIds)

	if s.Res.OciCacheConfigSetId != nil {
		s.D.Set("oci_cache_config_set_id", *s.Res.OciCacheConfigSetId)
	}

	if s.Res.PrimaryClusterId != nil {
		s.D.Set("primary_cluster_id", *s.Res.PrimaryClusterId)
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
		s.D.Set("security_attributes", tfresource.SecurityAttributesToMap(s.Res.SecurityAttributes))
	} else {
		s.D.Set("security_attributes", nil)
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
