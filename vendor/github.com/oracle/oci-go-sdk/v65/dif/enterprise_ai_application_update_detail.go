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

// EnterpriseAiApplicationUpdateDetail Enterprise AI hosted application configuration to update. When a nested object is provided, omitted fields are not merged from the existing stack configuration. Fields with create defaults are defaulted before execution.
type EnterpriseAiApplicationUpdateDetail struct {
	InboundAuthConfig *EnterpriseAiInboundAuthConfigUpdateDetail `mandatory:"false" json:"inboundAuthConfig"`

	InboundNetworkingConfig *EnterpriseAiInboundNetworkingConfigUpdateDetail `mandatory:"false" json:"inboundNetworkingConfig"`

	OutboundNetworkingConfig *EnterpriseAiOutboundNetworkingConfigUpdateDetail `mandatory:"false" json:"outboundNetworkingConfig"`

	ScalingConfig *EnterpriseAiScalingConfig `mandatory:"false" json:"scalingConfig"`

	// Environment variables for the application runtime.
	EnvironmentVariables []EnterpriseAiEnvVarUpdateDetail `mandatory:"false" json:"environmentVariables"`

	// Storage bindings to be injected into the application through environment variables.
	StorageConfigs []EnterpriseAiStorageConfigUpdateDetail `mandatory:"false" json:"storageConfigs"`
}

func (m EnterpriseAiApplicationUpdateDetail) String() string {
	return common.PointerString(m)
}

// ValidateEnumValue returns an error when providing an unsupported enum value
// This function is being called during constructing API request process
// Not recommended for calling this function directly
func (m EnterpriseAiApplicationUpdateDetail) ValidateEnumValue() (bool, error) {
	errMessage := []string{}

	if len(errMessage) > 0 {
		return true, fmt.Errorf("%s", strings.Join(errMessage, "\n"))
	}
	return false, nil
}
