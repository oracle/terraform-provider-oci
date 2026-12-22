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

// PostgreSqlNetworkDetails Network configuration for the PostgreSql DB System.
type PostgreSqlNetworkDetails struct {

	// OCID of the private subnet in which the DB System is created. The subnet must not have IPv6 enabled.
	SubnetId *string `mandatory:"true" json:"subnetId"`

	// Private IPv4 address for the primary read/write endpoint. OCI assigns an available address when omitted.
	PrimaryDbEndpointPrivateIp *string `mandatory:"false" json:"primaryDbEndpointPrivateIp"`

	// Network Security Group OCIDs associated with the DB System.
	NsgIds []string `mandatory:"false" json:"nsgIds"`

	// Enables the reader endpoint. For a single-node DB System, connections are routed to the primary node.
	IsReaderEndpointEnabled *bool `mandatory:"false" json:"isReaderEndpointEnabled"`
}

func (m PostgreSqlNetworkDetails) String() string {
	return common.PointerString(m)
}

// ValidateEnumValue returns an error when providing an unsupported enum value
// This function is being called during constructing API request process
// Not recommended for calling this function directly
func (m PostgreSqlNetworkDetails) ValidateEnumValue() (bool, error) {
	errMessage := []string{}

	if len(errMessage) > 0 {
		return true, fmt.Errorf("%s", strings.Join(errMessage, "\n"))
	}
	return false, nil
}
