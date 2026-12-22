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

// PostgreSqlDbSystemDetail Details to create a fresh OCI Database with PostgreSql DB System.
type PostgreSqlDbSystemDetail struct {

	// Logical identifier of the PostgreSql DB System within the stack.
	InstanceId *string `mandatory:"true" json:"instanceId"`

	// PostgreSql version supported by OCI in the selected region.
	DbVersion *string `mandatory:"true" json:"dbVersion"`

	// OCI PostgreSql shape returned by the ListShapes operation in the selected region.
	Shape *string `mandatory:"true" json:"shape"`

	// Storage performance in IOPS. Values of 375000 or greater require at least 16 OCPUs.
	Iops *int64 `mandatory:"true" json:"iops"`

	Credentials *PostgreSqlCredentials `mandatory:"true" json:"credentials"`

	NetworkDetails *PostgreSqlNetworkDetails `mandatory:"true" json:"networkDetails"`

	// OCID of a compatible PostgreSql configuration. OCI applies a compatible default configuration when omitted.
	ConfigId *string `mandatory:"false" json:"configId"`

	// Number of OCPUs allocated to each node. Required for flexible shapes and not allowed for fixed shapes.
	InstanceOcpuCount *int `mandatory:"false" json:"instanceOcpuCount"`

	// Memory in GB allocated to each node. Required for flexible shapes and not allowed for fixed shapes.
	InstanceMemorySizeInGBs *int `mandatory:"false" json:"instanceMemorySizeInGBs"`

	// Number of database nodes. One node is primary and additional nodes are read replicas.
	NodeCount *int `mandatory:"false" json:"nodeCount"`

	// Optional node details. When provided, the number of entries must match nodeCount.
	NodeDetails []PostgreSqlNodeDetail `mandatory:"false" json:"nodeDetails"`
}

func (m PostgreSqlDbSystemDetail) String() string {
	return common.PointerString(m)
}

// ValidateEnumValue returns an error when providing an unsupported enum value
// This function is being called during constructing API request process
// Not recommended for calling this function directly
func (m PostgreSqlDbSystemDetail) ValidateEnumValue() (bool, error) {
	errMessage := []string{}

	if len(errMessage) > 0 {
		return true, fmt.Errorf("%s", strings.Join(errMessage, "\n"))
	}
	return false, nil
}
