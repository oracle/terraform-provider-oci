// Copyright (c) 2016, 2018, 2026, Oracle and/or its affiliates.  All rights reserved.
// This software is dual-licensed to you under the Universal Permissive License (UPL) 1.0 as shown at https://oss.oracle.com/licenses/upl or Apache License 2.0 as shown at http://www.apache.org/licenses/LICENSE-2.0. You may choose either license.
// Code generated. DO NOT EDIT.

// DataIntelligences Control Plane API
//
// Use the DataIntelligences Control Plane API to manage dataIntelligences.
//

package dif

import (
	"strings"
)

// ScalingTypeEnum Enum with underlying type: string
type ScalingTypeEnum string

// Set of constants representing the allowable values for ScalingTypeEnum
const (
	ScalingTypeCpu               ScalingTypeEnum = "CPU"
	ScalingTypeMemory            ScalingTypeEnum = "MEMORY"
	ScalingTypeConcurrency       ScalingTypeEnum = "CONCURRENCY"
	ScalingTypeRequestsPerSecond ScalingTypeEnum = "REQUESTS_PER_SECOND"
)

var mappingScalingTypeEnum = map[string]ScalingTypeEnum{
	"CPU":                 ScalingTypeCpu,
	"MEMORY":              ScalingTypeMemory,
	"CONCURRENCY":         ScalingTypeConcurrency,
	"REQUESTS_PER_SECOND": ScalingTypeRequestsPerSecond,
}

var mappingScalingTypeEnumLowerCase = map[string]ScalingTypeEnum{
	"cpu":                 ScalingTypeCpu,
	"memory":              ScalingTypeMemory,
	"concurrency":         ScalingTypeConcurrency,
	"requests_per_second": ScalingTypeRequestsPerSecond,
}

// GetScalingTypeEnumValues Enumerates the set of values for ScalingTypeEnum
func GetScalingTypeEnumValues() []ScalingTypeEnum {
	values := make([]ScalingTypeEnum, 0)
	for _, v := range mappingScalingTypeEnum {
		values = append(values, v)
	}
	return values
}

// GetScalingTypeEnumStringValues Enumerates the set of values in String for ScalingTypeEnum
func GetScalingTypeEnumStringValues() []string {
	return []string{
		"CPU",
		"MEMORY",
		"CONCURRENCY",
		"REQUESTS_PER_SECOND",
	}
}

// GetMappingScalingTypeEnum performs case Insensitive comparison on enum value and return the desired enum
func GetMappingScalingTypeEnum(val string) (ScalingTypeEnum, bool) {
	enum, ok := mappingScalingTypeEnumLowerCase[strings.ToLower(val)]
	return enum, ok
}
