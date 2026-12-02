# \EntitlementAPI

All URIs are relative to *https://api.suger.cloud*

Method | HTTP request | Description
------------- | ------------- | -------------
[**AddEntitlementCredit**](EntitlementAPI.md#AddEntitlementCredit) | **Post** /org/{orgId}/entitlement/{entitlementId}/addCredit | add entitlement credit
[**AdjustEntitlementRenewalUplift**](EntitlementAPI.md#AdjustEntitlementRenewalUplift) | **Post** /org/{orgId}/entitlement/{entitlementId}/renewal/adjustUplift | Adjust the renewal uplift for an entitlement
[**ApplyAddonToEntitlement**](EntitlementAPI.md#ApplyAddonToEntitlement) | **Post** /org/{orgId}/entitlement/{entitlementId}/addon | apply addon to entitlement
[**ApproveEntitlement**](EntitlementAPI.md#ApproveEntitlement) | **Post** /org/{orgId}/entitlement/{entitlementId}/approve | approve entitlement
[**CancelEntitlement**](EntitlementAPI.md#CancelEntitlement) | **Post** /org/{orgId}/entitlement/{entitlementId}/cancel | cancel entitlement
[**CreateBillingRefundRequests**](EntitlementAPI.md#CreateBillingRefundRequests) | **Post** /org/{orgId}/entitlement/{entitlementId}/refund | create billing refund requests
[**CreateEntitlement**](EntitlementAPI.md#CreateEntitlement) | **Post** /org/{orgId}/entitlement | create entitlement
[**DeleteEntitlementTerm**](EntitlementAPI.md#DeleteEntitlementTerm) | **Delete** /org/{orgId}/entitlement/{entitlementId}/entitlementTerm/{entitlementTermId} | delete entitlement term
[**DivideEntitlementCommit**](EntitlementAPI.md#DivideEntitlementCommit) | **Post** /org/{orgId}/entitlement/{entitlementId}/divideCommit | divide entitlement commit
[**GetEntitlement**](EntitlementAPI.md#GetEntitlement) | **Get** /org/{orgId}/entitlement/{entitlementId} | get entitlement
[**GetEntitlementPdf**](EntitlementAPI.md#GetEntitlementPdf) | **Get** /org/{orgId}/entitlement/{entitlementId}/pdf | get entitlement agreement PDF
[**GetEntitlementRenewalDraftOffer**](EntitlementAPI.md#GetEntitlementRenewalDraftOffer) | **Get** /org/{orgId}/entitlement/{entitlementId}/renewal/draftOffer | Get the draft renewal offer for an entitlement
[**GetEntitlementTerm**](EntitlementAPI.md#GetEntitlementTerm) | **Get** /org/{orgId}/entitlement/{entitlementId}/entitlementTerm/{entitlementTermId} | get entitlement term
[**ListBillingRefundInvoices**](EntitlementAPI.md#ListBillingRefundInvoices) | **Get** /org/{orgId}/entitlement/{entitlementId}/refund/invoice | list refundable invoices
[**ListBillingRefundRequests**](EntitlementAPI.md#ListBillingRefundRequests) | **Get** /org/{orgId}/entitlement/{entitlementId}/refund | list billing refund requests
[**ListEntitlementCancellationRequests**](EntitlementAPI.md#ListEntitlementCancellationRequests) | **Get** /org/{orgId}/entitlement/{entitlementId}/cancel | list entitlement cancellation requests
[**ListEntitlementTerms**](EntitlementAPI.md#ListEntitlementTerms) | **Get** /org/{orgId}/entitlement/{entitlementId}/entitlementTerm | list entitlement terms
[**ListEntitlements**](EntitlementAPI.md#ListEntitlements) | **Get** /org/{orgId}/entitlement | list entitlements
[**OptOutEntitlementRenewal**](EntitlementAPI.md#OptOutEntitlementRenewal) | **Post** /org/{orgId}/entitlement/{entitlementId}/renewal/optOut | Opt out of auto-renewal for an entitlement
[**QueryEntitlements**](EntitlementAPI.md#QueryEntitlements) | **Get** /org/{orgId}/entitlement/query | query entitlements
[**ScheduleEntitlementCancellation**](EntitlementAPI.md#ScheduleEntitlementCancellation) | **Post** /org/{orgId}/entitlement/{entitlementId}/scheduleCancellation | schedule entitlement cancellation
[**UnscheduleEntitlementCancellation**](EntitlementAPI.md#UnscheduleEntitlementCancellation) | **Post** /org/{orgId}/entitlement/{entitlementId}/unscheduleCancellation | unschedule entitlement cancellation
[**UpdateEntitlementMetaInfo**](EntitlementAPI.md#UpdateEntitlementMetaInfo) | **Patch** /org/{orgId}/entitlement/{entitlementId}/metaInfo | update entitlement meta info
[**UpdateEntitlementName**](EntitlementAPI.md#UpdateEntitlementName) | **Patch** /org/{orgId}/entitlement/{entitlementId}/entitlementName | update entitlement name
[**UpdateEntitlementPriceModel**](EntitlementAPI.md#UpdateEntitlementPriceModel) | **Patch** /org/{orgId}/entitlement/{entitlementId}/priceModel | update entitlement price model
[**UpdateEntitlementSeat**](EntitlementAPI.md#UpdateEntitlementSeat) | **Patch** /org/{orgId}/entitlement/{entitlementId}/seat | update seat for the active AZURE subscription
[**WithdrawEntitlementCancellationRequest**](EntitlementAPI.md#WithdrawEntitlementCancellationRequest) | **Post** /org/{orgId}/entitlement/{entitlementId}/cancel/withdraw | withdraw entitlement cancellation request



## AddEntitlementCredit

> AddEntitlementCreditResponse AddEntitlementCredit(ctx, orgId, entitlementId).Data(data).Execute()

add entitlement credit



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
	entitlementId := "entitlementId_example" // string | Entitlement ID
	data := *openapiclient.NewAddEntitlementCreditParams(float32(123), "EntitlementID_example", "OrganizationID_example") // AddEntitlementCreditParams | RequestBody

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.EntitlementAPI.AddEntitlementCredit(context.Background(), orgId, entitlementId).Data(data).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `EntitlementAPI.AddEntitlementCredit``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `AddEntitlementCredit`: AddEntitlementCreditResponse
	fmt.Fprintf(os.Stdout, "Response from `EntitlementAPI.AddEntitlementCredit`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**orgId** | **string** | Organization ID | 
**entitlementId** | **string** | Entitlement ID | 

### Other Parameters

Other parameters are passed through a pointer to a apiAddEntitlementCreditRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------


 **data** | [**AddEntitlementCreditParams**](AddEntitlementCreditParams.md) | RequestBody | 

### Return type

[**AddEntitlementCreditResponse**](AddEntitlementCreditResponse.md)

### Authorization

[APIKeyAuth](../README.md#APIKeyAuth)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## AdjustEntitlementRenewalUplift

> WorkloadEntitlement AdjustEntitlementRenewalUplift(ctx, orgId, entitlementId).Body(body).Execute()

Adjust the renewal uplift for an entitlement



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
	entitlementId := "entitlementId_example" // string | Entitlement ID
	body := *openapiclient.NewAwsRenewalAdjustUpliftInput() // AwsRenewalAdjustUpliftInput | Chosen uplift percentage

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.EntitlementAPI.AdjustEntitlementRenewalUplift(context.Background(), orgId, entitlementId).Body(body).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `EntitlementAPI.AdjustEntitlementRenewalUplift``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `AdjustEntitlementRenewalUplift`: WorkloadEntitlement
	fmt.Fprintf(os.Stdout, "Response from `EntitlementAPI.AdjustEntitlementRenewalUplift`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**orgId** | **string** | Organization ID | 
**entitlementId** | **string** | Entitlement ID | 

### Other Parameters

Other parameters are passed through a pointer to a apiAdjustEntitlementRenewalUpliftRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------


 **body** | [**AwsRenewalAdjustUpliftInput**](AwsRenewalAdjustUpliftInput.md) | Chosen uplift percentage | 

### Return type

[**WorkloadEntitlement**](WorkloadEntitlement.md)

### Authorization

No authorization required

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## ApplyAddonToEntitlement

> WorkloadEntitlement ApplyAddonToEntitlement(ctx, orgId, entitlementId).Data(data).Execute()

apply addon to entitlement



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
	entitlementId := "entitlementId_example" // string | Entitlement ID
	data := *openapiclient.NewBillingAddonRecord() // BillingAddonRecord | RequestBody

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.EntitlementAPI.ApplyAddonToEntitlement(context.Background(), orgId, entitlementId).Data(data).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `EntitlementAPI.ApplyAddonToEntitlement``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `ApplyAddonToEntitlement`: WorkloadEntitlement
	fmt.Fprintf(os.Stdout, "Response from `EntitlementAPI.ApplyAddonToEntitlement`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**orgId** | **string** | Organization ID | 
**entitlementId** | **string** | Entitlement ID | 

### Other Parameters

Other parameters are passed through a pointer to a apiApplyAddonToEntitlementRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------


 **data** | [**BillingAddonRecord**](BillingAddonRecord.md) | RequestBody | 

### Return type

[**WorkloadEntitlement**](WorkloadEntitlement.md)

### Authorization

[APIKeyAuth](../README.md#APIKeyAuth)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## ApproveEntitlement

> WorkloadEntitlement ApproveEntitlement(ctx, orgId, entitlementId).Execute()

approve entitlement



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
	entitlementId := "entitlementId_example" // string | Entitlement ID

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.EntitlementAPI.ApproveEntitlement(context.Background(), orgId, entitlementId).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `EntitlementAPI.ApproveEntitlement``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `ApproveEntitlement`: WorkloadEntitlement
	fmt.Fprintf(os.Stdout, "Response from `EntitlementAPI.ApproveEntitlement`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**orgId** | **string** | Organization ID | 
**entitlementId** | **string** | Entitlement ID | 

### Other Parameters

Other parameters are passed through a pointer to a apiApproveEntitlementRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------



### Return type

[**WorkloadEntitlement**](WorkloadEntitlement.md)

### Authorization

[APIKeyAuth](../README.md#APIKeyAuth)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## CancelEntitlement

> WorkloadEntitlement CancelEntitlement(ctx, orgId, entitlementId).Data(data).Execute()

cancel entitlement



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
	entitlementId := "entitlementId_example" // string | Entitlement ID
	data := *openapiclient.NewEntitlementCancellationRequestInput() // EntitlementCancellationRequestInput | Cancellation request body — reasonCode is required for AWS entitlements; ignored for Azure (optional)

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.EntitlementAPI.CancelEntitlement(context.Background(), orgId, entitlementId).Data(data).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `EntitlementAPI.CancelEntitlement``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `CancelEntitlement`: WorkloadEntitlement
	fmt.Fprintf(os.Stdout, "Response from `EntitlementAPI.CancelEntitlement`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**orgId** | **string** | Organization ID | 
**entitlementId** | **string** | Entitlement ID | 

### Other Parameters

Other parameters are passed through a pointer to a apiCancelEntitlementRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------


 **data** | [**EntitlementCancellationRequestInput**](EntitlementCancellationRequestInput.md) | Cancellation request body — reasonCode is required for AWS entitlements; ignored for Azure | 

### Return type

[**WorkloadEntitlement**](WorkloadEntitlement.md)

### Authorization

[APIKeyAuth](../README.md#APIKeyAuth)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## CreateBillingRefundRequests

> []OrmBillingRefundRequest CreateBillingRefundRequests(ctx, orgId, entitlementId).Data(data).Execute()

create billing refund requests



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
	entitlementId := "entitlementId_example" // string | Entitlement ID
	data := *openapiclient.NewCreateBillingRefundRequestsRequest([]openapiclient.CreateBillingRefundRequestItem{*openapiclient.NewCreateBillingRefundRequestItem(float32(123), "OriginalInvoiceId_example")}, openapiclient.BillingRefundReasonCode("INCORRECT_TERMS_ACCEPTED")) // CreateBillingRefundRequestsRequest | RequestBody

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.EntitlementAPI.CreateBillingRefundRequests(context.Background(), orgId, entitlementId).Data(data).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `EntitlementAPI.CreateBillingRefundRequests``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `CreateBillingRefundRequests`: []OrmBillingRefundRequest
	fmt.Fprintf(os.Stdout, "Response from `EntitlementAPI.CreateBillingRefundRequests`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**orgId** | **string** | Organization ID | 
**entitlementId** | **string** | Entitlement ID | 

### Other Parameters

Other parameters are passed through a pointer to a apiCreateBillingRefundRequestsRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------


 **data** | [**CreateBillingRefundRequestsRequest**](CreateBillingRefundRequestsRequest.md) | RequestBody | 

### Return type

[**[]OrmBillingRefundRequest**](OrmBillingRefundRequest.md)

### Authorization

[APIKeyAuth](../README.md#APIKeyAuth)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## CreateEntitlement

> WorkloadEntitlement CreateEntitlement(ctx, orgId).Data(data).Execute()

create entitlement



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
	data := *openapiclient.NewCreateEntitlementParams() // CreateEntitlementParams | RequestBody

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.EntitlementAPI.CreateEntitlement(context.Background(), orgId).Data(data).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `EntitlementAPI.CreateEntitlement``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `CreateEntitlement`: WorkloadEntitlement
	fmt.Fprintf(os.Stdout, "Response from `EntitlementAPI.CreateEntitlement`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**orgId** | **string** | Organization ID | 

### Other Parameters

Other parameters are passed through a pointer to a apiCreateEntitlementRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------

 **data** | [**CreateEntitlementParams**](CreateEntitlementParams.md) | RequestBody | 

### Return type

[**WorkloadEntitlement**](WorkloadEntitlement.md)

### Authorization

[APIKeyAuth](../README.md#APIKeyAuth)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## DeleteEntitlementTerm

> string DeleteEntitlementTerm(ctx, orgId, entitlementId, entitlementTermId).Execute()

delete entitlement term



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
	entitlementId := "entitlementId_example" // string | Entitlement ID
	entitlementTermId := "entitlementTermId_example" // string | Entitlement Term ID

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.EntitlementAPI.DeleteEntitlementTerm(context.Background(), orgId, entitlementId, entitlementTermId).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `EntitlementAPI.DeleteEntitlementTerm``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `DeleteEntitlementTerm`: string
	fmt.Fprintf(os.Stdout, "Response from `EntitlementAPI.DeleteEntitlementTerm`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**orgId** | **string** | Organization ID | 
**entitlementId** | **string** | Entitlement ID | 
**entitlementTermId** | **string** | Entitlement Term ID | 

### Other Parameters

Other parameters are passed through a pointer to a apiDeleteEntitlementTermRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------




### Return type

**string**

### Authorization

[APIKeyAuth](../README.md#APIKeyAuth)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## DivideEntitlementCommit

> string DivideEntitlementCommit(ctx, orgId, entitlementId).Data(data).Execute()

divide entitlement commit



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
	entitlementId := "entitlementId_example" // string | Entitlement ID
	data := *openapiclient.NewDivideEntitlementCommitParams() // DivideEntitlementCommitParams | RequestBody

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.EntitlementAPI.DivideEntitlementCommit(context.Background(), orgId, entitlementId).Data(data).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `EntitlementAPI.DivideEntitlementCommit``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `DivideEntitlementCommit`: string
	fmt.Fprintf(os.Stdout, "Response from `EntitlementAPI.DivideEntitlementCommit`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**orgId** | **string** | Organization ID | 
**entitlementId** | **string** | Entitlement ID | 

### Other Parameters

Other parameters are passed through a pointer to a apiDivideEntitlementCommitRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------


 **data** | [**DivideEntitlementCommitParams**](DivideEntitlementCommitParams.md) | RequestBody | 

### Return type

**string**

### Authorization

[APIKeyAuth](../README.md#APIKeyAuth)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## GetEntitlement

> WorkloadEntitlement GetEntitlement(ctx, orgId, entitlementId).Execute()

get entitlement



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
	entitlementId := "entitlementId_example" // string | Entitlement ID

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.EntitlementAPI.GetEntitlement(context.Background(), orgId, entitlementId).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `EntitlementAPI.GetEntitlement``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `GetEntitlement`: WorkloadEntitlement
	fmt.Fprintf(os.Stdout, "Response from `EntitlementAPI.GetEntitlement`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**orgId** | **string** | Organization ID | 
**entitlementId** | **string** | Entitlement ID | 

### Other Parameters

Other parameters are passed through a pointer to a apiGetEntitlementRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------



### Return type

[**WorkloadEntitlement**](WorkloadEntitlement.md)

### Authorization

[APIKeyAuth](../README.md#APIKeyAuth)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## GetEntitlementPdf

> string GetEntitlementPdf(ctx, orgId, entitlementId).Execute()

get entitlement agreement PDF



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
	entitlementId := "entitlementId_example" // string | Entitlement ID

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.EntitlementAPI.GetEntitlementPdf(context.Background(), orgId, entitlementId).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `EntitlementAPI.GetEntitlementPdf``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `GetEntitlementPdf`: string
	fmt.Fprintf(os.Stdout, "Response from `EntitlementAPI.GetEntitlementPdf`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**orgId** | **string** | Organization ID | 
**entitlementId** | **string** | Entitlement ID | 

### Other Parameters

Other parameters are passed through a pointer to a apiGetEntitlementPdfRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------



### Return type

**string**

### Authorization

[APIKeyAuth](../README.md#APIKeyAuth)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: text/plain

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## GetEntitlementRenewalDraftOffer

> WorkloadOffer GetEntitlementRenewalDraftOffer(ctx, orgId, entitlementId).Execute()

Get the draft renewal offer for an entitlement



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
	entitlementId := "entitlementId_example" // string | Entitlement ID

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.EntitlementAPI.GetEntitlementRenewalDraftOffer(context.Background(), orgId, entitlementId).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `EntitlementAPI.GetEntitlementRenewalDraftOffer``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `GetEntitlementRenewalDraftOffer`: WorkloadOffer
	fmt.Fprintf(os.Stdout, "Response from `EntitlementAPI.GetEntitlementRenewalDraftOffer`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**orgId** | **string** | Organization ID | 
**entitlementId** | **string** | Entitlement ID | 

### Other Parameters

Other parameters are passed through a pointer to a apiGetEntitlementRenewalDraftOfferRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------



### Return type

[**WorkloadOffer**](WorkloadOffer.md)

### Authorization

No authorization required

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## GetEntitlementTerm

> WorkloadEntitlementTerm GetEntitlementTerm(ctx, orgId, entitlementId, entitlementTermId).Execute()

get entitlement term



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
	entitlementId := "entitlementId_example" // string | Entitlement ID
	entitlementTermId := "entitlementTermId_example" // string | Entitlement Term ID

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.EntitlementAPI.GetEntitlementTerm(context.Background(), orgId, entitlementId, entitlementTermId).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `EntitlementAPI.GetEntitlementTerm``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `GetEntitlementTerm`: WorkloadEntitlementTerm
	fmt.Fprintf(os.Stdout, "Response from `EntitlementAPI.GetEntitlementTerm`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**orgId** | **string** | Organization ID | 
**entitlementId** | **string** | Entitlement ID | 
**entitlementTermId** | **string** | Entitlement Term ID | 

### Other Parameters

Other parameters are passed through a pointer to a apiGetEntitlementTermRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------




### Return type

[**WorkloadEntitlementTerm**](WorkloadEntitlementTerm.md)

### Authorization

[APIKeyAuth](../README.md#APIKeyAuth)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## ListBillingRefundInvoices

> []RefundableInvoice ListBillingRefundInvoices(ctx, orgId, entitlementId).AgreementId(agreementId).Execute()

list refundable invoices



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
	entitlementId := "entitlementId_example" // string | Entitlement ID
	agreementId := "agreementId_example" // string | Billing term's marketplace agreement id; defaults to the current term (optional)

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.EntitlementAPI.ListBillingRefundInvoices(context.Background(), orgId, entitlementId).AgreementId(agreementId).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `EntitlementAPI.ListBillingRefundInvoices``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `ListBillingRefundInvoices`: []RefundableInvoice
	fmt.Fprintf(os.Stdout, "Response from `EntitlementAPI.ListBillingRefundInvoices`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**orgId** | **string** | Organization ID | 
**entitlementId** | **string** | Entitlement ID | 

### Other Parameters

Other parameters are passed through a pointer to a apiListBillingRefundInvoicesRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------


 **agreementId** | **string** | Billing term&#39;s marketplace agreement id; defaults to the current term | 

### Return type

[**[]RefundableInvoice**](RefundableInvoice.md)

### Authorization

[APIKeyAuth](../README.md#APIKeyAuth)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## ListBillingRefundRequests

> CrudListBaseResponseOrmBillingRefundRequest ListBillingRefundRequests(ctx, orgId, entitlementId).PageSize(pageSize).PageNumber(pageNumber).Q(q).S(s).Execute()

list billing refund requests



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
	entitlementId := "entitlementId_example" // string | Entitlement ID
	pageSize := int32(56) // int32 | Number of items per page (default 20, max 200) (optional)
	pageNumber := int32(56) // int32 | Page number (default 1) (optional)
	q := "q_example" // string | LISP-style filter expression (e.g., '(= status \\ (optional)
	s := "s_example" // string | Sort fields: 'field:asc,field2:desc' or '-field,field2' format (e.g., 'creation_time:desc,status:asc' or '-creation_time,status') (optional)

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.EntitlementAPI.ListBillingRefundRequests(context.Background(), orgId, entitlementId).PageSize(pageSize).PageNumber(pageNumber).Q(q).S(s).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `EntitlementAPI.ListBillingRefundRequests``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `ListBillingRefundRequests`: CrudListBaseResponseOrmBillingRefundRequest
	fmt.Fprintf(os.Stdout, "Response from `EntitlementAPI.ListBillingRefundRequests`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**orgId** | **string** | Organization ID | 
**entitlementId** | **string** | Entitlement ID | 

### Other Parameters

Other parameters are passed through a pointer to a apiListBillingRefundRequestsRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------


 **pageSize** | **int32** | Number of items per page (default 20, max 200) | 
 **pageNumber** | **int32** | Page number (default 1) | 
 **q** | **string** | LISP-style filter expression (e.g., &#39;(&#x3D; status \\ | 
 **s** | **string** | Sort fields: &#39;field:asc,field2:desc&#39; or &#39;-field,field2&#39; format (e.g., &#39;creation_time:desc,status:asc&#39; or &#39;-creation_time,status&#39;) | 

### Return type

[**CrudListBaseResponseOrmBillingRefundRequest**](CrudListBaseResponseOrmBillingRefundRequest.md)

### Authorization

[APIKeyAuth](../README.md#APIKeyAuth)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## ListEntitlementCancellationRequests

> CrudListBaseResponseOrmEntitlementCancellationRequest ListEntitlementCancellationRequests(ctx, orgId, entitlementId).PageSize(pageSize).PageNumber(pageNumber).Q(q).S(s).Execute()

list entitlement cancellation requests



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
	entitlementId := "entitlementId_example" // string | Entitlement ID
	pageSize := int32(56) // int32 | Number of items per page (default 20, max 1000) (optional)
	pageNumber := int32(56) // int32 | Page number (default 1) (optional)
	q := "q_example" // string | LISP-style filter expression (e.g., '(= status \\ (optional)
	s := "s_example" // string | Sort fields: 'field:asc,field2:desc' or '-field,field2' format (e.g., 'created_at:desc,status:asc') (optional)

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.EntitlementAPI.ListEntitlementCancellationRequests(context.Background(), orgId, entitlementId).PageSize(pageSize).PageNumber(pageNumber).Q(q).S(s).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `EntitlementAPI.ListEntitlementCancellationRequests``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `ListEntitlementCancellationRequests`: CrudListBaseResponseOrmEntitlementCancellationRequest
	fmt.Fprintf(os.Stdout, "Response from `EntitlementAPI.ListEntitlementCancellationRequests`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**orgId** | **string** | Organization ID | 
**entitlementId** | **string** | Entitlement ID | 

### Other Parameters

Other parameters are passed through a pointer to a apiListEntitlementCancellationRequestsRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------


 **pageSize** | **int32** | Number of items per page (default 20, max 1000) | 
 **pageNumber** | **int32** | Page number (default 1) | 
 **q** | **string** | LISP-style filter expression (e.g., &#39;(&#x3D; status \\ | 
 **s** | **string** | Sort fields: &#39;field:asc,field2:desc&#39; or &#39;-field,field2&#39; format (e.g., &#39;created_at:desc,status:asc&#39;) | 

### Return type

[**CrudListBaseResponseOrmEntitlementCancellationRequest**](CrudListBaseResponseOrmEntitlementCancellationRequest.md)

### Authorization

[APIKeyAuth](../README.md#APIKeyAuth)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## ListEntitlementTerms

> []WorkloadEntitlementTerm ListEntitlementTerms(ctx, orgId, entitlementId).Execute()

list entitlement terms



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
	entitlementId := "entitlementId_example" // string | Entitlement ID

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.EntitlementAPI.ListEntitlementTerms(context.Background(), orgId, entitlementId).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `EntitlementAPI.ListEntitlementTerms``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `ListEntitlementTerms`: []WorkloadEntitlementTerm
	fmt.Fprintf(os.Stdout, "Response from `EntitlementAPI.ListEntitlementTerms`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**orgId** | **string** | Organization ID | 
**entitlementId** | **string** | Entitlement ID | 

### Other Parameters

Other parameters are passed through a pointer to a apiListEntitlementTermsRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------



### Return type

[**[]WorkloadEntitlementTerm**](WorkloadEntitlementTerm.md)

### Authorization

[APIKeyAuth](../README.md#APIKeyAuth)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## ListEntitlements

> []WorkloadEntitlement ListEntitlements(ctx, orgId).Partner(partner).ProductId(productId).OfferId(offerId).BuyerId(buyerId).ExternalId(externalId).AwsAccountId(awsAccountId).HubspotDealId(hubspotDealId).SalesforceOpportunityId(salesforceOpportunityId).Dynamics365OpportunityId(dynamics365OpportunityId).Limit(limit).Offset(offset).Execute()

list entitlements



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
	partner := "partner_example" // string | filter by partner (optional)
	productId := "productId_example" // string | filter by productId (optional)
	offerId := "offerId_example" // string | filter by offerId (optional)
	buyerId := "buyerId_example" // string | filter by buyerId (optional)
	externalId := "externalId_example" // string | filter by externalId (optional)
	awsAccountId := "awsAccountId_example" // string | filter by awsAccountId of the entitlement buyer (optional)
	hubspotDealId := "hubspotDealId_example" // string | filter by hubspotDealId (optional)
	salesforceOpportunityId := "salesforceOpportunityId_example" // string | filter by salesforceOpportunityId (optional)
	dynamics365OpportunityId := "dynamics365OpportunityId_example" // string | filter by Microsoft Dynamics 365 Opportunity ID (lowercased GUID, no braces) (optional)
	limit := int32(56) // int32 | List pagination size, default 1000, max value is 1000 (optional)
	offset := int32(56) // int32 | List pagination offset, default 0 (optional)

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.EntitlementAPI.ListEntitlements(context.Background(), orgId).Partner(partner).ProductId(productId).OfferId(offerId).BuyerId(buyerId).ExternalId(externalId).AwsAccountId(awsAccountId).HubspotDealId(hubspotDealId).SalesforceOpportunityId(salesforceOpportunityId).Dynamics365OpportunityId(dynamics365OpportunityId).Limit(limit).Offset(offset).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `EntitlementAPI.ListEntitlements``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `ListEntitlements`: []WorkloadEntitlement
	fmt.Fprintf(os.Stdout, "Response from `EntitlementAPI.ListEntitlements`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**orgId** | **string** | Organization ID | 

### Other Parameters

Other parameters are passed through a pointer to a apiListEntitlementsRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------

 **partner** | **string** | filter by partner | 
 **productId** | **string** | filter by productId | 
 **offerId** | **string** | filter by offerId | 
 **buyerId** | **string** | filter by buyerId | 
 **externalId** | **string** | filter by externalId | 
 **awsAccountId** | **string** | filter by awsAccountId of the entitlement buyer | 
 **hubspotDealId** | **string** | filter by hubspotDealId | 
 **salesforceOpportunityId** | **string** | filter by salesforceOpportunityId | 
 **dynamics365OpportunityId** | **string** | filter by Microsoft Dynamics 365 Opportunity ID (lowercased GUID, no braces) | 
 **limit** | **int32** | List pagination size, default 1000, max value is 1000 | 
 **offset** | **int32** | List pagination offset, default 0 | 

### Return type

[**[]WorkloadEntitlement**](WorkloadEntitlement.md)

### Authorization

[APIKeyAuth](../README.md#APIKeyAuth)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## OptOutEntitlementRenewal

> WorkloadEntitlement OptOutEntitlementRenewal(ctx, orgId, entitlementId).Execute()

Opt out of auto-renewal for an entitlement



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
	entitlementId := "entitlementId_example" // string | Entitlement ID

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.EntitlementAPI.OptOutEntitlementRenewal(context.Background(), orgId, entitlementId).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `EntitlementAPI.OptOutEntitlementRenewal``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `OptOutEntitlementRenewal`: WorkloadEntitlement
	fmt.Fprintf(os.Stdout, "Response from `EntitlementAPI.OptOutEntitlementRenewal`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**orgId** | **string** | Organization ID | 
**entitlementId** | **string** | Entitlement ID | 

### Other Parameters

Other parameters are passed through a pointer to a apiOptOutEntitlementRenewalRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------



### Return type

[**WorkloadEntitlement**](WorkloadEntitlement.md)

### Authorization

No authorization required

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## QueryEntitlements

> CrudListBaseResponseOrmWorkloadEntitlement QueryEntitlements(ctx, orgId).PageSize(pageSize).PageNumber(pageNumber).Q(q).S(s).Execute()

query entitlements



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
	pageSize := int32(56) // int32 | Number of items per page (default 20, max 1000) (optional)
	pageNumber := int32(56) // int32 | Page number (default 1) (optional)
	q := "q_example" // string | LISP-style filter expression (e.g., '(= status \\ (optional)
	s := "s_example" // string | Sort fields: 'field:asc,field2:desc' or '-field,field2' format (e.g., 'creation_time:desc,product_id:asc' or '-creation_time,product_id') (optional)

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.EntitlementAPI.QueryEntitlements(context.Background(), orgId).PageSize(pageSize).PageNumber(pageNumber).Q(q).S(s).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `EntitlementAPI.QueryEntitlements``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `QueryEntitlements`: CrudListBaseResponseOrmWorkloadEntitlement
	fmt.Fprintf(os.Stdout, "Response from `EntitlementAPI.QueryEntitlements`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**orgId** | **string** | Organization ID | 

### Other Parameters

Other parameters are passed through a pointer to a apiQueryEntitlementsRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------

 **pageSize** | **int32** | Number of items per page (default 20, max 1000) | 
 **pageNumber** | **int32** | Page number (default 1) | 
 **q** | **string** | LISP-style filter expression (e.g., &#39;(&#x3D; status \\ | 
 **s** | **string** | Sort fields: &#39;field:asc,field2:desc&#39; or &#39;-field,field2&#39; format (e.g., &#39;creation_time:desc,product_id:asc&#39; or &#39;-creation_time,product_id&#39;) | 

### Return type

[**CrudListBaseResponseOrmWorkloadEntitlement**](CrudListBaseResponseOrmWorkloadEntitlement.md)

### Authorization

[APIKeyAuth](../README.md#APIKeyAuth)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## ScheduleEntitlementCancellation

> WorkloadEntitlement ScheduleEntitlementCancellation(ctx, orgId, entitlementId).Data(data).Execute()

schedule entitlement cancellation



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
	entitlementId := "entitlementId_example" // string | Entitlement ID
	data := *openapiclient.NewCancellationSchedule() // CancellationSchedule | RequestBody

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.EntitlementAPI.ScheduleEntitlementCancellation(context.Background(), orgId, entitlementId).Data(data).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `EntitlementAPI.ScheduleEntitlementCancellation``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `ScheduleEntitlementCancellation`: WorkloadEntitlement
	fmt.Fprintf(os.Stdout, "Response from `EntitlementAPI.ScheduleEntitlementCancellation`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**orgId** | **string** | Organization ID | 
**entitlementId** | **string** | Entitlement ID | 

### Other Parameters

Other parameters are passed through a pointer to a apiScheduleEntitlementCancellationRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------


 **data** | [**CancellationSchedule**](CancellationSchedule.md) | RequestBody | 

### Return type

[**WorkloadEntitlement**](WorkloadEntitlement.md)

### Authorization

[APIKeyAuth](../README.md#APIKeyAuth)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## UnscheduleEntitlementCancellation

> WorkloadEntitlement UnscheduleEntitlementCancellation(ctx, orgId, entitlementId).Execute()

unschedule entitlement cancellation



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
	entitlementId := "entitlementId_example" // string | Entitlement ID

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.EntitlementAPI.UnscheduleEntitlementCancellation(context.Background(), orgId, entitlementId).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `EntitlementAPI.UnscheduleEntitlementCancellation``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `UnscheduleEntitlementCancellation`: WorkloadEntitlement
	fmt.Fprintf(os.Stdout, "Response from `EntitlementAPI.UnscheduleEntitlementCancellation`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**orgId** | **string** | Organization ID | 
**entitlementId** | **string** | Entitlement ID | 

### Other Parameters

Other parameters are passed through a pointer to a apiUnscheduleEntitlementCancellationRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------



### Return type

[**WorkloadEntitlement**](WorkloadEntitlement.md)

### Authorization

[APIKeyAuth](../README.md#APIKeyAuth)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## UpdateEntitlementMetaInfo

> WorkloadMetaInfo UpdateEntitlementMetaInfo(ctx, orgId, entitlementId).Data(data).Execute()

update entitlement meta info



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
	entitlementId := "entitlementId_example" // string | Entitlement ID
	data := *openapiclient.NewWorkloadMetaInfo() // WorkloadMetaInfo | Entitlement meta info to update

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.EntitlementAPI.UpdateEntitlementMetaInfo(context.Background(), orgId, entitlementId).Data(data).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `EntitlementAPI.UpdateEntitlementMetaInfo``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `UpdateEntitlementMetaInfo`: WorkloadMetaInfo
	fmt.Fprintf(os.Stdout, "Response from `EntitlementAPI.UpdateEntitlementMetaInfo`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**orgId** | **string** | Organization ID | 
**entitlementId** | **string** | Entitlement ID | 

### Other Parameters

Other parameters are passed through a pointer to a apiUpdateEntitlementMetaInfoRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------


 **data** | [**WorkloadMetaInfo**](WorkloadMetaInfo.md) | Entitlement meta info to update | 

### Return type

[**WorkloadMetaInfo**](WorkloadMetaInfo.md)

### Authorization

[APIKeyAuth](../README.md#APIKeyAuth)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## UpdateEntitlementName

> WorkloadEntitlement UpdateEntitlementName(ctx, orgId, entitlementId).Data(data).Execute()

update entitlement name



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
	entitlementId := "entitlementId_example" // string | Entitlement ID
	data := *openapiclient.NewLibUpdateEntitlementNameParams() // LibUpdateEntitlementNameParams | UpdateEntitlementNameParams

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.EntitlementAPI.UpdateEntitlementName(context.Background(), orgId, entitlementId).Data(data).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `EntitlementAPI.UpdateEntitlementName``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `UpdateEntitlementName`: WorkloadEntitlement
	fmt.Fprintf(os.Stdout, "Response from `EntitlementAPI.UpdateEntitlementName`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**orgId** | **string** | Organization ID | 
**entitlementId** | **string** | Entitlement ID | 

### Other Parameters

Other parameters are passed through a pointer to a apiUpdateEntitlementNameRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------


 **data** | [**LibUpdateEntitlementNameParams**](LibUpdateEntitlementNameParams.md) | UpdateEntitlementNameParams | 

### Return type

[**WorkloadEntitlement**](WorkloadEntitlement.md)

### Authorization

[APIKeyAuth](../README.md#APIKeyAuth)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## UpdateEntitlementPriceModel

> WorkloadEntitlement UpdateEntitlementPriceModel(ctx, orgId, entitlementId).Data(data).Execute()

update entitlement price model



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
	entitlementId := "entitlementId_example" // string | Entitlement ID
	data := *openapiclient.NewUpdateEntitlementPriceModelParams() // UpdateEntitlementPriceModelParams | Entitlement price model update params

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.EntitlementAPI.UpdateEntitlementPriceModel(context.Background(), orgId, entitlementId).Data(data).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `EntitlementAPI.UpdateEntitlementPriceModel``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `UpdateEntitlementPriceModel`: WorkloadEntitlement
	fmt.Fprintf(os.Stdout, "Response from `EntitlementAPI.UpdateEntitlementPriceModel`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**orgId** | **string** | Organization ID | 
**entitlementId** | **string** | Entitlement ID | 

### Other Parameters

Other parameters are passed through a pointer to a apiUpdateEntitlementPriceModelRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------


 **data** | [**UpdateEntitlementPriceModelParams**](UpdateEntitlementPriceModelParams.md) | Entitlement price model update params | 

### Return type

[**WorkloadEntitlement**](WorkloadEntitlement.md)

### Authorization

[APIKeyAuth](../README.md#APIKeyAuth)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## UpdateEntitlementSeat

> WorkloadEntitlement UpdateEntitlementSeat(ctx, orgId, entitlementId).NewSeat(newSeat).Execute()

update seat for the active AZURE subscription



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
	entitlementId := "entitlementId_example" // string | Entitlement ID
	newSeat := int32(56) // int32 | New seat number

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.EntitlementAPI.UpdateEntitlementSeat(context.Background(), orgId, entitlementId).NewSeat(newSeat).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `EntitlementAPI.UpdateEntitlementSeat``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `UpdateEntitlementSeat`: WorkloadEntitlement
	fmt.Fprintf(os.Stdout, "Response from `EntitlementAPI.UpdateEntitlementSeat`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**orgId** | **string** | Organization ID | 
**entitlementId** | **string** | Entitlement ID | 

### Other Parameters

Other parameters are passed through a pointer to a apiUpdateEntitlementSeatRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------


 **newSeat** | **int32** | New seat number | 

### Return type

[**WorkloadEntitlement**](WorkloadEntitlement.md)

### Authorization

[APIKeyAuth](../README.md#APIKeyAuth)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## WithdrawEntitlementCancellationRequest

> OrmEntitlementCancellationRequest WithdrawEntitlementCancellationRequest(ctx, orgId, entitlementId).Data(data).Execute()

withdraw entitlement cancellation request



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
	entitlementId := "entitlementId_example" // string | Entitlement ID
	data := *openapiclient.NewEntitlementCancellationRequestWithdraw() // EntitlementCancellationRequestWithdraw | Withdraw request body

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.EntitlementAPI.WithdrawEntitlementCancellationRequest(context.Background(), orgId, entitlementId).Data(data).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `EntitlementAPI.WithdrawEntitlementCancellationRequest``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `WithdrawEntitlementCancellationRequest`: OrmEntitlementCancellationRequest
	fmt.Fprintf(os.Stdout, "Response from `EntitlementAPI.WithdrawEntitlementCancellationRequest`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**orgId** | **string** | Organization ID | 
**entitlementId** | **string** | Entitlement ID | 

### Other Parameters

Other parameters are passed through a pointer to a apiWithdrawEntitlementCancellationRequestRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------


 **data** | [**EntitlementCancellationRequestWithdraw**](EntitlementCancellationRequestWithdraw.md) | Withdraw request body | 

### Return type

[**OrmEntitlementCancellationRequest**](OrmEntitlementCancellationRequest.md)

### Authorization

[APIKeyAuth](../README.md#APIKeyAuth)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)

