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

// HttpHeaderEnum Enum with underlying type: string
type HttpHeaderEnum string

// Set of constants representing the allowable values for HttpHeaderEnum
const (
	HttpHeaderUserAgent     HttpHeaderEnum = "User-Agent"
	HttpHeaderReferer       HttpHeaderEnum = "Referer"
	HttpHeaderXForwardedFor HttpHeaderEnum = "X-Forwarded-For"
)

var mappingHttpHeaderEnum = map[string]HttpHeaderEnum{
	"User-Agent":      HttpHeaderUserAgent,
	"Referer":         HttpHeaderReferer,
	"X-Forwarded-For": HttpHeaderXForwardedFor,
}

var mappingHttpHeaderEnumLowerCase = map[string]HttpHeaderEnum{
	"user-agent":      HttpHeaderUserAgent,
	"referer":         HttpHeaderReferer,
	"x-forwarded-for": HttpHeaderXForwardedFor,
}

// GetHttpHeaderEnumValues Enumerates the set of values for HttpHeaderEnum
func GetHttpHeaderEnumValues() []HttpHeaderEnum {
	values := make([]HttpHeaderEnum, 0)
	for _, v := range mappingHttpHeaderEnum {
		values = append(values, v)
	}
	return values
}

// GetHttpHeaderEnumStringValues Enumerates the set of values in String for HttpHeaderEnum
func GetHttpHeaderEnumStringValues() []string {
	return []string{
		"User-Agent",
		"Referer",
		"X-Forwarded-For",
	}
}

// GetMappingHttpHeaderEnum performs case Insensitive comparison on enum value and return the desired enum
func GetMappingHttpHeaderEnum(val string) (HttpHeaderEnum, bool) {
	enum, ok := mappingHttpHeaderEnumLowerCase[strings.ToLower(val)]
	return enum, ok
}
