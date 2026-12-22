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

// UrlFilteringActionTypeEnum Enum with underlying type: string
type UrlFilteringActionTypeEnum string

// Set of constants representing the allowable values for UrlFilteringActionTypeEnum
const (
	UrlFilteringActionTypeAllow UrlFilteringActionTypeEnum = "ALLOW"
	UrlFilteringActionTypeAlert UrlFilteringActionTypeEnum = "ALERT"
	UrlFilteringActionTypeBlock UrlFilteringActionTypeEnum = "BLOCK"
)

var mappingUrlFilteringActionTypeEnum = map[string]UrlFilteringActionTypeEnum{
	"ALLOW": UrlFilteringActionTypeAllow,
	"ALERT": UrlFilteringActionTypeAlert,
	"BLOCK": UrlFilteringActionTypeBlock,
}

var mappingUrlFilteringActionTypeEnumLowerCase = map[string]UrlFilteringActionTypeEnum{
	"allow": UrlFilteringActionTypeAllow,
	"alert": UrlFilteringActionTypeAlert,
	"block": UrlFilteringActionTypeBlock,
}

// GetUrlFilteringActionTypeEnumValues Enumerates the set of values for UrlFilteringActionTypeEnum
func GetUrlFilteringActionTypeEnumValues() []UrlFilteringActionTypeEnum {
	values := make([]UrlFilteringActionTypeEnum, 0)
	for _, v := range mappingUrlFilteringActionTypeEnum {
		values = append(values, v)
	}
	return values
}

// GetUrlFilteringActionTypeEnumStringValues Enumerates the set of values in String for UrlFilteringActionTypeEnum
func GetUrlFilteringActionTypeEnumStringValues() []string {
	return []string{
		"ALLOW",
		"ALERT",
		"BLOCK",
	}
}

// GetMappingUrlFilteringActionTypeEnum performs case Insensitive comparison on enum value and return the desired enum
func GetMappingUrlFilteringActionTypeEnum(val string) (UrlFilteringActionTypeEnum, bool) {
	enum, ok := mappingUrlFilteringActionTypeEnumLowerCase[strings.ToLower(val)]
	return enum, ok
}
