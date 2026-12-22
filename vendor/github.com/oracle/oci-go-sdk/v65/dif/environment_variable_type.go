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

// EnvironmentVariableTypeEnum Enum with underlying type: string
type EnvironmentVariableTypeEnum string

// Set of constants representing the allowable values for EnvironmentVariableTypeEnum
const (
	EnvironmentVariableTypePlaintext EnvironmentVariableTypeEnum = "PLAINTEXT"
	EnvironmentVariableTypeVault     EnvironmentVariableTypeEnum = "VAULT"
)

var mappingEnvironmentVariableTypeEnum = map[string]EnvironmentVariableTypeEnum{
	"PLAINTEXT": EnvironmentVariableTypePlaintext,
	"VAULT":     EnvironmentVariableTypeVault,
}

var mappingEnvironmentVariableTypeEnumLowerCase = map[string]EnvironmentVariableTypeEnum{
	"plaintext": EnvironmentVariableTypePlaintext,
	"vault":     EnvironmentVariableTypeVault,
}

// GetEnvironmentVariableTypeEnumValues Enumerates the set of values for EnvironmentVariableTypeEnum
func GetEnvironmentVariableTypeEnumValues() []EnvironmentVariableTypeEnum {
	values := make([]EnvironmentVariableTypeEnum, 0)
	for _, v := range mappingEnvironmentVariableTypeEnum {
		values = append(values, v)
	}
	return values
}

// GetEnvironmentVariableTypeEnumStringValues Enumerates the set of values in String for EnvironmentVariableTypeEnum
func GetEnvironmentVariableTypeEnumStringValues() []string {
	return []string{
		"PLAINTEXT",
		"VAULT",
	}
}

// GetMappingEnvironmentVariableTypeEnum performs case Insensitive comparison on enum value and return the desired enum
func GetMappingEnvironmentVariableTypeEnum(val string) (EnvironmentVariableTypeEnum, bool) {
	enum, ok := mappingEnvironmentVariableTypeEnumLowerCase[strings.ToLower(val)]
	return enum, ok
}
