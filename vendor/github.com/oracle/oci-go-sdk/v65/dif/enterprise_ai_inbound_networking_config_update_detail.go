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

// EnterpriseAiInboundNetworkingConfigUpdateDetail The client-side inbound networking configuration to update for the Hosted Application.
type EnterpriseAiInboundNetworkingConfigUpdateDetail struct {

	// Inbounding from public or private endpoint.
	EndpointMode EndpointModeEnum `mandatory:"false" json:"endpointMode,omitempty"`

	// The OCID of Private Endpoint when endpointMode=Private.
	PrivateEndpointId *string `mandatory:"false" json:"privateEndpointId"`
}

func (m EnterpriseAiInboundNetworkingConfigUpdateDetail) String() string {
	return common.PointerString(m)
}

// ValidateEnumValue returns an error when providing an unsupported enum value
// This function is being called during constructing API request process
// Not recommended for calling this function directly
func (m EnterpriseAiInboundNetworkingConfigUpdateDetail) ValidateEnumValue() (bool, error) {
	errMessage := []string{}

	if _, ok := GetMappingEndpointModeEnum(string(m.EndpointMode)); !ok && m.EndpointMode != "" {
		errMessage = append(errMessage, fmt.Sprintf("unsupported enum value for EndpointMode: %s. Supported values are: %s.", m.EndpointMode, strings.Join(GetEndpointModeEnumStringValues(), ",")))
	}
	if len(errMessage) > 0 {
		return true, fmt.Errorf("%s", strings.Join(errMessage, "\n"))
	}
	return false, nil
}
