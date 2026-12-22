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

// AidpCatalogSourceTypeEnum Enum with underlying type: string
type AidpCatalogSourceTypeEnum string

// Set of constants representing the allowable values for AidpCatalogSourceTypeEnum
const (
	AidpCatalogSourceTypeAlh AidpCatalogSourceTypeEnum = "ALH"
)

var mappingAidpCatalogSourceTypeEnum = map[string]AidpCatalogSourceTypeEnum{
	"ALH": AidpCatalogSourceTypeAlh,
}

var mappingAidpCatalogSourceTypeEnumLowerCase = map[string]AidpCatalogSourceTypeEnum{
	"alh": AidpCatalogSourceTypeAlh,
}

// GetAidpCatalogSourceTypeEnumValues Enumerates the set of values for AidpCatalogSourceTypeEnum
func GetAidpCatalogSourceTypeEnumValues() []AidpCatalogSourceTypeEnum {
	values := make([]AidpCatalogSourceTypeEnum, 0)
	for _, v := range mappingAidpCatalogSourceTypeEnum {
		values = append(values, v)
	}
	return values
}

// GetAidpCatalogSourceTypeEnumStringValues Enumerates the set of values in String for AidpCatalogSourceTypeEnum
func GetAidpCatalogSourceTypeEnumStringValues() []string {
	return []string{
		"ALH",
	}
}

// GetMappingAidpCatalogSourceTypeEnum performs case Insensitive comparison on enum value and return the desired enum
func GetMappingAidpCatalogSourceTypeEnum(val string) (AidpCatalogSourceTypeEnum, bool) {
	enum, ok := mappingAidpCatalogSourceTypeEnumLowerCase[strings.ToLower(val)]
	return enum, ok
}
