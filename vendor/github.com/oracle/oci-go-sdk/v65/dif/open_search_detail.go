// Copyright (c) 2016, 2018, 2026, Oracle and/or its affiliates.  All rights reserved.
// This software is dual-licensed to you under the Universal Permissive License (UPL) 1.0 as shown at https://oss.oracle.com/licenses/upl or Apache License 2.0 as shown at http://www.apache.org/licenses/LICENSE-2.0. You may choose either license.
// Code generated. DO NOT EDIT.

// DataIntelligences Control Plane API
//
// Use the DataIntelligences Control Plane API to manage dataIntelligences.
//

package dif

import (
	"fmt"
	"github.com/oracle/oci-go-sdk/v65/common"
	"strings"
)

// OpenSearchDetail Details to create an OpenSearch cluster.
type OpenSearchDetail struct {

	// Identifier for the OpenSearch cluster to be provisioned.
	InstanceId *string `mandatory:"true" json:"instanceId"`

	DataNode *OpenSearchDataNode `mandatory:"true" json:"dataNode"`

	MasterNode *OpenSearchMasterNode `mandatory:"true" json:"masterNode"`

	DashboardNode *OpenSearchDashboardNode `mandatory:"true" json:"dashboardNode"`

	// OCID of the subnet where the OpenSearch cluster will be deployed.
	SubnetId *string `mandatory:"true" json:"subnetId"`

	// OCID of the secret containing the OpenSearch master user credentials.
	MasterSecretId *string `mandatory:"true" json:"masterSecretId"`

	// OpenSearch version to deploy.
	Version *string `mandatory:"true" json:"version"`
}

func (m OpenSearchDetail) String() string {
	return common.PointerString(m)
}

// ValidateEnumValue returns an error when providing an unsupported enum value
// This function is being called during constructing API request process
// Not recommended for calling this function directly
func (m OpenSearchDetail) ValidateEnumValue() (bool, error) {
	errMessage := []string{}

	if len(errMessage) > 0 {
		return true, fmt.Errorf("%s", strings.Join(errMessage, "\n"))
	}
	return false, nil
}
