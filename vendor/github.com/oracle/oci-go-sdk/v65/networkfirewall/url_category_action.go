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

// UrlCategoryAction Action configured for a URL category in a URL filtering profile.
type UrlCategoryAction struct {

	// Name of the URL list or predefined URL category to match. When `type` is URL_LIST, this references a URL list in the same Network Firewall Policy. When `type` is PRE_DEFINED_CATEGORY, this references a category returned by `ListUrlLists` with `urlListType` set to `PREDEFINED`.
	Name *string `mandatory:"true" json:"name"`

	// Type of URL category referenced by the action.
	Type UrlCategoryTypeEnum `mandatory:"true" json:"type"`

	// Action to take for matching traffic.
	Action UrlFilteringActionTypeEnum `mandatory:"true" json:"action"`
}

func (m UrlCategoryAction) String() string {
	return common.PointerString(m)
}

// ValidateEnumValue returns an error when providing an unsupported enum value
// This function is being called during constructing API request process
// Not recommended for calling this function directly
func (m UrlCategoryAction) ValidateEnumValue() (bool, error) {
	errMessage := []string{}
	if _, ok := GetMappingUrlCategoryTypeEnum(string(m.Type)); !ok && m.Type != "" {
		errMessage = append(errMessage, fmt.Sprintf("unsupported enum value for Type: %s. Supported values are: %s.", m.Type, strings.Join(GetUrlCategoryTypeEnumStringValues(), ",")))
	}
	if _, ok := GetMappingUrlFilteringActionTypeEnum(string(m.Action)); !ok && m.Action != "" {
		errMessage = append(errMessage, fmt.Sprintf("unsupported enum value for Action: %s. Supported values are: %s.", m.Action, strings.Join(GetUrlFilteringActionTypeEnumStringValues(), ",")))
	}

	if len(errMessage) > 0 {
		return true, fmt.Errorf("%s", strings.Join(errMessage, "\n"))
	}
	return false, nil
}
