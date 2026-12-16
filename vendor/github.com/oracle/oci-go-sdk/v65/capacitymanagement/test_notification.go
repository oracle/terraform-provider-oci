// Copyright (c) 2016, 2018, 2026, Oracle and/or its affiliates.  All rights reserved.
// This software is dual-licensed to you under the Universal Permissive License (UPL) 1.0 as shown at https://oss.oracle.com/licenses/upl or Apache License 2.0 as shown at http://www.apache.org/licenses/LICENSE-2.0. You may choose either license.
// Code generated. DO NOT EDIT.

// OCI Control Center Capacity Management API
//
// OCI Control Center (OCC) Capacity Management enables you to manage capacity requests in realms where OCI Control Center Capacity Management is available. For more information, see OCI Control Center (https://docs.oracle.com/iaas/Content/control-center/home.htm).
//

package capacitymanagement

import (
	"fmt"
	"github.com/oracle/oci-go-sdk/v65/common"
	"strings"
)

// TestNotification A model saves test notification metadata.
type TestNotification struct {

	// Notification configuration OCID where test notification will be send.
	OccmDemandSignalNotificationConfId *string `mandatory:"true" json:"occmDemandSignalNotificationConfId"`

	// message that sent to target topic saved in notification configuration.
	Message *string `mandatory:"true" json:"message"`

	// Request has been accepted for async processing.
	Status TestNotificationStatusEnum `mandatory:"true" json:"status"`

	// Oracle-assigned Notifications opc-request-id used to trace the downstream publish operation.
	NotificationRequestId *string `mandatory:"true" json:"notificationRequestId"`
}

func (m TestNotification) String() string {
	return common.PointerString(m)
}

// ValidateEnumValue returns an error when providing an unsupported enum value
// This function is being called during constructing API request process
// Not recommended for calling this function directly
func (m TestNotification) ValidateEnumValue() (bool, error) {
	errMessage := []string{}
	if _, ok := GetMappingTestNotificationStatusEnum(string(m.Status)); !ok && m.Status != "" {
		errMessage = append(errMessage, fmt.Sprintf("unsupported enum value for Status: %s. Supported values are: %s.", m.Status, strings.Join(GetTestNotificationStatusEnumStringValues(), ",")))
	}

	if len(errMessage) > 0 {
		return true, fmt.Errorf("%s", strings.Join(errMessage, "\n"))
	}
	return false, nil
}

// TestNotificationStatusEnum Enum with underlying type: string
type TestNotificationStatusEnum string

// Set of constants representing the allowable values for TestNotificationStatusEnum
const (
	TestNotificationStatusAccepted  TestNotificationStatusEnum = "ACCEPTED"
	TestNotificationStatusSucceeded TestNotificationStatusEnum = "SUCCEEDED"
	TestNotificationStatusFailed    TestNotificationStatusEnum = "FAILED"
)

var mappingTestNotificationStatusEnum = map[string]TestNotificationStatusEnum{
	"ACCEPTED":  TestNotificationStatusAccepted,
	"SUCCEEDED": TestNotificationStatusSucceeded,
	"FAILED":    TestNotificationStatusFailed,
}

var mappingTestNotificationStatusEnumLowerCase = map[string]TestNotificationStatusEnum{
	"accepted":  TestNotificationStatusAccepted,
	"succeeded": TestNotificationStatusSucceeded,
	"failed":    TestNotificationStatusFailed,
}

// GetTestNotificationStatusEnumValues Enumerates the set of values for TestNotificationStatusEnum
func GetTestNotificationStatusEnumValues() []TestNotificationStatusEnum {
	values := make([]TestNotificationStatusEnum, 0)
	for _, v := range mappingTestNotificationStatusEnum {
		values = append(values, v)
	}
	return values
}

// GetTestNotificationStatusEnumStringValues Enumerates the set of values in String for TestNotificationStatusEnum
func GetTestNotificationStatusEnumStringValues() []string {
	return []string{
		"ACCEPTED",
		"SUCCEEDED",
		"FAILED",
	}
}

// GetMappingTestNotificationStatusEnum performs case Insensitive comparison on enum value and return the desired enum
func GetMappingTestNotificationStatusEnum(val string) (TestNotificationStatusEnum, bool) {
	enum, ok := mappingTestNotificationStatusEnumLowerCase[strings.ToLower(val)]
	return enum, ok
}
