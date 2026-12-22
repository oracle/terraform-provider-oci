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

// UrlListSummary URL List Summary in the network firewall policy
type UrlListSummary struct {

	// Name of the custom URL list (2 to 28 characters) or, only when urlListType is PREDEFINED, the predefined category (2 to 128 characters).
	Name *string `mandatory:"true" json:"name"`

	// OCID of the Network Firewall Policy used to list this entry.
	ParentResourceId *string `mandatory:"true" json:"parentResourceId"`

	// Identifies a customer-managed URL list (CUSTOM) or a read-only predefined URL category (PREDEFINED).
	Type UrlListTypeEnum `mandatory:"false" json:"type,omitempty"`

	// Total count of URLs in the custom URL list. Always returned for CUSTOM, including when urlListType is omitted.
	// Omitted only for PREDEFINED catalog entries, whose URL pattern counts are not exposed.
	TotalUrls *int `mandatory:"false" json:"totalUrls"`

	// The description of the Url list. This field can be used to add additional info.
	Description *string `mandatory:"false" json:"description"`
}

func (m UrlListSummary) String() string {
	return common.PointerString(m)
}

// ValidateEnumValue returns an error when providing an unsupported enum value
// This function is being called during constructing API request process
// Not recommended for calling this function directly
func (m UrlListSummary) ValidateEnumValue() (bool, error) {
	errMessage := []string{}

	if _, ok := GetMappingUrlListTypeEnum(string(m.Type)); !ok && m.Type != "" {
		errMessage = append(errMessage, fmt.Sprintf("unsupported enum value for Type: %s. Supported values are: %s.", m.Type, strings.Join(GetUrlListTypeEnumStringValues(), ",")))
	}
	if len(errMessage) > 0 {
		return true, fmt.Errorf("%s", strings.Join(errMessage, "\n"))
	}
	return false, nil
}
