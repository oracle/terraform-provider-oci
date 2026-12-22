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

// ManagedKafkaUpdateDetail Details to update an existing Managed Kafka cluster in the stack.
type ManagedKafkaUpdateDetail struct {

	// Identifier for the Kafka cluster to be updated. Should already exist in the stack.
	InstanceId *string `mandatory:"true" json:"instanceId"`

	// Subnets where broker/coordinator VNICs will be created.
	AccessSubnets []string `mandatory:"false" json:"accessSubnets"`

	BrokerShape *KafkaBrokerShape `mandatory:"false" json:"brokerShape"`

	// The Kafka metadata management mode (coordinationType).
	CoordinationType *string `mandatory:"false" json:"coordinationType"`

	// OCID of the secret where the generated superuser password will be stored. If the secret ocid is same as existing one, the credential is rotated.
	SuperUserSecretId *string `mandatory:"false" json:"superUserSecretId"`
}

func (m ManagedKafkaUpdateDetail) String() string {
	return common.PointerString(m)
}

// ValidateEnumValue returns an error when providing an unsupported enum value
// This function is being called during constructing API request process
// Not recommended for calling this function directly
func (m ManagedKafkaUpdateDetail) ValidateEnumValue() (bool, error) {
	errMessage := []string{}

	if len(errMessage) > 0 {
		return true, fmt.Errorf("%s", strings.Join(errMessage, "\n"))
	}
	return false, nil
}
