# \FundingAPI

All URIs are relative to *https://api.suger.cloud*

Method | HTTP request | Description
------------- | ------------- | -------------
[**AttachFundingApplicationFile**](FundingAPI.md#AttachFundingApplicationFile) | **Post** /org/{orgId}/fundingApplication/{fundingApplicationId}/file | attach a file to a funding application draft
[**CreateFundingApplication**](FundingAPI.md#CreateFundingApplication) | **Post** /org/{orgId}/fundingApplication | create funding application
[**CreateFundingApplicationDraft**](FundingAPI.md#CreateFundingApplicationDraft) | **Post** /org/{orgId}/fundingApplication/draft | save a funding application draft
[**GetFundingApplication**](FundingAPI.md#GetFundingApplication) | **Get** /org/{orgId}/fundingApplication/{fundingApplicationId} | get funding application
[**ListFundingApplications**](FundingAPI.md#ListFundingApplications) | **Get** /org/{orgId}/fundingApplication | list funding applications
[**ListFundingBenefits**](FundingAPI.md#ListFundingBenefits) | **Get** /org/{orgId}/funding/benefit | list the organization&#39;s funding benefits
[**PreviewFundingApplicationFieldMapping**](FundingAPI.md#PreviewFundingApplicationFieldMapping) | **Post** /org/{orgId}/fundingApplication/fieldMapping/preview | preview funding application field mapping
[**SubmitFundingApplication**](FundingAPI.md#SubmitFundingApplication) | **Post** /org/{orgId}/fundingApplication/{fundingApplicationId}/submit | submit a funding application draft to AWS
[**ValidateFundingApplicationPayload**](FundingAPI.md#ValidateFundingApplicationPayload) | **Post** /org/{orgId}/fundingApplication/validate | validate funding application payload



## AttachFundingApplicationFile

> FundingApplicationDraftResponse AttachFundingApplicationFile(ctx, orgId, fundingApplicationId).Data(data).Execute()

attach a file to a funding application draft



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
	fundingApplicationId := "fundingApplicationId_example" // string | Funding Application ID
	data := *openapiclient.NewAttachFundingApplicationFileRequest("DocumentType_example", "FileName_example") // AttachFundingApplicationFileRequest | The file, inline

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.FundingAPI.AttachFundingApplicationFile(context.Background(), orgId, fundingApplicationId).Data(data).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `FundingAPI.AttachFundingApplicationFile``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `AttachFundingApplicationFile`: FundingApplicationDraftResponse
	fmt.Fprintf(os.Stdout, "Response from `FundingAPI.AttachFundingApplicationFile`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**orgId** | **string** | Organization ID | 
**fundingApplicationId** | **string** | Funding Application ID | 

### Other Parameters

Other parameters are passed through a pointer to a apiAttachFundingApplicationFileRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------


 **data** | [**AttachFundingApplicationFileRequest**](AttachFundingApplicationFileRequest.md) | The file, inline | 

### Return type

[**FundingApplicationDraftResponse**](FundingApplicationDraftResponse.md)

### Authorization

[APIKeyAuth](../README.md#APIKeyAuth)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## CreateFundingApplication

> OperationExecutionDetails CreateFundingApplication(ctx, orgId).Data(data).Execute()

create funding application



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
	data := *openapiclient.NewOrmFundingApplication() // OrmFundingApplication | The funding application to create or resubmit

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.FundingAPI.CreateFundingApplication(context.Background(), orgId).Data(data).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `FundingAPI.CreateFundingApplication``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `CreateFundingApplication`: OperationExecutionDetails
	fmt.Fprintf(os.Stdout, "Response from `FundingAPI.CreateFundingApplication`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**orgId** | **string** | Organization ID | 

### Other Parameters

Other parameters are passed through a pointer to a apiCreateFundingApplicationRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------

 **data** | [**OrmFundingApplication**](OrmFundingApplication.md) | The funding application to create or resubmit | 

### Return type

[**OperationExecutionDetails**](OperationExecutionDetails.md)

### Authorization

[APIKeyAuth](../README.md#APIKeyAuth)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## CreateFundingApplicationDraft

> FundingApplicationDraftResponse CreateFundingApplicationDraft(ctx, orgId).Data(data).Execute()

save a funding application draft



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
	data := *openapiclient.NewOrmFundingApplication() // OrmFundingApplication | The funding application to save as a draft

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.FundingAPI.CreateFundingApplicationDraft(context.Background(), orgId).Data(data).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `FundingAPI.CreateFundingApplicationDraft``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `CreateFundingApplicationDraft`: FundingApplicationDraftResponse
	fmt.Fprintf(os.Stdout, "Response from `FundingAPI.CreateFundingApplicationDraft`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**orgId** | **string** | Organization ID | 

### Other Parameters

Other parameters are passed through a pointer to a apiCreateFundingApplicationDraftRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------

 **data** | [**OrmFundingApplication**](OrmFundingApplication.md) | The funding application to save as a draft | 

### Return type

[**FundingApplicationDraftResponse**](FundingApplicationDraftResponse.md)

### Authorization

[APIKeyAuth](../README.md#APIKeyAuth)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## GetFundingApplication

> OrmFundingApplication GetFundingApplication(ctx, orgId, fundingApplicationId).Execute()

get funding application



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
	fundingApplicationId := "fundingApplicationId_example" // string | Funding Application ID

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.FundingAPI.GetFundingApplication(context.Background(), orgId, fundingApplicationId).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `FundingAPI.GetFundingApplication``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `GetFundingApplication`: OrmFundingApplication
	fmt.Fprintf(os.Stdout, "Response from `FundingAPI.GetFundingApplication`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**orgId** | **string** | Organization ID | 
**fundingApplicationId** | **string** | Funding Application ID | 

### Other Parameters

Other parameters are passed through a pointer to a apiGetFundingApplicationRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------



### Return type

[**OrmFundingApplication**](OrmFundingApplication.md)

### Authorization

[APIKeyAuth](../README.md#APIKeyAuth)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## ListFundingApplications

> CrudListBaseResponseOrmFundingApplication ListFundingApplications(ctx, orgId).PageSize(pageSize).PageNumber(pageNumber).Qs(qs).Q(q).Ss(ss).S(s).Execute()

list funding applications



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
	pageSize := int32(56) // int32 | Page size (default 20, max 100) (optional)
	pageNumber := int32(56) // int32 | Page number (default 1) (optional)
	qs := "qs_example" // string | Query style: 'json' or 'lisp' (default 'lisp') (optional)
	q := "q_example" // string | Filter expression in the format specified by qs param (optional)
	ss := "ss_example" // string | Sort style: 'json' or 'simple' (default 'simple') (optional)
	s := "s_example" // string | Sort expression in the format specified by ss param (optional)

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.FundingAPI.ListFundingApplications(context.Background(), orgId).PageSize(pageSize).PageNumber(pageNumber).Qs(qs).Q(q).Ss(ss).S(s).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `FundingAPI.ListFundingApplications``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `ListFundingApplications`: CrudListBaseResponseOrmFundingApplication
	fmt.Fprintf(os.Stdout, "Response from `FundingAPI.ListFundingApplications`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**orgId** | **string** | Organization ID | 

### Other Parameters

Other parameters are passed through a pointer to a apiListFundingApplicationsRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------

 **pageSize** | **int32** | Page size (default 20, max 100) | 
 **pageNumber** | **int32** | Page number (default 1) | 
 **qs** | **string** | Query style: &#39;json&#39; or &#39;lisp&#39; (default &#39;lisp&#39;) | 
 **q** | **string** | Filter expression in the format specified by qs param | 
 **ss** | **string** | Sort style: &#39;json&#39; or &#39;simple&#39; (default &#39;simple&#39;) | 
 **s** | **string** | Sort expression in the format specified by ss param | 

### Return type

[**CrudListBaseResponseOrmFundingApplication**](CrudListBaseResponseOrmFundingApplication.md)

### Authorization

[APIKeyAuth](../README.md#APIKeyAuth)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## ListFundingBenefits

> []FundingBenefit ListFundingBenefits(ctx, orgId).Program(program).Execute()

list the organization's funding benefits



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
	program := "program_example" // string | Filter by funding program (e.g. MAP, POC, MPOPP:Grow) or by family (MPOPP, PIF), case-insensitive (optional)

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.FundingAPI.ListFundingBenefits(context.Background(), orgId).Program(program).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `FundingAPI.ListFundingBenefits``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `ListFundingBenefits`: []FundingBenefit
	fmt.Fprintf(os.Stdout, "Response from `FundingAPI.ListFundingBenefits`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**orgId** | **string** | Organization ID | 

### Other Parameters

Other parameters are passed through a pointer to a apiListFundingBenefitsRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------

 **program** | **string** | Filter by funding program (e.g. MAP, POC, MPOPP:Grow) or by family (MPOPP, PIF), case-insensitive | 

### Return type

[**[]FundingBenefit**](FundingBenefit.md)

### Authorization

[APIKeyAuth](../README.md#APIKeyAuth)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## PreviewFundingApplicationFieldMapping

> StructsFundingApplicationFieldMappingPreviewResponse PreviewFundingApplicationFieldMapping(ctx, orgId).Data(data).Execute()

preview funding application field mapping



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
	data := *openapiclient.NewStructsFundingApplicationFieldMappingPreviewRequest() // StructsFundingApplicationFieldMappingPreviewRequest | RequestBody

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.FundingAPI.PreviewFundingApplicationFieldMapping(context.Background(), orgId).Data(data).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `FundingAPI.PreviewFundingApplicationFieldMapping``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `PreviewFundingApplicationFieldMapping`: StructsFundingApplicationFieldMappingPreviewResponse
	fmt.Fprintf(os.Stdout, "Response from `FundingAPI.PreviewFundingApplicationFieldMapping`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**orgId** | **string** | Organization ID | 

### Other Parameters

Other parameters are passed through a pointer to a apiPreviewFundingApplicationFieldMappingRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------

 **data** | [**StructsFundingApplicationFieldMappingPreviewRequest**](StructsFundingApplicationFieldMappingPreviewRequest.md) | RequestBody | 

### Return type

[**StructsFundingApplicationFieldMappingPreviewResponse**](StructsFundingApplicationFieldMappingPreviewResponse.md)

### Authorization

[APIKeyAuth](../README.md#APIKeyAuth)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## SubmitFundingApplication

> OperationExecutionDetails SubmitFundingApplication(ctx, orgId, fundingApplicationId).Execute()

submit a funding application draft to AWS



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
	fundingApplicationId := "fundingApplicationId_example" // string | Funding Application ID

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.FundingAPI.SubmitFundingApplication(context.Background(), orgId, fundingApplicationId).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `FundingAPI.SubmitFundingApplication``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `SubmitFundingApplication`: OperationExecutionDetails
	fmt.Fprintf(os.Stdout, "Response from `FundingAPI.SubmitFundingApplication`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**orgId** | **string** | Organization ID | 
**fundingApplicationId** | **string** | Funding Application ID | 

### Other Parameters

Other parameters are passed through a pointer to a apiSubmitFundingApplicationRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------



### Return type

[**OperationExecutionDetails**](OperationExecutionDetails.md)

### Authorization

[APIKeyAuth](../README.md#APIKeyAuth)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## ValidateFundingApplicationPayload

> StructsValidateFundingApplicationResponse ValidateFundingApplicationPayload(ctx, orgId).Data(data).Execute()

validate funding application payload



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
	data := *openapiclient.NewStructsValidateFundingApplicationRequest() // StructsValidateFundingApplicationRequest | RequestBody

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.FundingAPI.ValidateFundingApplicationPayload(context.Background(), orgId).Data(data).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `FundingAPI.ValidateFundingApplicationPayload``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `ValidateFundingApplicationPayload`: StructsValidateFundingApplicationResponse
	fmt.Fprintf(os.Stdout, "Response from `FundingAPI.ValidateFundingApplicationPayload`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**orgId** | **string** | Organization ID | 

### Other Parameters

Other parameters are passed through a pointer to a apiValidateFundingApplicationPayloadRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------

 **data** | [**StructsValidateFundingApplicationRequest**](StructsValidateFundingApplicationRequest.md) | RequestBody | 

### Return type

[**StructsValidateFundingApplicationResponse**](StructsValidateFundingApplicationResponse.md)

### Authorization

[APIKeyAuth](../README.md#APIKeyAuth)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)

