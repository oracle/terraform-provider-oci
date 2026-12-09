// Copyright (c) 2016, 2018, 2026, Oracle and/or its affiliates.  All rights reserved.
// This software is dual-licensed to you under the Universal Permissive License (UPL) 1.0 as shown at https://oss.oracle.com/licenses/upl or Apache License 2.0 as shown at http://www.apache.org/licenses/LICENSE-2.0. You may choose either license.
// Code generated. DO NOT EDIT.

// PGSQL Control Plane API
//
// Use the OCI Database with PostgreSQL API to manage resources such as database systems, database nodes, backups, and configurations.
// For information, see the user guide documentation for the service (https://docs.oracle.com/iaas/Content/postgresql/home.htm).
//

package psql

import (
	"encoding/json"
	"fmt"
	"github.com/oracle/oci-go-sdk/v65/common"
	"strings"
)

// AutoscalingPolicyDetails A threshold or scheduled autoscaling policy for a scaling target.
type AutoscalingPolicyDetails interface {

	// A user-friendly name for the autoscaling policy.
	GetDisplayName() *string

	// Specifies whether this target policy is evaluated. The policy is effective only when
	// both this value and the parent autoscaling policy's isEnabled value are true.
	GetIsEnabled() *bool
}

type autoscalingpolicydetails struct {
	JsonData    []byte
	DisplayName *string `mandatory:"true" json:"displayName"`
	IsEnabled   *bool   `mandatory:"true" json:"isEnabled"`
	PolicyType  string  `json:"policyType"`
}

// UnmarshalJSON unmarshals json
func (m *autoscalingpolicydetails) UnmarshalJSON(data []byte) error {
	m.JsonData = data
	type Unmarshalerautoscalingpolicydetails autoscalingpolicydetails
	s := struct {
		Model Unmarshalerautoscalingpolicydetails
	}{}
	err := json.Unmarshal(data, &s.Model)
	if err != nil {
		return err
	}
	m.DisplayName = s.Model.DisplayName
	m.IsEnabled = s.Model.IsEnabled
	m.PolicyType = s.Model.PolicyType

	return err
}

// UnmarshalPolymorphicJSON unmarshals polymorphic json
func (m *autoscalingpolicydetails) UnmarshalPolymorphicJSON(data []byte) (interface{}, error) {

	if data == nil || string(data) == "null" {
		return nil, nil
	}

	var err error
	switch m.PolicyType {
	case "THRESHOLD":
		mm := ThresholdAutoscalingPolicy{}
		err = json.Unmarshal(data, &mm)
		return mm, err
	case "SCHEDULED":
		mm := ScheduledAutoscalingPolicy{}
		err = json.Unmarshal(data, &mm)
		return mm, err
	default:
		common.Logf("Received unsupported enum value for AutoscalingPolicyDetails: %s.", m.PolicyType)
		return *m, nil
	}
}

// GetDisplayName returns DisplayName
func (m autoscalingpolicydetails) GetDisplayName() *string {
	return m.DisplayName
}

// GetIsEnabled returns IsEnabled
func (m autoscalingpolicydetails) GetIsEnabled() *bool {
	return m.IsEnabled
}

func (m autoscalingpolicydetails) String() string {
	return common.PointerString(m)
}

// ValidateEnumValue returns an error when providing an unsupported enum value
// This function is being called during constructing API request process
// Not recommended for calling this function directly
func (m autoscalingpolicydetails) ValidateEnumValue() (bool, error) {
	errMessage := []string{}

	if len(errMessage) > 0 {
		return true, fmt.Errorf("%s", strings.Join(errMessage, "\n"))
	}
	return false, nil
}

// AutoscalingPolicyDetailsPolicyTypeEnum Enum with underlying type: string
type AutoscalingPolicyDetailsPolicyTypeEnum string

// Set of constants representing the allowable values for AutoscalingPolicyDetailsPolicyTypeEnum
const (
	AutoscalingPolicyDetailsPolicyTypeThreshold AutoscalingPolicyDetailsPolicyTypeEnum = "THRESHOLD"
	AutoscalingPolicyDetailsPolicyTypeScheduled AutoscalingPolicyDetailsPolicyTypeEnum = "SCHEDULED"
)

var mappingAutoscalingPolicyDetailsPolicyTypeEnum = map[string]AutoscalingPolicyDetailsPolicyTypeEnum{
	"THRESHOLD": AutoscalingPolicyDetailsPolicyTypeThreshold,
	"SCHEDULED": AutoscalingPolicyDetailsPolicyTypeScheduled,
}

var mappingAutoscalingPolicyDetailsPolicyTypeEnumLowerCase = map[string]AutoscalingPolicyDetailsPolicyTypeEnum{
	"threshold": AutoscalingPolicyDetailsPolicyTypeThreshold,
	"scheduled": AutoscalingPolicyDetailsPolicyTypeScheduled,
}

// GetAutoscalingPolicyDetailsPolicyTypeEnumValues Enumerates the set of values for AutoscalingPolicyDetailsPolicyTypeEnum
func GetAutoscalingPolicyDetailsPolicyTypeEnumValues() []AutoscalingPolicyDetailsPolicyTypeEnum {
	values := make([]AutoscalingPolicyDetailsPolicyTypeEnum, 0)
	for _, v := range mappingAutoscalingPolicyDetailsPolicyTypeEnum {
		values = append(values, v)
	}
	return values
}

// GetAutoscalingPolicyDetailsPolicyTypeEnumStringValues Enumerates the set of values in String for AutoscalingPolicyDetailsPolicyTypeEnum
func GetAutoscalingPolicyDetailsPolicyTypeEnumStringValues() []string {
	return []string{
		"THRESHOLD",
		"SCHEDULED",
	}
}

// GetMappingAutoscalingPolicyDetailsPolicyTypeEnum performs case Insensitive comparison on enum value and return the desired enum
func GetMappingAutoscalingPolicyDetailsPolicyTypeEnum(val string) (AutoscalingPolicyDetailsPolicyTypeEnum, bool) {
	enum, ok := mappingAutoscalingPolicyDetailsPolicyTypeEnumLowerCase[strings.ToLower(val)]
	return enum, ok
}
