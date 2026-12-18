# \OfferSetAPI

All URIs are relative to *https://api.suger.cloud*

Method | HTTP request | Description
------------- | ------------- | -------------
[**CreateOfferSet**](OfferSetAPI.md#CreateOfferSet) | **Post** /org/{orgId}/offerSet | Create offer set
[**GetOfferSet**](OfferSetAPI.md#GetOfferSet) | **Get** /org/{orgId}/offerSet/{offerSetId} | Get offer set
[**ListOfferSets**](OfferSetAPI.md#ListOfferSets) | **Get** /org/{orgId}/offerSet | List offer sets



## CreateOfferSet

> CreateOfferSetParams CreateOfferSet(ctx, orgId).Data(data).Execute()

Create offer set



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
	data := *openapiclient.NewCreateOfferSetParams(*openapiclient.NewOfferSetInfo(), "Name_example", "OrganizationID_example") // CreateOfferSetParams | OfferSet to create

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.OfferSetAPI.CreateOfferSet(context.Background(), orgId).Data(data).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `OfferSetAPI.CreateOfferSet``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `CreateOfferSet`: CreateOfferSetParams
	fmt.Fprintf(os.Stdout, "Response from `OfferSetAPI.CreateOfferSet`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**orgId** | **string** | Organization ID | 

### Other Parameters

Other parameters are passed through a pointer to a apiCreateOfferSetRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------

 **data** | [**CreateOfferSetParams**](CreateOfferSetParams.md) | OfferSet to create | 

### Return type

[**CreateOfferSetParams**](CreateOfferSetParams.md)

### Authorization

[APIKeyAuth](../README.md#APIKeyAuth)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## GetOfferSet

> CreateOfferSetParams GetOfferSet(ctx, orgId, offerSetId).Execute()

Get offer set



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
	offerSetId := "offerSetId_example" // string | Offer Set ID

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.OfferSetAPI.GetOfferSet(context.Background(), orgId, offerSetId).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `OfferSetAPI.GetOfferSet``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `GetOfferSet`: CreateOfferSetParams
	fmt.Fprintf(os.Stdout, "Response from `OfferSetAPI.GetOfferSet`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**orgId** | **string** | Organization ID | 
**offerSetId** | **string** | Offer Set ID | 

### Other Parameters

Other parameters are passed through a pointer to a apiGetOfferSetRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------



### Return type

[**CreateOfferSetParams**](CreateOfferSetParams.md)

### Authorization

[APIKeyAuth](../README.md#APIKeyAuth)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## ListOfferSets

> CrudListBaseResponseOrmWorkloadOfferSet ListOfferSets(ctx, orgId).PageSize(pageSize).PageNumber(pageNumber).Q(q).S(s).Execute()

List offer sets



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
	pageSize := int32(56) // int32 | Number of items per page (default 10, max 1000) (optional)
	pageNumber := int32(56) // int32 | Page number (default 1) (optional)
	q := "q_example" // string | LISP-style filter expression (e.g., (= status 'ACTIVE')); an unparsable filter returns 400, text after the first complete expression is ignored, and a filter on an unknown field returns 500 (optional)
	s := "s_example" // string | Sort fields: 'field:asc,field2:desc' or '-field,field2' format (e.g., 'creation_time:desc,name:asc' or '-creation_time,name'). Unless creation_time is one of them, creation_time descending is added as the last sort key. (optional)

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.OfferSetAPI.ListOfferSets(context.Background(), orgId).PageSize(pageSize).PageNumber(pageNumber).Q(q).S(s).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `OfferSetAPI.ListOfferSets``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `ListOfferSets`: CrudListBaseResponseOrmWorkloadOfferSet
	fmt.Fprintf(os.Stdout, "Response from `OfferSetAPI.ListOfferSets`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**orgId** | **string** | Organization ID | 

### Other Parameters

Other parameters are passed through a pointer to a apiListOfferSetsRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------

 **pageSize** | **int32** | Number of items per page (default 10, max 1000) | 
 **pageNumber** | **int32** | Page number (default 1) | 
 **q** | **string** | LISP-style filter expression (e.g., (&#x3D; status &#39;ACTIVE&#39;)); an unparsable filter returns 400, text after the first complete expression is ignored, and a filter on an unknown field returns 500 | 
 **s** | **string** | Sort fields: &#39;field:asc,field2:desc&#39; or &#39;-field,field2&#39; format (e.g., &#39;creation_time:desc,name:asc&#39; or &#39;-creation_time,name&#39;). Unless creation_time is one of them, creation_time descending is added as the last sort key. | 

### Return type

[**CrudListBaseResponseOrmWorkloadOfferSet**](CrudListBaseResponseOrmWorkloadOfferSet.md)

### Authorization

[APIKeyAuth](../README.md#APIKeyAuth)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)

