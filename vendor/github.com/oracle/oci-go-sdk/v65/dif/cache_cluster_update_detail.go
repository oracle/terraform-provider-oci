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

// CacheClusterUpdateDetail Mutable OCI Cache Cluster properties.
type CacheClusterUpdateDetail struct {

	// Identifier of the existing OCI Cache Cluster.
	InstanceId *string `mandatory:"true" json:"instanceId"`

	// OCI Cache software version.
	SoftwareVersion *string `mandatory:"false" json:"softwareVersion"`

	// Shard count for a SHARDED Cluster.
	ShardCount *int `mandatory:"false" json:"shardCount"`

	// Number of nodes per shard or Cluster, depending on clusterMode.
	NodeCount *int `mandatory:"false" json:"nodeCount"`

	// Memory in GB available to each node.
	NodeMemoryInGBs *float32 `mandatory:"false" json:"nodeMemoryInGBs"`

	// Optional network security group OCIDs for the Cluster.
	NsgIds []string `mandatory:"false" json:"nsgIds"`

	// Existing OCI Cache Config Set OCID. Only one of configSetId and configSetDetail can be provided.
	ConfigSetId *string `mandatory:"false" json:"configSetId"`

	// Inline replacement Config Set parameter values. Only one of configSetId and configSetDetail can be provided.
	ConfigSetDetail []CacheConfigSetDetail `mandatory:"false" json:"configSetDetail"`

	// Cache users to attach to this Cluster. Dependencies are attach-only during update.
	DifDependencies []DifDependencyDetails `mandatory:"false" json:"difDependencies"`
}

func (m CacheClusterUpdateDetail) String() string {
	return common.PointerString(m)
}

// ValidateEnumValue returns an error when providing an unsupported enum value
// This function is being called during constructing API request process
// Not recommended for calling this function directly
func (m CacheClusterUpdateDetail) ValidateEnumValue() (bool, error) {
	errMessage := []string{}

	if len(errMessage) > 0 {
		return true, fmt.Errorf("%s", strings.Join(errMessage, "\n"))
	}
	return false, nil
}
