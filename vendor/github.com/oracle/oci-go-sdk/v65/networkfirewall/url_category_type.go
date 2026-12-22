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

// UrlCategoryTypeEnum Enum with underlying type: string
type UrlCategoryTypeEnum string

// Set of constants representing the allowable values for UrlCategoryTypeEnum
const (
	UrlCategoryTypeUrlList            UrlCategoryTypeEnum = "URL_LIST"
	UrlCategoryTypePreDefinedCategory UrlCategoryTypeEnum = "PRE_DEFINED_CATEGORY"
)

var mappingUrlCategoryTypeEnum = map[string]UrlCategoryTypeEnum{
	"URL_LIST":             UrlCategoryTypeUrlList,
	"PRE_DEFINED_CATEGORY": UrlCategoryTypePreDefinedCategory,
}

var mappingUrlCategoryTypeEnumLowerCase = map[string]UrlCategoryTypeEnum{
	"url_list":             UrlCategoryTypeUrlList,
	"pre_defined_category": UrlCategoryTypePreDefinedCategory,
}

// GetUrlCategoryTypeEnumValues Enumerates the set of values for UrlCategoryTypeEnum
func GetUrlCategoryTypeEnumValues() []UrlCategoryTypeEnum {
	values := make([]UrlCategoryTypeEnum, 0)
	for _, v := range mappingUrlCategoryTypeEnum {
		values = append(values, v)
	}
	return values
}

// GetUrlCategoryTypeEnumStringValues Enumerates the set of values in String for UrlCategoryTypeEnum
func GetUrlCategoryTypeEnumStringValues() []string {
	return []string{
		"URL_LIST",
		"PRE_DEFINED_CATEGORY",
	}
}

// GetMappingUrlCategoryTypeEnum performs case Insensitive comparison on enum value and return the desired enum
func GetMappingUrlCategoryTypeEnum(val string) (UrlCategoryTypeEnum, bool) {
	enum, ok := mappingUrlCategoryTypeEnumLowerCase[strings.ToLower(val)]
	return enum, ok
}
