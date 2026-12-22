// Copyright (c) 2016, 2018, 2026, Oracle and/or its affiliates.  All rights reserved.
// This software is dual-licensed to you under the Universal Permissive License (UPL) 1.0 as shown at https://oss.oracle.com/licenses/upl or Apache License 2.0 as shown at http://www.apache.org/licenses/LICENSE-2.0. You may choose either license.
// Code generated. DO NOT EDIT.

// Network Firewall API
//
// Use the Network Firewall API to create network firewalls and configure policies that regulates network traffic in and across VCNs. For more information, see Overview of Network Firewall (https://docs.oracle.com/iaas/Content/network-firewall/overview.htm).
//

package networkfirewall

import (
	"fmt"
	"github.com/oracle/oci-go-sdk/v65/common"
	"strings"
)

// UrlFilteringProfile URL filtering profile for the Network Firewall Policy.
type UrlFilteringProfile struct {

	// Unique name identifier for the URL filtering profile within the Network Firewall Policy.
	Name *string `mandatory:"true" json:"name"`

	// URL category actions configured in this profile. A profile can contain at most 25 distinct URL_LIST entries and entries for all supported predefined URL categories. Duplicate `(type, name)` pairs are rejected. When URL_LIST and PRE_DEFINED_CATEGORY entries match the same URL, the URL_LIST entry takes precedence.
	Actions []UrlCategoryAction `mandatory:"true" json:"actions"`

	// OCID of the Network Firewall Policy this URL filtering profile belongs to.
	ParentResourceId *string `mandatory:"true" json:"parentResourceId"`

	// Indicates whether to log only the container page.
	IsLogContainerPageOnly *bool `mandatory:"false" json:"isLogContainerPageOnly"`

	// HTTP request headers to log. When supplied, specify one or more unique supported headers.
	LogHttpHeaders []HttpHeaderEnum `mandatory:"false" json:"logHttpHeaders,omitempty"`

	// Many search engines have a safe search setting that filters out adult images and videos in search query return traffic. When you select the setting to Enable Safe Search Enforcement, the firewall blocks search results if the end user is not using the strictest safe search settings in the search query. The firewall can enforce safe search for the following search providers: Google, Yahoo, Bing, Yandex, and YouTube. This is a best-effort setting and is not guaranteed by the search providers to work with every website.
	SafeSearchEnabled *bool `mandatory:"false" json:"safeSearchEnabled"`

	// The description of the URL filtering profile. This field can be used to add additional information.
	Description *string `mandatory:"false" json:"description"`
}

func (m UrlFilteringProfile) String() string {
	return common.PointerString(m)
}

// ValidateEnumValue returns an error when providing an unsupported enum value
// This function is being called during constructing API request process
// Not recommended for calling this function directly
func (m UrlFilteringProfile) ValidateEnumValue() (bool, error) {
	errMessage := []string{}

	for _, val := range m.LogHttpHeaders {
		if _, ok := GetMappingHttpHeaderEnum(string(val)); !ok && val != "" {
			errMessage = append(errMessage, fmt.Sprintf("unsupported enum value for LogHttpHeaders: %s. Supported values are: %s.", val, strings.Join(GetHttpHeaderEnumStringValues(), ",")))
		}
	}

	if len(errMessage) > 0 {
		return true, fmt.Errorf("%s", strings.Join(errMessage, "\n"))
	}
	return false, nil
}
