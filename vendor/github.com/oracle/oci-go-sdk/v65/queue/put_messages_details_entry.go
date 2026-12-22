// Copyright (c) 2016, 2018, 2026, Oracle and/or its affiliates.  All rights reserved.
// This software is dual-licensed to you under the Universal Permissive License (UPL) 1.0 as shown at https://oss.oracle.com/licenses/upl or Apache License 2.0 as shown at http://www.apache.org/licenses/LICENSE-2.0. You may choose either license.
// Code generated. DO NOT EDIT.

// Queue API
//
// Use the Queue API to produce and consume messages, create queues, and manage related items. For more information, see Queue (https://docs.oracle.com/iaas/Content/queue/overview.htm).
//

package queue

import (
	"fmt"
	"github.com/oracle/oci-go-sdk/v65/common"
	"strings"
)

// PutMessagesDetailsEntry Object that represents a message to publish into a queue.
// For FIFO queues, metadata and metadata.channelId are required. The channel ID is the ordering key within the queue.
// For Standard queues, channel metadata remains optional and identifies a fair subqueue.
type PutMessagesDetailsEntry struct {

	// The content of the message
	Content *string `mandatory:"true" json:"content"`

	// For FIFO queues, identifies a message for deduplication within the configured window.
	// Deduplication is scoped to the queue and channel; the same ID in different channels identifies independent messages.
	// Messages are evaluated in request order. Required when content-based deduplication is disabled.
	// When enabled, an omitted ID uses the message body; an explicit ID takes precedence.
	MessageDeduplicationId *string `mandatory:"false" json:"messageDeduplicationId"`

	Metadata *MessageMetadata `mandatory:"false" json:"metadata"`
}

func (m PutMessagesDetailsEntry) String() string {
	return common.PointerString(m)
}

// ValidateEnumValue returns an error when providing an unsupported enum value
// This function is being called during constructing API request process
// Not recommended for calling this function directly
func (m PutMessagesDetailsEntry) ValidateEnumValue() (bool, error) {
	errMessage := []string{}

	if len(errMessage) > 0 {
		return true, fmt.Errorf("%s", strings.Join(errMessage, "\n"))
	}
	return false, nil
}
