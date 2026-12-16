// Copyright (c) 2016, 2018, 2026, Oracle and/or its affiliates.  All rights reserved.
// This software is dual-licensed to you under the Universal Permissive License (UPL) 1.0 as shown at https://oss.oracle.com/licenses/upl or Apache License 2.0 as shown at http://www.apache.org/licenses/LICENSE-2.0. You may choose either license.
// Code generated. DO NOT EDIT.

package capacitymanagement

import (
	"fmt"
	"github.com/oracle/oci-go-sdk/v65/common"
	"net/http"
	"strings"
)

// RequestOccmCapacityMoveRequest wrapper for the RequestOccmCapacityMove operation
//
// # See also
//
// Click https://docs.oracle.com/en-us/iaas/tools/go-sdk-examples/latest/capacitymanagement/RequestOccmCapacityMove.go.html to see an example of how to use RequestOccmCapacityMoveRequest.
type RequestOccmCapacityMoveRequest struct {

	// The OCID of the demand signal item.
	OccmDemandSignalItemId *string `mandatory:"true" contributesTo:"path" name:"occmDemandSignalItemId"`

	// The positive quantity requested from this item.
	RequestOccmCapacityMoveDetails `contributesTo:"body"`

	// A token that uniquely identifies a request so it can be retried in case of a timeout or
	// server error without risk of executing that same action again. Retry tokens expire after 24
	// hours, but can be invalidated before then due to conflicting operations. For example, if a resource
	// has been deleted and purged from the system, then a retry of the original creation request
	// might be rejected.
	OpcRetryToken *string `mandatory:"false" contributesTo:"header" name:"opc-retry-token"`

	// Optional strong ETag from GetOccmDemandSignalItem covering the unchanged demand signal item representation. This ETag does not represent fulfillment availability. A stale new submission fails with NoEtagMatch. Revalidate current eligible holding quantity and protected claims atomically at admission, whether or not this header is supplied. Resolve equivalent retry identity before applying a new admission precondition, with current authorization rechecked.
	IfMatch *string `mandatory:"false" contributesTo:"header" name:"if-match"`

	// The client request ID for tracing. The only valid characters for request IDs are letters, numbers,
	// underscore, and dash.
	OpcRequestId *string `mandatory:"false" contributesTo:"header" name:"opc-request-id"`

	// Metadata about the request. This information will not be transmitted to the service, but
	// represents information that the SDK will consume to drive retry behavior.
	RequestMetadata common.RequestMetadata
}

func (request RequestOccmCapacityMoveRequest) String() string {
	return common.PointerString(request)
}

// HTTPRequest implements the OCIRequest interface
func (request RequestOccmCapacityMoveRequest) HTTPRequest(method, path string, binaryRequestBody *common.OCIReadSeekCloser, extraHeaders map[string]string) (http.Request, error) {

	_, err := request.ValidateEnumValue()
	if err != nil {
		return http.Request{}, err
	}
	return common.MakeDefaultHTTPRequestWithTaggedStructAndExtraHeaders(method, path, request, extraHeaders)
}

// BinaryRequestBody implements the OCIRequest interface
func (request RequestOccmCapacityMoveRequest) BinaryRequestBody() (*common.OCIReadSeekCloser, bool) {

	return nil, false

}

// RetryPolicy implements the OCIRetryableRequest interface. This retrieves the specified retry policy.
func (request RequestOccmCapacityMoveRequest) RetryPolicy() *common.RetryPolicy {
	return request.RequestMetadata.RetryPolicy
}

// ValidateEnumValue returns an error when providing an unsupported enum value
// This function is being called during constructing API request process
// Not recommended for calling this function directly
func (request RequestOccmCapacityMoveRequest) ValidateEnumValue() (bool, error) {
	errMessage := []string{}
	if len(errMessage) > 0 {
		return true, fmt.Errorf("%s", strings.Join(errMessage, "\n"))
	}
	return false, nil
}

// RequestOccmCapacityMoveResponse wrapper for the RequestOccmCapacityMove operation
type RequestOccmCapacityMoveResponse struct {

	// The underlying http response
	RawResponse *http.Response

	// The OccmCapacityMoveRequest instance
	OccmCapacityMoveRequest `presentIn:"body"`

	// The request ID for tracing.
	OpcRequestId *string `presentIn:"header" name:"opc-request-id"`

	// The strong entity tag of the created instruction representation. Same-token retries preserve the original representation and ETag; GET returns the current representation and ETag.
	Etag *string `presentIn:"header" name:"etag"`

	// The absolute URI of GetOccmCapacityMoveRequest for the synchronously created instruction. Same-token retries return the original URI.
	Location *string `presentIn:"header" name:"location"`

	// The absolute URI identifying the created resource represented by this response. Its value is identical to Location.
	ContentLocation *string `presentIn:"header" name:"content-location"`
}

func (response RequestOccmCapacityMoveResponse) String() string {
	return common.PointerString(response)
}

// HTTPResponse implements the OCIResponse interface
func (response RequestOccmCapacityMoveResponse) HTTPResponse() *http.Response {
	return response.RawResponse
}
