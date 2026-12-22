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

// EnterpriseAiOutboundNetworkingConfigUpdateDetail Outbound networking configuration to update.
type EnterpriseAiOutboundNetworkingConfigUpdateDetail struct {

	// Outbounding to managed internet or customer network.
	NetworkMode NetworkModeEnum `mandatory:"false" json:"networkMode,omitempty"`

	// OCID of customer subnet when networkMode=Custom.
	CustomSubnetId *string `mandatory:"false" json:"customSubnetId"`

	// A list of the OCIDs of the network security groups that the private endpoint's VNIC belongs to.
	NsgIds []string `mandatory:"false" json:"nsgIds"`
}

func (m EnterpriseAiOutboundNetworkingConfigUpdateDetail) String() string {
	return common.PointerString(m)
}

// ValidateEnumValue returns an error when providing an unsupported enum value
// This function is being called during constructing API request process
// Not recommended for calling this function directly
func (m EnterpriseAiOutboundNetworkingConfigUpdateDetail) ValidateEnumValue() (bool, error) {
	errMessage := []string{}

	if _, ok := GetMappingNetworkModeEnum(string(m.NetworkMode)); !ok && m.NetworkMode != "" {
		errMessage = append(errMessage, fmt.Sprintf("unsupported enum value for NetworkMode: %s. Supported values are: %s.", m.NetworkMode, strings.Join(GetNetworkModeEnumStringValues(), ",")))
	}
	if len(errMessage) > 0 {
		return true, fmt.Errorf("%s", strings.Join(errMessage, "\n"))
	}
	return false, nil
}
