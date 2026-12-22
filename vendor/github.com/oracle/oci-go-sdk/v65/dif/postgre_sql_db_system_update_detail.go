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

// PostgreSqlDbSystemUpdateDetail Details to update an existing OCI Database with PostgreSql DB System.
type PostgreSqlDbSystemUpdateDetail struct {

	// Logical identifier of the existing PostgreSql DB System within the stack.
	InstanceId *string `mandatory:"true" json:"instanceId"`

	// New OCI PostgreSql shape. The shape must remain in the existing shape series.
	Shape *string `mandatory:"false" json:"shape"`

	// New OCPU count for each node. It is allowed only for flexible shapes, and the resulting compute configuration must be valid.
	InstanceOcpuCount *int `mandatory:"false" json:"instanceOcpuCount"`

	// New memory size in GB for each node. It is allowed only for flexible shapes, and the resulting compute configuration must be valid.
	InstanceMemorySizeInGBs *int `mandatory:"false" json:"instanceMemorySizeInGBs"`

	// New storage performance tier in IOPS. Values of 375000 or greater require at least 16 effective OCPUs.
	Iops *int64 `mandatory:"false" json:"iops"`

	NetworkDetails *PostgreSqlNetworkUpdateDetails `mandatory:"false" json:"networkDetails"`
}

func (m PostgreSqlDbSystemUpdateDetail) String() string {
	return common.PointerString(m)
}

// ValidateEnumValue returns an error when providing an unsupported enum value
// This function is being called during constructing API request process
// Not recommended for calling this function directly
func (m PostgreSqlDbSystemUpdateDetail) ValidateEnumValue() (bool, error) {
	errMessage := []string{}

	if len(errMessage) > 0 {
		return true, fmt.Errorf("%s", strings.Join(errMessage, "\n"))
	}
	return false, nil
}
