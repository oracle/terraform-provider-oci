// Copyright (c) 2016, 2018, 2026, Oracle and/or its affiliates.  All rights reserved.
// This software is dual-licensed to you under the Universal Permissive License (UPL) 1.0 as shown at https://oss.oracle.com/licenses/upl or Apache License 2.0 as shown at http://www.apache.org/licenses/LICENSE-2.0. You may choose either license.
// Code generated. DO NOT EDIT.

// Network Firewall API
//
// Use the Network Firewall API to create network firewalls and configure policies that regulates network traffic in and across VCNs. For more information, see Overview of Network Firewall (https://docs.oracle.com/iaas/Content/network-firewall/overview.htm).
//

package networkfirewall

import (
	"encoding/json"
	"fmt"
	"github.com/oracle/oci-go-sdk/v65/common"
	"strings"
)

// UrlList URL pattern lists of the policy.
// The value of an entry is a list of URL patterns.
// The associated key/name is the identifier by which the URL pattern list is referenced.
type UrlList struct {

	// Unique name identifier for the URL list.
	Name *string `mandatory:"true" json:"name"`

	// List of urls.
	Urls []UrlPattern `mandatory:"true" json:"urls"`

	// Total count of URLs in the URL List
	TotalUrls *int `mandatory:"true" json:"totalUrls"`

	// OCID of the Network Firewall Policy this URL List belongs to.
	ParentResourceId *string `mandatory:"true" json:"parentResourceId"`

	// Type of URL list. Individual URL list operations return CUSTOM; PREDEFINED entries are available only through ListUrlLists.
	Type UrlListTypeEnum `mandatory:"false" json:"type,omitempty"`

	// The description of the Url list. This field can be used to add additional info.
	Description *string `mandatory:"false" json:"description"`
}

func (m UrlList) String() string {
	return common.PointerString(m)
}

// ValidateEnumValue returns an error when providing an unsupported enum value
// This function is being called during constructing API request process
// Not recommended for calling this function directly
func (m UrlList) ValidateEnumValue() (bool, error) {
	errMessage := []string{}

	if _, ok := GetMappingUrlListTypeEnum(string(m.Type)); !ok && m.Type != "" {
		errMessage = append(errMessage, fmt.Sprintf("unsupported enum value for Type: %s. Supported values are: %s.", m.Type, strings.Join(GetUrlListTypeEnumStringValues(), ",")))
	}
	if len(errMessage) > 0 {
		return true, fmt.Errorf("%s", strings.Join(errMessage, "\n"))
	}
	return false, nil
}

// UnmarshalJSON unmarshals from json
func (m *UrlList) UnmarshalJSON(data []byte) (e error) {
	model := struct {
		Type             UrlListTypeEnum `json:"type"`
		Description      *string         `json:"description"`
		Name             *string         `json:"name"`
		Urls             []urlpattern    `json:"urls"`
		TotalUrls        *int            `json:"totalUrls"`
		ParentResourceId *string         `json:"parentResourceId"`
	}{}

	e = json.Unmarshal(data, &model)
	if e != nil {
		return
	}
	var nn interface{}
	m.Type = model.Type

	m.Description = model.Description

	m.Name = model.Name

	m.Urls = make([]UrlPattern, len(model.Urls))
	for i, n := range model.Urls {
		nn, e = n.UnmarshalPolymorphicJSON(n.JsonData)
		if e != nil {
			return e
		}
		if nn != nil {
			m.Urls[i] = nn.(UrlPattern)
		} else {
			m.Urls[i] = nil
		}
	}
	m.TotalUrls = model.TotalUrls

	m.ParentResourceId = model.ParentResourceId

	return
}
