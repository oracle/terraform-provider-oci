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

// DecryptionRuleMatchCriteria Match criteria used in Decryption Rule used on the firewall policy rules.
type DecryptionRuleMatchCriteria struct {

	// An array of address list names to be evaluated against the traffic source address.
	SourceAddress []string `mandatory:"false" json:"sourceAddress"`

	// An array of address list names to be evaluated against the traffic destination address.
	DestinationAddress []string `mandatory:"false" json:"destinationAddress"`

	// An array of Service List names in the same Network Firewall Policy to be evaluated against the traffic protocol and protocol-specific parameters.
	Services []string `mandatory:"false" json:"services"`

	// An array of custom URL List names in the same Network Firewall Policy to be evaluated against the request URL. Predefined URL Lists are not supported and must be rejected during validation.
	Url []string `mandatory:"false" json:"url"`

	// An array of predefined URL category names to be evaluated against the request URL.
	PredefinedUrlCategory []string `mandatory:"false" json:"predefinedUrlCategory"`
}

func (m DecryptionRuleMatchCriteria) String() string {
	return common.PointerString(m)
}

// ValidateEnumValue returns an error when providing an unsupported enum value
// This function is being called during constructing API request process
// Not recommended for calling this function directly
func (m DecryptionRuleMatchCriteria) ValidateEnumValue() (bool, error) {
	errMessage := []string{}

	if len(errMessage) > 0 {
		return true, fmt.Errorf("%s", strings.Join(errMessage, "\n"))
	}
	return false, nil
}
