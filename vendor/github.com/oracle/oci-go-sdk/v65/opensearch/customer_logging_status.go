// Copyright (c) 2016, 2018, 2026, Oracle and/or its affiliates.  All rights reserved.
// This software is dual-licensed to you under the Universal Permissive License (UPL) 1.0 as shown at https://oss.oracle.com/licenses/upl or Apache License 2.0 as shown at http://www.apache.org/licenses/LICENSE-2.0. You may choose either license.
// Code generated. DO NOT EDIT.

// OpenSearch Service API
//
// The OpenSearch service API provides access to OCI Search Service with OpenSearch.
//

package opensearch

import (
	"strings"
)

// CustomerLoggingStatusEnum Enum with underlying type: string
type CustomerLoggingStatusEnum string

// Set of constants representing the allowable values for CustomerLoggingStatusEnum
const (
	CustomerLoggingStatusEnabled  CustomerLoggingStatusEnum = "ENABLED"
	CustomerLoggingStatusPaused   CustomerLoggingStatusEnum = "PAUSED"
	CustomerLoggingStatusDisabled CustomerLoggingStatusEnum = "DISABLED"
)

var mappingCustomerLoggingStatusEnum = map[string]CustomerLoggingStatusEnum{
	"ENABLED":  CustomerLoggingStatusEnabled,
	"PAUSED":   CustomerLoggingStatusPaused,
	"DISABLED": CustomerLoggingStatusDisabled,
}

var mappingCustomerLoggingStatusEnumLowerCase = map[string]CustomerLoggingStatusEnum{
	"enabled":  CustomerLoggingStatusEnabled,
	"paused":   CustomerLoggingStatusPaused,
	"disabled": CustomerLoggingStatusDisabled,
}

// GetCustomerLoggingStatusEnumValues Enumerates the set of values for CustomerLoggingStatusEnum
func GetCustomerLoggingStatusEnumValues() []CustomerLoggingStatusEnum {
	values := make([]CustomerLoggingStatusEnum, 0)
	for _, v := range mappingCustomerLoggingStatusEnum {
		values = append(values, v)
	}
	return values
}

// GetCustomerLoggingStatusEnumStringValues Enumerates the set of values in String for CustomerLoggingStatusEnum
func GetCustomerLoggingStatusEnumStringValues() []string {
	return []string{
		"ENABLED",
		"PAUSED",
		"DISABLED",
	}
}

// GetMappingCustomerLoggingStatusEnum performs case Insensitive comparison on enum value and return the desired enum
func GetMappingCustomerLoggingStatusEnum(val string) (CustomerLoggingStatusEnum, bool) {
	enum, ok := mappingCustomerLoggingStatusEnumLowerCase[strings.ToLower(val)]
	return enum, ok
}
