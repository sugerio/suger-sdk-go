# \NotificationAPI

All URIs are relative to *https://api.suger.cloud*

Method | HTTP request | Description
------------- | ------------- | -------------
[**GetNotificationConfigInfo**](NotificationAPI.md#GetNotificationConfigInfo) | **Get** /org/{orgId}/notificationConfigInfo | get notification config info
[**GetNotificationMessage**](NotificationAPI.md#GetNotificationMessage) | **Get** /org/{orgId}/notificationMessage/{notificationMessageId} | get notification message
[**ListNotificationEvents**](NotificationAPI.md#ListNotificationEvents) | **Get** /org/{orgId}/notificationEvent | list notification events
[**ListNotificationEventsByEntity**](NotificationAPI.md#ListNotificationEventsByEntity) | **Get** /org/{orgId}/notificationEvent/{entityType}/{entityId} | list notification events by entity
[**ListNotificationMessages**](NotificationAPI.md#ListNotificationMessages) | **Get** /org/{orgId}/notificationMessage | list notification messages
[**UpdateNotificationConfigInfo**](NotificationAPI.md#UpdateNotificationConfigInfo) | **Patch** /org/{orgId}/notificationConfigInfo | update notification config info



## GetNotificationConfigInfo

> NotificationConfigInfo GetNotificationConfigInfo(ctx, orgId).Execute()

get notification config info



### Example

```go
package main

import (
	"context"
	"fmt"
	"os"
	openapiclient "github.com/sugerio/suger-sdk-go"
)

func main() {
	orgId := "orgId_example" // string | Organization ID

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.NotificationAPI.GetNotificationConfigInfo(context.Background(), orgId).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `NotificationAPI.GetNotificationConfigInfo``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `GetNotificationConfigInfo`: NotificationConfigInfo
	fmt.Fprintf(os.Stdout, "Response from `NotificationAPI.GetNotificationConfigInfo`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**orgId** | **string** | Organization ID | 

### Other Parameters

Other parameters are passed through a pointer to a apiGetNotificationConfigInfoRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------


### Return type

[**NotificationConfigInfo**](NotificationConfigInfo.md)

### Authorization

[APIKeyAuth](../README.md#APIKeyAuth)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## GetNotificationMessage

> OrmNotificationMessage GetNotificationMessage(ctx, orgId, notificationMessageId).Execute()

get notification message



### Example

```go
package main

import (
	"context"
	"fmt"
	"os"
	openapiclient "github.com/sugerio/suger-sdk-go"
)

func main() {
	orgId := "orgId_example" // string | Organization ID
	notificationMessageId := "notificationMessageId_example" // string | Notification Message ID

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.NotificationAPI.GetNotificationMessage(context.Background(), orgId, notificationMessageId).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `NotificationAPI.GetNotificationMessage``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `GetNotificationMessage`: OrmNotificationMessage
	fmt.Fprintf(os.Stdout, "Response from `NotificationAPI.GetNotificationMessage`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**orgId** | **string** | Organization ID | 
**notificationMessageId** | **string** | Notification Message ID | 

### Other Parameters

Other parameters are passed through a pointer to a apiGetNotificationMessageRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------



### Return type

[**OrmNotificationMessage**](OrmNotificationMessage.md)

### Authorization

[APIKeyAuth](../README.md#APIKeyAuth)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## ListNotificationEvents

> ListNotificationEventsResponse ListNotificationEvents(ctx, orgId).StartDate(startDate).EndDate(endDate).Limit(limit).Offset(offset).Priorities(priorities).EntityType(entityType).Action(action).Message(message).Execute()

list notification events



### Example

```go
package main

import (
	"context"
	"fmt"
	"os"
	openapiclient "github.com/sugerio/suger-sdk-go"
)

func main() {
	orgId := "orgId_example" // string | Organization ID
	startDate := "startDate_example" // string | start date (UTC) in YYYY-MM-DD format, default is 30 days before the endDate (optional)
	endDate := "endDate_example" // string | end date (UTC) in YYYY-MM-DD format, default is today (optional)
	limit := int32(56) // int32 | List pagination size, default 1000, max value is 1000 (optional)
	offset := int32(56) // int32 | List pagination offset, default 0 (optional)
	priorities := "priorities_example" // string | Filter by priorities, separated by comma. Valid values are: LOW, MEDIUM, HIGH, CRITICAL. Omitted or empty means HIGH and CRITICAL only, so LOW events are returned only when LOW is listed explicitly. (optional)
	entityType := "entityType_example" // string | Filter by entity type, case-insensitive, such as OFFER, ENTITLEMENT, PRODUCT or INTEGRATION. Applies to the total count as well as the page. Omitted or empty means every entity type. (optional)
	action := "action_example" // string | Filter by event action, case-insensitive, such as ACCEPT, CREATE or NEW_CLIENT_SIGNUP. Applies to the total count as well as the page. Omitted or empty means every action. (optional)
	message := "message_example" // string | Filter by event message containing the specified string, case-insensitive. (optional)

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.NotificationAPI.ListNotificationEvents(context.Background(), orgId).StartDate(startDate).EndDate(endDate).Limit(limit).Offset(offset).Priorities(priorities).EntityType(entityType).Action(action).Message(message).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `NotificationAPI.ListNotificationEvents``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `ListNotificationEvents`: ListNotificationEventsResponse
	fmt.Fprintf(os.Stdout, "Response from `NotificationAPI.ListNotificationEvents`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**orgId** | **string** | Organization ID | 

### Other Parameters

Other parameters are passed through a pointer to a apiListNotificationEventsRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------

 **startDate** | **string** | start date (UTC) in YYYY-MM-DD format, default is 30 days before the endDate | 
 **endDate** | **string** | end date (UTC) in YYYY-MM-DD format, default is today | 
 **limit** | **int32** | List pagination size, default 1000, max value is 1000 | 
 **offset** | **int32** | List pagination offset, default 0 | 
 **priorities** | **string** | Filter by priorities, separated by comma. Valid values are: LOW, MEDIUM, HIGH, CRITICAL. Omitted or empty means HIGH and CRITICAL only, so LOW events are returned only when LOW is listed explicitly. | 
 **entityType** | **string** | Filter by entity type, case-insensitive, such as OFFER, ENTITLEMENT, PRODUCT or INTEGRATION. Applies to the total count as well as the page. Omitted or empty means every entity type. | 
 **action** | **string** | Filter by event action, case-insensitive, such as ACCEPT, CREATE or NEW_CLIENT_SIGNUP. Applies to the total count as well as the page. Omitted or empty means every action. | 
 **message** | **string** | Filter by event message containing the specified string, case-insensitive. | 

### Return type

[**ListNotificationEventsResponse**](ListNotificationEventsResponse.md)

### Authorization

[APIKeyAuth](../README.md#APIKeyAuth)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## ListNotificationEventsByEntity

> ListNotificationEventsResponse ListNotificationEventsByEntity(ctx, orgId, entityType, entityId).Limit(limit).Offset(offset).Execute()

list notification events by entity



### Example

```go
package main

import (
	"context"
	"fmt"
	"os"
	openapiclient "github.com/sugerio/suger-sdk-go"
)

func main() {
	orgId := "orgId_example" // string | Organization ID
	entityType := "entityType_example" // string | Entity type, valid values are: PRODUCT, OFFER, ENTITLEMENT, INTEGRATION etc.
	entityId := "entityId_example" // string | Entity ID
	limit := int32(56) // int32 | List pagination size, default 1000, max value is 1000 (optional)
	offset := int32(56) // int32 | List pagination offset, default 0 (optional)

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.NotificationAPI.ListNotificationEventsByEntity(context.Background(), orgId, entityType, entityId).Limit(limit).Offset(offset).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `NotificationAPI.ListNotificationEventsByEntity``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `ListNotificationEventsByEntity`: ListNotificationEventsResponse
	fmt.Fprintf(os.Stdout, "Response from `NotificationAPI.ListNotificationEventsByEntity`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**orgId** | **string** | Organization ID | 
**entityType** | **string** | Entity type, valid values are: PRODUCT, OFFER, ENTITLEMENT, INTEGRATION etc. | 
**entityId** | **string** | Entity ID | 

### Other Parameters

Other parameters are passed through a pointer to a apiListNotificationEventsByEntityRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------



 **limit** | **int32** | List pagination size, default 1000, max value is 1000 | 
 **offset** | **int32** | List pagination offset, default 0 | 

### Return type

[**ListNotificationEventsResponse**](ListNotificationEventsResponse.md)

### Authorization

[APIKeyAuth](../README.md#APIKeyAuth)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## ListNotificationMessages

> ListNotificationMessagesResponse ListNotificationMessages(ctx, orgId).Limit(limit).Keyword(keyword).Offset(offset).Execute()

list notification messages



### Example

```go
package main

import (
	"context"
	"fmt"
	"os"
	openapiclient "github.com/sugerio/suger-sdk-go"
)

func main() {
	orgId := "orgId_example" // string | Organization ID
	limit := int32(56) // int32 | List pagination size, default 1000, max value is 1000 (optional)
	keyword := "keyword_example" // string | Keyword to search in subject/content (optional)
	offset := int32(56) // int32 | List pagination offset, default 0 (optional)

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.NotificationAPI.ListNotificationMessages(context.Background(), orgId).Limit(limit).Keyword(keyword).Offset(offset).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `NotificationAPI.ListNotificationMessages``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `ListNotificationMessages`: ListNotificationMessagesResponse
	fmt.Fprintf(os.Stdout, "Response from `NotificationAPI.ListNotificationMessages`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**orgId** | **string** | Organization ID | 

### Other Parameters

Other parameters are passed through a pointer to a apiListNotificationMessagesRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------

 **limit** | **int32** | List pagination size, default 1000, max value is 1000 | 
 **keyword** | **string** | Keyword to search in subject/content | 
 **offset** | **int32** | List pagination offset, default 0 | 

### Return type

[**ListNotificationMessagesResponse**](ListNotificationMessagesResponse.md)

### Authorization

[APIKeyAuth](../README.md#APIKeyAuth)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## UpdateNotificationConfigInfo

> NotificationConfigInfo UpdateNotificationConfigInfo(ctx, orgId).Body(body).Execute()

update notification config info



### Example

```go
package main

import (
	"context"
	"fmt"
	"os"
	openapiclient "github.com/sugerio/suger-sdk-go"
)

func main() {
	orgId := "orgId_example" // string | Organization ID
	body := *openapiclient.NewNotificationConfigInfo() // NotificationConfigInfo | Notification config info

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.NotificationAPI.UpdateNotificationConfigInfo(context.Background(), orgId).Body(body).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `NotificationAPI.UpdateNotificationConfigInfo``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `UpdateNotificationConfigInfo`: NotificationConfigInfo
	fmt.Fprintf(os.Stdout, "Response from `NotificationAPI.UpdateNotificationConfigInfo`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**orgId** | **string** | Organization ID | 

### Other Parameters

Other parameters are passed through a pointer to a apiUpdateNotificationConfigInfoRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------

 **body** | [**NotificationConfigInfo**](NotificationConfigInfo.md) | Notification config info | 

### Return type

[**NotificationConfigInfo**](NotificationConfigInfo.md)

### Authorization

[APIKeyAuth](../README.md#APIKeyAuth)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)

