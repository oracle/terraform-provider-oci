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

// EnterpriseAiScalingConfig The auto scaling configuration for the Hosted Application.
type EnterpriseAiScalingConfig struct {

	// Maximum number of replicas allowed. Must be greater than or equal to minReplica.
	MaxReplica *int `mandatory:"false" json:"maxReplica"`

	// Minimum number of replicas to keep running. Must be less than or equal to maxReplica.
	MinReplica *int `mandatory:"false" json:"minReplica"`

	// Scaling type for application.
	ScalingType ScalingTypeEnum `mandatory:"false" json:"scalingType,omitempty"`

	// Number of simultaneous requests that can be processed by each replica.
	TargetConcurrencyThreshold *int `mandatory:"false" json:"targetConcurrencyThreshold"`

	// Scale up if average CPU utilization exceeds this threshold.
	TargetCpuThreshold *int `mandatory:"false" json:"targetCpuThreshold"`

	// Scale up if average memory utilization exceeds this threshold.
	TargetMemoryThreshold *int `mandatory:"false" json:"targetMemoryThreshold"`

	// Requests-per-second per replica of an application.
	TargetRpsThreshold *int `mandatory:"false" json:"targetRpsThreshold"`
}

func (m EnterpriseAiScalingConfig) String() string {
	return common.PointerString(m)
}

// ValidateEnumValue returns an error when providing an unsupported enum value
// This function is being called during constructing API request process
// Not recommended for calling this function directly
func (m EnterpriseAiScalingConfig) ValidateEnumValue() (bool, error) {
	errMessage := []string{}

	if _, ok := GetMappingScalingTypeEnum(string(m.ScalingType)); !ok && m.ScalingType != "" {
		errMessage = append(errMessage, fmt.Sprintf("unsupported enum value for ScalingType: %s. Supported values are: %s.", m.ScalingType, strings.Join(GetScalingTypeEnumStringValues(), ",")))
	}
	if len(errMessage) > 0 {
		return true, fmt.Errorf("%s", strings.Join(errMessage, "\n"))
	}
	return false, nil
}
