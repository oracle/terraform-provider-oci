// Copyright (c) 2016, 2018, 2026, Oracle and/or its affiliates.  All rights reserved.
// This software is dual-licensed to you under the Universal Permissive License (UPL) 1.0 as shown at https://oss.oracle.com/licenses/upl or Apache License 2.0 as shown at http://www.apache.org/licenses/LICENSE-2.0. You may choose either license.
// Code generated. DO NOT EDIT.

// Queue API
//
// Use the Queue API to produce and consume messages, create queues, and manage related items. For more information, see Queue (https://docs.oracle.com/iaas/Content/queue/overview.htm).
//

package queue

import (
	"strings"
)

// QueueTypeEnum Enum with underlying type: string
type QueueTypeEnum string

// Set of constants representing the allowable values for QueueTypeEnum
const (
	QueueTypeStandard QueueTypeEnum = "STANDARD"
	QueueTypeFifo     QueueTypeEnum = "FIFO"
)

var mappingQueueTypeEnum = map[string]QueueTypeEnum{
	"STANDARD": QueueTypeStandard,
	"FIFO":     QueueTypeFifo,
}

var mappingQueueTypeEnumLowerCase = map[string]QueueTypeEnum{
	"standard": QueueTypeStandard,
	"fifo":     QueueTypeFifo,
}

// GetQueueTypeEnumValues Enumerates the set of values for QueueTypeEnum
func GetQueueTypeEnumValues() []QueueTypeEnum {
	values := make([]QueueTypeEnum, 0)
	for _, v := range mappingQueueTypeEnum {
		values = append(values, v)
	}
	return values
}

// GetQueueTypeEnumStringValues Enumerates the set of values in String for QueueTypeEnum
func GetQueueTypeEnumStringValues() []string {
	return []string{
		"STANDARD",
		"FIFO",
	}
}

// GetMappingQueueTypeEnum performs case Insensitive comparison on enum value and return the desired enum
func GetMappingQueueTypeEnum(val string) (QueueTypeEnum, bool) {
	enum, ok := mappingQueueTypeEnumLowerCase[strings.ToLower(val)]
	return enum, ok
}
