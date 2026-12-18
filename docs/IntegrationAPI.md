# \IntegrationAPI

All URIs are relative to *https://api.suger.cloud*

Method | HTTP request | Description
------------- | ------------- | -------------
[**GetEnrichmentProgress**](IntegrationAPI.md#GetEnrichmentProgress) | **Get** /org/{orgId}/integration/{partner}/{service}/enrichment/progress | Get CRM enrichment progress
[**ValidateEnrichmentQuery**](IntegrationAPI.md#ValidateEnrichmentQuery) | **Post** /org/{orgId}/integration/{partner}/{service}/enrichment/validate-query | Validate CRM enrichment query



## GetEnrichmentProgress

> HandlerGetEnrichmentProgressResponse GetEnrichmentProgress(ctx, orgId, partner, service).RecordType(recordType).Execute()

Get CRM enrichment progress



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
	partner := "partner_example" // string | Partner (SALESFORCE or HUBSPOT)
	service := "service_example" // string | Service (CRM)
	recordType := "recordType_example" // string | CRM record type (e.g. Opportunity, Account)

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.IntegrationAPI.GetEnrichmentProgress(context.Background(), orgId, partner, service).RecordType(recordType).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `IntegrationAPI.GetEnrichmentProgress``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `GetEnrichmentProgress`: HandlerGetEnrichmentProgressResponse
	fmt.Fprintf(os.Stdout, "Response from `IntegrationAPI.GetEnrichmentProgress`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**orgId** | **string** | Organization ID | 
**partner** | **string** | Partner (SALESFORCE or HUBSPOT) | 
**service** | **string** | Service (CRM) | 

### Other Parameters

Other parameters are passed through a pointer to a apiGetEnrichmentProgressRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------



 **recordType** | **string** | CRM record type (e.g. Opportunity, Account) | 

### Return type

[**HandlerGetEnrichmentProgressResponse**](HandlerGetEnrichmentProgressResponse.md)

### Authorization

[APIKeyAuth](../README.md#APIKeyAuth)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## ValidateEnrichmentQuery

> HandlerValidateQueryResponse ValidateEnrichmentQuery(ctx, orgId, partner, service).Request(request).Execute()

Validate CRM enrichment query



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
	partner := "partner_example" // string | Partner (SALESFORCE or HUBSPOT)
	service := "service_example" // string | Service (CRM)
	request := *openapiclient.NewHandlerValidateQueryRequest("RecordQuery_example", "RecordType_example") // HandlerValidateQueryRequest | Query validation request

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.IntegrationAPI.ValidateEnrichmentQuery(context.Background(), orgId, partner, service).Request(request).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `IntegrationAPI.ValidateEnrichmentQuery``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `ValidateEnrichmentQuery`: HandlerValidateQueryResponse
	fmt.Fprintf(os.Stdout, "Response from `IntegrationAPI.ValidateEnrichmentQuery`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**orgId** | **string** | Organization ID | 
**partner** | **string** | Partner (SALESFORCE or HUBSPOT) | 
**service** | **string** | Service (CRM) | 

### Other Parameters

Other parameters are passed through a pointer to a apiValidateEnrichmentQueryRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------



 **request** | [**HandlerValidateQueryRequest**](HandlerValidateQueryRequest.md) | Query validation request | 

### Return type

[**HandlerValidateQueryResponse**](HandlerValidateQueryResponse.md)

### Authorization

[APIKeyAuth](../README.md#APIKeyAuth)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)

