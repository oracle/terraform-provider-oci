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

// AutoscalingTarget Base type for a supported autoscaling target.
type AutoscalingTarget interface {
}

type autoscalingtarget struct {
	JsonData      []byte
	ScalingTarget string `json:"scalingTarget"`
}

// UnmarshalJSON unmarshals json
func (m *autoscalingtarget) UnmarshalJSON(data []byte) error {
	m.JsonData = data
	type Unmarshalerautoscalingtarget autoscalingtarget
	s := struct {
		Model Unmarshalerautoscalingtarget
	}{}
	err := json.Unmarshal(data, &s.Model)
	if err != nil {
		return err
	}
	m.ScalingTarget = s.Model.ScalingTarget

	return err
}

// UnmarshalPolymorphicJSON unmarshals polymorphic json
func (m *autoscalingtarget) UnmarshalPolymorphicJSON(data []byte) (interface{}, error) {

	if data == nil || string(data) == "null" {
		return nil, nil
	}

	var err error
	switch m.ScalingTarget {
	case "READ_REPLICAS":
		mm := ReadReplicasAutoscalingTarget{}
		err = json.Unmarshal(data, &mm)
		return mm, err
	default:
		common.Logf("Received unsupported enum value for AutoscalingTarget: %s.", m.ScalingTarget)
		return *m, nil
	}
}

func (m autoscalingtarget) String() string {
	return common.PointerString(m)
}

// ValidateEnumValue returns an error when providing an unsupported enum value
// This function is being called during constructing API request process
// Not recommended for calling this function directly
func (m autoscalingtarget) ValidateEnumValue() (bool, error) {
	errMessage := []string{}

	if len(errMessage) > 0 {
		return true, fmt.Errorf("%s", strings.Join(errMessage, "\n"))
	}
	return false, nil
}

// AutoscalingTargetScalingTargetEnum Enum with underlying type: string
type AutoscalingTargetScalingTargetEnum string

// Set of constants representing the allowable values for AutoscalingTargetScalingTargetEnum
const (
	AutoscalingTargetScalingTargetReadReplicas AutoscalingTargetScalingTargetEnum = "READ_REPLICAS"
)

var mappingAutoscalingTargetScalingTargetEnum = map[string]AutoscalingTargetScalingTargetEnum{
	"READ_REPLICAS": AutoscalingTargetScalingTargetReadReplicas,
}

var mappingAutoscalingTargetScalingTargetEnumLowerCase = map[string]AutoscalingTargetScalingTargetEnum{
	"read_replicas": AutoscalingTargetScalingTargetReadReplicas,
}

// GetAutoscalingTargetScalingTargetEnumValues Enumerates the set of values for AutoscalingTargetScalingTargetEnum
func GetAutoscalingTargetScalingTargetEnumValues() []AutoscalingTargetScalingTargetEnum {
	values := make([]AutoscalingTargetScalingTargetEnum, 0)
	for _, v := range mappingAutoscalingTargetScalingTargetEnum {
		values = append(values, v)
	}
	return values
}

// GetAutoscalingTargetScalingTargetEnumStringValues Enumerates the set of values in String for AutoscalingTargetScalingTargetEnum
func GetAutoscalingTargetScalingTargetEnumStringValues() []string {
	return []string{
		"READ_REPLICAS",
	}
}

// GetMappingAutoscalingTargetScalingTargetEnum performs case Insensitive comparison on enum value and return the desired enum
func GetMappingAutoscalingTargetScalingTargetEnum(val string) (AutoscalingTargetScalingTargetEnum, bool) {
	enum, ok := mappingAutoscalingTargetScalingTargetEnumLowerCase[strings.ToLower(val)]
	return enum, ok
}
