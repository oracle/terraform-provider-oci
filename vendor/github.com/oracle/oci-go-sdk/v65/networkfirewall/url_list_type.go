// Copyright (c) 2016, 2018, 2026, Oracle and/or its affiliates.  All rights reserved.
// This software is dual-licensed to you under the Universal Permissive License (UPL) 1.0 as shown at https://oss.oracle.com/licenses/upl or Apache License 2.0 as shown at http://www.apache.org/licenses/LICENSE-2.0. You may choose either license.
// Code generated. DO NOT EDIT.

// Network Firewall API
//
// Use the Network Firewall API to create network firewalls and configure policies that regulates network traffic in and across VCNs. For more information, see Overview of Network Firewall (https://docs.oracle.com/iaas/Content/network-firewall/overview.htm).
//

package networkfirewall

import (
	"strings"
)

// UrlListTypeEnum Enum with underlying type: string
type UrlListTypeEnum string

// Set of constants representing the allowable values for UrlListTypeEnum
const (
	UrlListTypeCustom     UrlListTypeEnum = "CUSTOM"
	UrlListTypePredefined UrlListTypeEnum = "PREDEFINED"
)

var mappingUrlListTypeEnum = map[string]UrlListTypeEnum{
	"CUSTOM":     UrlListTypeCustom,
	"PREDEFINED": UrlListTypePredefined,
}

var mappingUrlListTypeEnumLowerCase = map[string]UrlListTypeEnum{
	"custom":     UrlListTypeCustom,
	"predefined": UrlListTypePredefined,
}

// GetUrlListTypeEnumValues Enumerates the set of values for UrlListTypeEnum
func GetUrlListTypeEnumValues() []UrlListTypeEnum {
	values := make([]UrlListTypeEnum, 0)
	for _, v := range mappingUrlListTypeEnum {
		values = append(values, v)
	}
	return values
}

// GetUrlListTypeEnumStringValues Enumerates the set of values in String for UrlListTypeEnum
func GetUrlListTypeEnumStringValues() []string {
	return []string{
		"CUSTOM",
		"PREDEFINED",
	}
}

// GetMappingUrlListTypeEnum performs case Insensitive comparison on enum value and return the desired enum
func GetMappingUrlListTypeEnum(val string) (UrlListTypeEnum, bool) {
	enum, ok := mappingUrlListTypeEnumLowerCase[strings.ToLower(val)]
	return enum, ok
}
