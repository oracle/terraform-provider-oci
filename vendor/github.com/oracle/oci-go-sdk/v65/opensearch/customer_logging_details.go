// Copyright (c) 2016, 2018, 2026, Oracle and/or its affiliates.  All rights reserved.
// This software is dual-licensed to you under the Universal Permissive License (UPL) 1.0 as shown at https://oss.oracle.com/licenses/upl or Apache License 2.0 as shown at http://www.apache.org/licenses/LICENSE-2.0. You may choose either license.
// Code generated. DO NOT EDIT.

// OpenSearch Service API
//
// The OpenSearch service API provides access to OCI Search Service with OpenSearch.
//

package opensearch

import (
	"fmt"
	"github.com/oracle/oci-go-sdk/v65/common"
	"strings"
)

// CustomerLoggingDetails Specifies customer logging status and configuration for the given resource
type CustomerLoggingDetails struct {

	// The current status of customer logging for the given resource
	CustomerLoggingStatus CustomerLoggingStatusEnum `mandatory:"true" json:"customerLoggingStatus"`

	// The ocid of the sink cluster
	SinkClusterId *string `mandatory:"false" json:"sinkClusterId"`

	// the age of an index after which the index will get deleted by ISM policy
	LogRetentionDays *int `mandatory:"false" json:"logRetentionDays"`
}

func (m CustomerLoggingDetails) String() string {
	return common.PointerString(m)
}

// ValidateEnumValue returns an error when providing an unsupported enum value
// This function is being called during constructing API request process
// Not recommended for calling this function directly
func (m CustomerLoggingDetails) ValidateEnumValue() (bool, error) {
	errMessage := []string{}
	if _, ok := GetMappingCustomerLoggingStatusEnum(string(m.CustomerLoggingStatus)); !ok && m.CustomerLoggingStatus != "" {
		errMessage = append(errMessage, fmt.Sprintf("unsupported enum value for CustomerLoggingStatus: %s. Supported values are: %s.", m.CustomerLoggingStatus, strings.Join(GetCustomerLoggingStatusEnumStringValues(), ",")))
	}

	if len(errMessage) > 0 {
		return true, fmt.Errorf("%s", strings.Join(errMessage, "\n"))
	}
	return false, nil
}
