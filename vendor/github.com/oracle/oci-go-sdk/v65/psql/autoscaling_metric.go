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
	"fmt"
	"github.com/oracle/oci-go-sdk/v65/common"
	"strings"
)

// AutoscalingMetric A service-defined read replica metric evaluated by a threshold autoscaling policy.
type AutoscalingMetric struct {

	// The source of the autoscaling metric.
	Source AutoscalingMetricSourceEnum `mandatory:"true" json:"source"`

	// The predefined read replica metric evaluated by the threshold policy.
	Name AutoscalingMetricNameEnum `mandatory:"true" json:"name"`
}

func (m AutoscalingMetric) String() string {
	return common.PointerString(m)
}

// ValidateEnumValue returns an error when providing an unsupported enum value
// This function is being called during constructing API request process
// Not recommended for calling this function directly
func (m AutoscalingMetric) ValidateEnumValue() (bool, error) {
	errMessage := []string{}
	if _, ok := GetMappingAutoscalingMetricSourceEnum(string(m.Source)); !ok && m.Source != "" {
		errMessage = append(errMessage, fmt.Sprintf("unsupported enum value for Source: %s. Supported values are: %s.", m.Source, strings.Join(GetAutoscalingMetricSourceEnumStringValues(), ",")))
	}
	if _, ok := GetMappingAutoscalingMetricNameEnum(string(m.Name)); !ok && m.Name != "" {
		errMessage = append(errMessage, fmt.Sprintf("unsupported enum value for Name: %s. Supported values are: %s.", m.Name, strings.Join(GetAutoscalingMetricNameEnumStringValues(), ",")))
	}

	if len(errMessage) > 0 {
		return true, fmt.Errorf("%s", strings.Join(errMessage, "\n"))
	}
	return false, nil
}

// AutoscalingMetricSourceEnum Enum with underlying type: string
type AutoscalingMetricSourceEnum string

// Set of constants representing the allowable values for AutoscalingMetricSourceEnum
const (
	AutoscalingMetricSourcePredefined AutoscalingMetricSourceEnum = "PREDEFINED"
)

var mappingAutoscalingMetricSourceEnum = map[string]AutoscalingMetricSourceEnum{
	"PREDEFINED": AutoscalingMetricSourcePredefined,
}

var mappingAutoscalingMetricSourceEnumLowerCase = map[string]AutoscalingMetricSourceEnum{
	"predefined": AutoscalingMetricSourcePredefined,
}

// GetAutoscalingMetricSourceEnumValues Enumerates the set of values for AutoscalingMetricSourceEnum
func GetAutoscalingMetricSourceEnumValues() []AutoscalingMetricSourceEnum {
	values := make([]AutoscalingMetricSourceEnum, 0)
	for _, v := range mappingAutoscalingMetricSourceEnum {
		values = append(values, v)
	}
	return values
}

// GetAutoscalingMetricSourceEnumStringValues Enumerates the set of values in String for AutoscalingMetricSourceEnum
func GetAutoscalingMetricSourceEnumStringValues() []string {
	return []string{
		"PREDEFINED",
	}
}

// GetMappingAutoscalingMetricSourceEnum performs case Insensitive comparison on enum value and return the desired enum
func GetMappingAutoscalingMetricSourceEnum(val string) (AutoscalingMetricSourceEnum, bool) {
	enum, ok := mappingAutoscalingMetricSourceEnumLowerCase[strings.ToLower(val)]
	return enum, ok
}

// AutoscalingMetricNameEnum Enum with underlying type: string
type AutoscalingMetricNameEnum string

// Set of constants representing the allowable values for AutoscalingMetricNameEnum
const (
	AutoscalingMetricNameCpuUtilization      AutoscalingMetricNameEnum = "CPU_UTILIZATION"
	AutoscalingMetricNameDatabaseConnections AutoscalingMetricNameEnum = "DATABASE_CONNECTIONS"
)

var mappingAutoscalingMetricNameEnum = map[string]AutoscalingMetricNameEnum{
	"CPU_UTILIZATION":      AutoscalingMetricNameCpuUtilization,
	"DATABASE_CONNECTIONS": AutoscalingMetricNameDatabaseConnections,
}

var mappingAutoscalingMetricNameEnumLowerCase = map[string]AutoscalingMetricNameEnum{
	"cpu_utilization":      AutoscalingMetricNameCpuUtilization,
	"database_connections": AutoscalingMetricNameDatabaseConnections,
}

// GetAutoscalingMetricNameEnumValues Enumerates the set of values for AutoscalingMetricNameEnum
func GetAutoscalingMetricNameEnumValues() []AutoscalingMetricNameEnum {
	values := make([]AutoscalingMetricNameEnum, 0)
	for _, v := range mappingAutoscalingMetricNameEnum {
		values = append(values, v)
	}
	return values
}

// GetAutoscalingMetricNameEnumStringValues Enumerates the set of values in String for AutoscalingMetricNameEnum
func GetAutoscalingMetricNameEnumStringValues() []string {
	return []string{
		"CPU_UTILIZATION",
		"DATABASE_CONNECTIONS",
	}
}

// GetMappingAutoscalingMetricNameEnum performs case Insensitive comparison on enum value and return the desired enum
func GetMappingAutoscalingMetricNameEnum(val string) (AutoscalingMetricNameEnum, bool) {
	enum, ok := mappingAutoscalingMetricNameEnumLowerCase[strings.ToLower(val)]
	return enum, ok
}
