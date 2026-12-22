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

// NewOmkDetails Details used to create a new OMK cluster namespace. When this object is provided, clusterNamespaceId, clusterId, and namespaceName are not required.
type NewOmkDetails struct {

	// OCID of the cluster namespace profile version to use for creating the OMK cluster namespace.
	ClusterNamespaceProfileVersionId *string `mandatory:"true" json:"clusterNamespaceProfileVersionId"`

	// Namespace annotations to apply when creating the OMK cluster namespace. Annotation keys must be unique.
	NamespaceAnnotations []OmkNamespaceKeyValue `mandatory:"true" json:"namespaceAnnotations"`

	// Namespace labels to apply when creating the OMK cluster namespace. Label keys must be unique.
	NamespaceLabels []OmkNamespaceKeyValue `mandatory:"false" json:"namespaceLabels"`
}

func (m NewOmkDetails) String() string {
	return common.PointerString(m)
}

// ValidateEnumValue returns an error when providing an unsupported enum value
// This function is being called during constructing API request process
// Not recommended for calling this function directly
func (m NewOmkDetails) ValidateEnumValue() (bool, error) {
	errMessage := []string{}

	if len(errMessage) > 0 {
		return true, fmt.Errorf("%s", strings.Join(errMessage, "\n"))
	}
	return false, nil
}
