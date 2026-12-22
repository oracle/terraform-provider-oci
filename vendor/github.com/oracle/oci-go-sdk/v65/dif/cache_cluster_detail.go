// Copyright (c) 2016, 2018, 2026, Oracle and/or its affiliates.  All rights reserved.
// This software is dual-licensed to you under the Universal Permissive License (UPL) 1.0 as shown at https://oss.oracle.com/licenses/upl or Apache License 2.0 as shown at http://www.apache.org/licenses/LICENSE-2.0. You may choose either license.
// Code generated. DO NOT EDIT.

// DataIntelligences Control Plane API
//
// Use the DataIntelligences Control Plane API to manage dataIntelligences.
//

package dif

import (
	"fmt"
	"github.com/oracle/oci-go-sdk/v65/common"
	"strings"
)

// CacheClusterDetail OCI Cache Cluster definition.
type CacheClusterDetail struct {

	// Identifier for the OCI Cache Cluster.
	InstanceId *string `mandatory:"true" json:"instanceId"`

	// OCI Cache software version.
	SoftwareVersion *string `mandatory:"true" json:"softwareVersion"`

	// OCI Cache cluster topology mode.
	ClusterMode CacheClusterModeEnum `mandatory:"true" json:"clusterMode"`

	// Number of nodes per shard or Cluster, depending on clusterMode.
	NodeCount *int `mandatory:"true" json:"nodeCount"`

	// Memory in GB available to each node.
	NodeMemoryInGBs *float32 `mandatory:"true" json:"nodeMemoryInGBs"`

	// OCID of the subnet for OCI Cache Cluster nodes.
	SubnetId *string `mandatory:"true" json:"subnetId"`

	// Required for SHARDED Cluster mode and not allowed for NONSHARDED Cluster mode.
	ShardCount *int `mandatory:"false" json:"shardCount"`

	// Optional network security group OCIDs for the Cluster.
	NsgIds []string `mandatory:"false" json:"nsgIds"`

	// Existing OCI Cache Config Set OCID. Only one of configSetId and configSetDetail can be provided.
	ConfigSetId *string `mandatory:"false" json:"configSetId"`

	// Inline Config Set parameter values. Only one of configSetId and configSetDetail can be provided.
	ConfigSetDetail []CacheConfigSetDetail `mandatory:"false" json:"configSetDetail"`

	// Cache users to attach to this Cluster.
	DifDependencies []DifDependencyDetails `mandatory:"false" json:"difDependencies"`
}

func (m CacheClusterDetail) String() string {
	return common.PointerString(m)
}

// ValidateEnumValue returns an error when providing an unsupported enum value
// This function is being called during constructing API request process
// Not recommended for calling this function directly
func (m CacheClusterDetail) ValidateEnumValue() (bool, error) {
	errMessage := []string{}
	if _, ok := GetMappingCacheClusterModeEnum(string(m.ClusterMode)); !ok && m.ClusterMode != "" {
		errMessage = append(errMessage, fmt.Sprintf("unsupported enum value for ClusterMode: %s. Supported values are: %s.", m.ClusterMode, strings.Join(GetCacheClusterModeEnumStringValues(), ",")))
	}

	if len(errMessage) > 0 {
		return true, fmt.Errorf("%s", strings.Join(errMessage, "\n"))
	}
	return false, nil
}
