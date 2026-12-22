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

// DataSourceTypeEnum Enum with underlying type: string
type DataSourceTypeEnum string

// Set of constants representing the allowable values for DataSourceTypeEnum
const (
	DataSourceTypeStructured   DataSourceTypeEnum = "STRUCTURED"
	DataSourceTypeUnstructured DataSourceTypeEnum = "UNSTRUCTURED"
)

var mappingDataSourceTypeEnum = map[string]DataSourceTypeEnum{
	"STRUCTURED":   DataSourceTypeStructured,
	"UNSTRUCTURED": DataSourceTypeUnstructured,
}

var mappingDataSourceTypeEnumLowerCase = map[string]DataSourceTypeEnum{
	"structured":   DataSourceTypeStructured,
	"unstructured": DataSourceTypeUnstructured,
}

// GetDataSourceTypeEnumValues Enumerates the set of values for DataSourceTypeEnum
func GetDataSourceTypeEnumValues() []DataSourceTypeEnum {
	values := make([]DataSourceTypeEnum, 0)
	for _, v := range mappingDataSourceTypeEnum {
		values = append(values, v)
	}
	return values
}

// GetDataSourceTypeEnumStringValues Enumerates the set of values in String for DataSourceTypeEnum
func GetDataSourceTypeEnumStringValues() []string {
	return []string{
		"STRUCTURED",
		"UNSTRUCTURED",
	}
}

// GetMappingDataSourceTypeEnum performs case Insensitive comparison on enum value and return the desired enum
func GetMappingDataSourceTypeEnum(val string) (DataSourceTypeEnum, bool) {
	enum, ok := mappingDataSourceTypeEnumLowerCase[strings.ToLower(val)]
	return enum, ok
}
