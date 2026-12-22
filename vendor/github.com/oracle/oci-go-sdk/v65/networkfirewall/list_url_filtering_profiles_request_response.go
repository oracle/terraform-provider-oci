// Copyright (c) 2016, 2018, 2026, Oracle and/or its affiliates.  All rights reserved.
// This software is dual-licensed to you under the Universal Permissive License (UPL) 1.0 as shown at https://oss.oracle.com/licenses/upl or Apache License 2.0 as shown at http://www.apache.org/licenses/LICENSE-2.0. You may choose either license.
// Code generated. DO NOT EDIT.

package networkfirewall

import (
	"fmt"
	"github.com/oracle/oci-go-sdk/v65/common"
	"net/http"
	"strings"
)

// ListUrlFilteringProfilesRequest wrapper for the ListUrlFilteringProfiles operation
//
// # See also
//
// Click https://docs.oracle.com/en-us/iaas/tools/go-sdk-examples/latest/networkfirewall/ListUrlFilteringProfiles.go.html to see an example of how to use ListUrlFilteringProfilesRequest.
type ListUrlFilteringProfilesRequest struct {

	// Unique Network Firewall Policy identifier
	NetworkFirewallPolicyId *string `mandatory:"true" contributesTo:"path" name:"networkFirewallPolicyId"`

	// The maximum number of items to return.
	Limit *int `mandatory:"false" contributesTo:"query" name:"limit"`

	// A token representing the position at which to start retrieving results. This must come from the `opc-next-page` or `opc-prev-page` header field of a previous response.
	Page *string `mandatory:"false" contributesTo:"query" name:"page"`

	// The sort order to use, either 'ASC' or 'DESC'.
	SortOrder ListUrlFilteringProfilesSortOrderEnum `mandatory:"false" contributesTo:"query" name:"sortOrder" omitEmpty:"true"`

	// The field to sort by. Only one sort order may be provided. Default order for timeCreated is descending. Default order for displayName is ascending.
	SortBy ListUrlFilteringProfilesSortByEnum `mandatory:"false" contributesTo:"query" name:"sortBy" omitEmpty:"true"`

	// The client request ID for tracing.
	OpcRequestId *string `mandatory:"false" contributesTo:"header" name:"opc-request-id"`

	// A filter to return only resources that match the entire display name given.
	DisplayName *string `mandatory:"false" contributesTo:"query" name:"displayName"`

	// Metadata about the request. This information will not be transmitted to the service, but
	// represents information that the SDK will consume to drive retry behavior.
	RequestMetadata common.RequestMetadata
}

func (request ListUrlFilteringProfilesRequest) String() string {
	return common.PointerString(request)
}

// HTTPRequest implements the OCIRequest interface
func (request ListUrlFilteringProfilesRequest) HTTPRequest(method, path string, binaryRequestBody *common.OCIReadSeekCloser, extraHeaders map[string]string) (http.Request, error) {

	_, err := request.ValidateEnumValue()
	if err != nil {
		return http.Request{}, err
	}
	return common.MakeDefaultHTTPRequestWithTaggedStructAndExtraHeaders(method, path, request, extraHeaders)
}

// BinaryRequestBody implements the OCIRequest interface
func (request ListUrlFilteringProfilesRequest) BinaryRequestBody() (*common.OCIReadSeekCloser, bool) {

	return nil, false

}

// RetryPolicy implements the OCIRetryableRequest interface. This retrieves the specified retry policy.
func (request ListUrlFilteringProfilesRequest) RetryPolicy() *common.RetryPolicy {
	return request.RequestMetadata.RetryPolicy
}

// ValidateEnumValue returns an error when providing an unsupported enum value
// This function is being called during constructing API request process
// Not recommended for calling this function directly
func (request ListUrlFilteringProfilesRequest) ValidateEnumValue() (bool, error) {
	errMessage := []string{}
	if _, ok := GetMappingListUrlFilteringProfilesSortOrderEnum(string(request.SortOrder)); !ok && request.SortOrder != "" {
		errMessage = append(errMessage, fmt.Sprintf("unsupported enum value for SortOrder: %s. Supported values are: %s.", request.SortOrder, strings.Join(GetListUrlFilteringProfilesSortOrderEnumStringValues(), ",")))
	}
	if _, ok := GetMappingListUrlFilteringProfilesSortByEnum(string(request.SortBy)); !ok && request.SortBy != "" {
		errMessage = append(errMessage, fmt.Sprintf("unsupported enum value for SortBy: %s. Supported values are: %s.", request.SortBy, strings.Join(GetListUrlFilteringProfilesSortByEnumStringValues(), ",")))
	}
	if len(errMessage) > 0 {
		return true, fmt.Errorf("%s", strings.Join(errMessage, "\n"))
	}
	return false, nil
}

// ListUrlFilteringProfilesResponse wrapper for the ListUrlFilteringProfiles operation
type ListUrlFilteringProfilesResponse struct {

	// The underlying http response
	RawResponse *http.Response

	// A list of UrlFilteringProfileSummaryCollection instances
	UrlFilteringProfileSummaryCollection `presentIn:"body"`

	// Unique Oracle-assigned identifier for the request. If you need to contact
	// Oracle about a particular request, please provide the request ID.
	OpcRequestId *string `presentIn:"header" name:"opc-request-id"`

	// For list pagination. When this header appears in the response, additional pages of results remain. For important details about how pagination works, see List Pagination (https://docs.oracle.com/iaas/Content/API/Concepts/usingapi.htm#nine).
	OpcNextPage *string `presentIn:"header" name:"opc-next-page"`

	// For list pagination. When this header appears in the response, previous pages of results exist. For important details about how pagination works, see List Pagination (https://docs.oracle.com/iaas/Content/API/Concepts/usingapi.htm#nine).
	OpcPrevPage *string `presentIn:"header" name:"opc-prev-page"`

	// For pagination of a list of items. When paging through a list, if this header appears in the response,
	// then a partial list might have been returned. This is to get the page counts overall.
	OpcPageCount *string `presentIn:"header" name:"opc-page-count"`

	// For pagination of a list of items. This provides the count of total items across pages.
	OpcTotalItems *int `presentIn:"header" name:"opc-total-items"`
}

func (response ListUrlFilteringProfilesResponse) String() string {
	return common.PointerString(response)
}

// HTTPResponse implements the OCIResponse interface
func (response ListUrlFilteringProfilesResponse) HTTPResponse() *http.Response {
	return response.RawResponse
}

// ListUrlFilteringProfilesSortOrderEnum Enum with underlying type: string
type ListUrlFilteringProfilesSortOrderEnum string

// Set of constants representing the allowable values for ListUrlFilteringProfilesSortOrderEnum
const (
	ListUrlFilteringProfilesSortOrderAsc  ListUrlFilteringProfilesSortOrderEnum = "ASC"
	ListUrlFilteringProfilesSortOrderDesc ListUrlFilteringProfilesSortOrderEnum = "DESC"
)

var mappingListUrlFilteringProfilesSortOrderEnum = map[string]ListUrlFilteringProfilesSortOrderEnum{
	"ASC":  ListUrlFilteringProfilesSortOrderAsc,
	"DESC": ListUrlFilteringProfilesSortOrderDesc,
}

var mappingListUrlFilteringProfilesSortOrderEnumLowerCase = map[string]ListUrlFilteringProfilesSortOrderEnum{
	"asc":  ListUrlFilteringProfilesSortOrderAsc,
	"desc": ListUrlFilteringProfilesSortOrderDesc,
}

// GetListUrlFilteringProfilesSortOrderEnumValues Enumerates the set of values for ListUrlFilteringProfilesSortOrderEnum
func GetListUrlFilteringProfilesSortOrderEnumValues() []ListUrlFilteringProfilesSortOrderEnum {
	values := make([]ListUrlFilteringProfilesSortOrderEnum, 0)
	for _, v := range mappingListUrlFilteringProfilesSortOrderEnum {
		values = append(values, v)
	}
	return values
}

// GetListUrlFilteringProfilesSortOrderEnumStringValues Enumerates the set of values in String for ListUrlFilteringProfilesSortOrderEnum
func GetListUrlFilteringProfilesSortOrderEnumStringValues() []string {
	return []string{
		"ASC",
		"DESC",
	}
}

// GetMappingListUrlFilteringProfilesSortOrderEnum performs case Insensitive comparison on enum value and return the desired enum
func GetMappingListUrlFilteringProfilesSortOrderEnum(val string) (ListUrlFilteringProfilesSortOrderEnum, bool) {
	enum, ok := mappingListUrlFilteringProfilesSortOrderEnumLowerCase[strings.ToLower(val)]
	return enum, ok
}

// ListUrlFilteringProfilesSortByEnum Enum with underlying type: string
type ListUrlFilteringProfilesSortByEnum string

// Set of constants representing the allowable values for ListUrlFilteringProfilesSortByEnum
const (
	ListUrlFilteringProfilesSortByTimecreated ListUrlFilteringProfilesSortByEnum = "timeCreated"
	ListUrlFilteringProfilesSortByDisplayname ListUrlFilteringProfilesSortByEnum = "displayName"
)

var mappingListUrlFilteringProfilesSortByEnum = map[string]ListUrlFilteringProfilesSortByEnum{
	"timeCreated": ListUrlFilteringProfilesSortByTimecreated,
	"displayName": ListUrlFilteringProfilesSortByDisplayname,
}

var mappingListUrlFilteringProfilesSortByEnumLowerCase = map[string]ListUrlFilteringProfilesSortByEnum{
	"timecreated": ListUrlFilteringProfilesSortByTimecreated,
	"displayname": ListUrlFilteringProfilesSortByDisplayname,
}

// GetListUrlFilteringProfilesSortByEnumValues Enumerates the set of values for ListUrlFilteringProfilesSortByEnum
func GetListUrlFilteringProfilesSortByEnumValues() []ListUrlFilteringProfilesSortByEnum {
	values := make([]ListUrlFilteringProfilesSortByEnum, 0)
	for _, v := range mappingListUrlFilteringProfilesSortByEnum {
		values = append(values, v)
	}
	return values
}

// GetListUrlFilteringProfilesSortByEnumStringValues Enumerates the set of values in String for ListUrlFilteringProfilesSortByEnum
func GetListUrlFilteringProfilesSortByEnumStringValues() []string {
	return []string{
		"timeCreated",
		"displayName",
	}
}

// GetMappingListUrlFilteringProfilesSortByEnum performs case Insensitive comparison on enum value and return the desired enum
func GetMappingListUrlFilteringProfilesSortByEnum(val string) (ListUrlFilteringProfilesSortByEnum, bool) {
	enum, ok := mappingListUrlFilteringProfilesSortByEnumLowerCase[strings.ToLower(val)]
	return enum, ok
}
