# \CosellAPI

All URIs are relative to *https://api.suger.cloud*

Method | HTTP request | Description
------------- | ------------- | -------------
[**AcceptLead**](CosellAPI.md#AcceptLead) | **Post** /org/{orgId}/cosell/lead/{leadId}/accept | Accept a co-sell lead invitation
[**AzureInvitePartnerCollaboration**](CosellAPI.md#AzureInvitePartnerCollaboration) | **Post** /org/{orgId}/cosell/partner/AZURE/referral/{referralId}/invitePartner | Invite a partner to collaborate on an Azure referral (Azure only)
[**AzureMicrosoftSolutionLookup**](CosellAPI.md#AzureMicrosoftSolutionLookup) | **Get** /org/{orgId}/cosell/partner/AZURE/microsoftSolutions/lookup/{searchTerm} | Search Microsoft first-party products for an Azure co-sell
[**AzureThirdPartySolutionLookup**](CosellAPI.md#AzureThirdPartySolutionLookup) | **Get** /org/{orgId}/cosell/partner/AZURE/thirdPartySolutions/lookup/{searchTerm} | Search third-party solutions for an Azure co-sell
[**BatchCreateCosellReferrals**](CosellAPI.md#BatchCreateCosellReferrals) | **Post** /org/{orgId}/cosell/referral/batchCreate | Batch create co-sell referrals
[**BatchPreviewCosellReferrals**](CosellAPI.md#BatchPreviewCosellReferrals) | **Post** /org/{orgId}/cosell/referral/batchPreview | Preview co-sell referrals mapped from CRM records
[**CreateCosellReferral**](CosellAPI.md#CreateCosellReferral) | **Post** /org/{orgId}/cosell/referral | Create one co-sell referral (outbound)
[**GetCosellDashboard**](CosellAPI.md#GetCosellDashboard) | **Get** /org/{orgId}/cosell/metric | Get co-sell dashboard / insights
[**GetCosellReferral**](CosellAPI.md#GetCosellReferral) | **Get** /org/{orgId}/cosell/referral/{referralId} | Get a co-sell referral by ID
[**GetLead**](CosellAPI.md#GetLead) | **Get** /org/{orgId}/cosell/lead/{leadId} | Get a co-sell lead by ID
[**GetPartnerContacts**](CosellAPI.md#GetPartnerContacts) | **Get** /org/{orgId}/cosell/partner_contact | List known partner contacts for a buyer company
[**GetReferralFundingRecommendation**](CosellAPI.md#GetReferralFundingRecommendation) | **Get** /org/{orgId}/cosell/referral/{referralId}/fundingRecommendation | Get a referral&#39;s AWS funding recommendation
[**ListCosellReferrals**](CosellAPI.md#ListCosellReferrals) | **Get** /org/{orgId}/cosell/referral | List co-sell referrals (inbound + outbound)
[**ListLeads**](CosellAPI.md#ListLeads) | **Get** /org/{orgId}/cosell/lead | List co-sell leads
[**PredictReferralQualityScore**](CosellAPI.md#PredictReferralQualityScore) | **Post** /org/{orgId}/cosell/referral/predict-quality-score | predict AWS opportunity quality score
[**ProposeCosellReferralUpdate**](CosellAPI.md#ProposeCosellReferralUpdate) | **Put** /org/{orgId}/cosell/referral/{referralId}/agentProposal | propose an AWS referral update for a person to approve
[**SearchPartnerConnections**](CosellAPI.md#SearchPartnerConnections) | **Post** /org/{orgId}/cosell/partner/AWS/searchPartner | Search AWS connected partners by name
[**SyncSingleReferral**](CosellAPI.md#SyncSingleReferral) | **Post** /org/{orgId}/cosell/referral/{referralId}/sync | Sync a single co-sell referral with the partner / CRM
[**UpdateCosellReferral**](CosellAPI.md#UpdateCosellReferral) | **Patch** /org/{orgId}/cosell/referral/{referralId} | Update a co-sell referral (incl. status / stage transitions)
[**ValidateReferral**](CosellAPI.md#ValidateReferral) | **Post** /org/{orgId}/cosell/referral/validate | Dry-run validate a co-sell referral against partner schema



## AcceptLead

> OperationExecutionDetails AcceptLead(ctx, orgId, leadId).Execute()

Accept a co-sell lead invitation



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
	leadId := "leadId_example" // string | Co-sell Lead ID

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.CosellAPI.AcceptLead(context.Background(), orgId, leadId).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `CosellAPI.AcceptLead``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `AcceptLead`: OperationExecutionDetails
	fmt.Fprintf(os.Stdout, "Response from `CosellAPI.AcceptLead`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**orgId** | **string** | Organization ID | 
**leadId** | **string** | Co-sell Lead ID | 

### Other Parameters

Other parameters are passed through a pointer to a apiAcceptLeadRequest struct via the builder pattern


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


## AzureInvitePartnerCollaboration

> map[string]interface{} AzureInvitePartnerCollaboration(ctx, orgId, referralId).Data(data).Execute()

Invite a partner to collaborate on an Azure referral (Azure only)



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
	referralId := "referralId_example" // string | Cosell Referral ID
	data := *openapiclient.NewInvitePartnerCollaborationRequest("AssistanceRequestCode_example", "Currency_example", float32(123), "EstimatedCloseDate_example", "Notes_example", "PartnerOrganizationId_example", "PartnerOrganizationName_example", []openapiclient.MicrosoftPartnerReferralSolution{*openapiclient.NewMicrosoftPartnerReferralSolution()}, []openapiclient.MicrosoftPartnerReferralPerson{*openapiclient.NewMicrosoftPartnerReferralPerson()}) // InvitePartnerCollaborationRequest | Invite partner collaboration request

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.CosellAPI.AzureInvitePartnerCollaboration(context.Background(), orgId, referralId).Data(data).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `CosellAPI.AzureInvitePartnerCollaboration``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `AzureInvitePartnerCollaboration`: map[string]interface{}
	fmt.Fprintf(os.Stdout, "Response from `CosellAPI.AzureInvitePartnerCollaboration`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**orgId** | **string** | Organization ID | 
**referralId** | **string** | Cosell Referral ID | 

### Other Parameters

Other parameters are passed through a pointer to a apiAzureInvitePartnerCollaborationRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------


 **data** | [**InvitePartnerCollaborationRequest**](InvitePartnerCollaborationRequest.md) | Invite partner collaboration request | 

### Return type

**map[string]interface{}**

### Authorization

[APIKeyAuth](../README.md#APIKeyAuth)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## AzureMicrosoftSolutionLookup

> MicrosoftSolutionLookupResponse AzureMicrosoftSolutionLookup(ctx, orgId, searchTerm).Execute()

Search Microsoft first-party products for an Azure co-sell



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
	searchTerm := "searchTerm_example" // string | Search term for Microsoft solution lookup

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.CosellAPI.AzureMicrosoftSolutionLookup(context.Background(), orgId, searchTerm).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `CosellAPI.AzureMicrosoftSolutionLookup``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `AzureMicrosoftSolutionLookup`: MicrosoftSolutionLookupResponse
	fmt.Fprintf(os.Stdout, "Response from `CosellAPI.AzureMicrosoftSolutionLookup`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**orgId** | **string** | Organization ID | 
**searchTerm** | **string** | Search term for Microsoft solution lookup | 

### Other Parameters

Other parameters are passed through a pointer to a apiAzureMicrosoftSolutionLookupRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------



### Return type

[**MicrosoftSolutionLookupResponse**](MicrosoftSolutionLookupResponse.md)

### Authorization

[APIKeyAuth](../README.md#APIKeyAuth)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## AzureThirdPartySolutionLookup

> ThirdPartySolutionLookupResponse AzureThirdPartySolutionLookup(ctx, orgId, searchTerm).Execute()

Search third-party solutions for an Azure co-sell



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
	searchTerm := "searchTerm_example" // string | Search term for third-party solution lookup

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.CosellAPI.AzureThirdPartySolutionLookup(context.Background(), orgId, searchTerm).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `CosellAPI.AzureThirdPartySolutionLookup``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `AzureThirdPartySolutionLookup`: ThirdPartySolutionLookupResponse
	fmt.Fprintf(os.Stdout, "Response from `CosellAPI.AzureThirdPartySolutionLookup`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**orgId** | **string** | Organization ID | 
**searchTerm** | **string** | Search term for third-party solution lookup | 

### Other Parameters

Other parameters are passed through a pointer to a apiAzureThirdPartySolutionLookupRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------



### Return type

[**ThirdPartySolutionLookupResponse**](ThirdPartySolutionLookupResponse.md)

### Authorization

[APIKeyAuth](../README.md#APIKeyAuth)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## BatchCreateCosellReferrals

> OperationExecutionDetails BatchCreateCosellReferrals(ctx, orgId).Data(data).Execute()

Batch create co-sell referrals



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
	data := *openapiclient.NewSharedBatchCreateCosellReferralsRequest(map[string]OrmCosellReferral{"key": *openapiclient.NewOrmCosellReferral()}, openapiclient.Partner(""), openapiclient.Partner("")) // SharedBatchCreateCosellReferralsRequest | Batch create request

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.CosellAPI.BatchCreateCosellReferrals(context.Background(), orgId).Data(data).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `CosellAPI.BatchCreateCosellReferrals``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `BatchCreateCosellReferrals`: OperationExecutionDetails
	fmt.Fprintf(os.Stdout, "Response from `CosellAPI.BatchCreateCosellReferrals`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**orgId** | **string** | Organization ID | 

### Other Parameters

Other parameters are passed through a pointer to a apiBatchCreateCosellReferralsRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------

 **data** | [**SharedBatchCreateCosellReferralsRequest**](SharedBatchCreateCosellReferralsRequest.md) | Batch create request | 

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


## BatchPreviewCosellReferrals

> []OrmCosellReferral BatchPreviewCosellReferrals(ctx, orgId).Data(data).Execute()

Preview co-sell referrals mapped from CRM records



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
	data := *openapiclient.NewStructsBatchPreviewCosellReferralsRequest(openapiclient.Partner(""), []string{"CrmRecordIds_example"}, openapiclient.Partner("")) // StructsBatchPreviewCosellReferralsRequest | Batch preview request

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.CosellAPI.BatchPreviewCosellReferrals(context.Background(), orgId).Data(data).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `CosellAPI.BatchPreviewCosellReferrals``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `BatchPreviewCosellReferrals`: []OrmCosellReferral
	fmt.Fprintf(os.Stdout, "Response from `CosellAPI.BatchPreviewCosellReferrals`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**orgId** | **string** | Organization ID | 

### Other Parameters

Other parameters are passed through a pointer to a apiBatchPreviewCosellReferralsRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------

 **data** | [**StructsBatchPreviewCosellReferralsRequest**](StructsBatchPreviewCosellReferralsRequest.md) | Batch preview request | 

### Return type

[**[]OrmCosellReferral**](OrmCosellReferral.md)

### Authorization

[APIKeyAuth](../README.md#APIKeyAuth)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## CreateCosellReferral

> OperationExecutionDetails CreateCosellReferral(ctx, orgId).Data(data).ForceCreate(forceCreate).Execute()

Create one co-sell referral (outbound)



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
	data := *openapiclient.NewOrmCosellReferral() // OrmCosellReferral | Cosell referral to create
	forceCreate := true // bool | Force creation in DB regardless of cloud partner submission result (optional)

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.CosellAPI.CreateCosellReferral(context.Background(), orgId).Data(data).ForceCreate(forceCreate).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `CosellAPI.CreateCosellReferral``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `CreateCosellReferral`: OperationExecutionDetails
	fmt.Fprintf(os.Stdout, "Response from `CosellAPI.CreateCosellReferral`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**orgId** | **string** | Organization ID | 

### Other Parameters

Other parameters are passed through a pointer to a apiCreateCosellReferralRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------

 **data** | [**OrmCosellReferral**](OrmCosellReferral.md) | Cosell referral to create | 
 **forceCreate** | **bool** | Force creation in DB regardless of cloud partner submission result | 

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


## GetCosellDashboard

> CosellDashboardData GetCosellDashboard(ctx, orgId).ContactId(contactId).Page(page).Period(period).Nocache(nocache).Action(action).Partner(partner).Status(status).Search(search).OffsetToken(offsetToken).PageSize(pageSize).Execute()

Get co-sell dashboard / insights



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
	contactId := "contactId_example" // string | Optional contact ID to filter referrals (legacy mode) (optional)
	page := "page_example" // string | Dashboard page: performance (default), actions, logs (optional)
	period := "period_example" // string | Time period: 7d, 30d (default), quarter, year (optional)
	nocache := true // bool | Bypass cache and force fresh data (optional)
	action := "action_example" // string | Filter by cosell action type (logs page only, e.g. AutoCreate) (optional)
	partner := "partner_example" // string | Filter by cloud partner (logs page only, e.g. AWS) (optional)
	status := "status_example" // string | Filter by Temporal execution status (logs page only). One of: Running, Completed, Failed, Canceled, Terminated, ContinuedAsNew, TimedOut. (optional)
	search := "search_example" // string | Search referrals by name, external ID, or UUID (logs page only) (optional)
	offsetToken := "offsetToken_example" // string | Pagination cursor for the logs page; echo the token from the previous response to fetch the next page (optional)
	pageSize := int32(56) // int32 | Page size (logs page only). 1–100, default 50. (optional)

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.CosellAPI.GetCosellDashboard(context.Background(), orgId).ContactId(contactId).Page(page).Period(period).Nocache(nocache).Action(action).Partner(partner).Status(status).Search(search).OffsetToken(offsetToken).PageSize(pageSize).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `CosellAPI.GetCosellDashboard``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `GetCosellDashboard`: CosellDashboardData
	fmt.Fprintf(os.Stdout, "Response from `CosellAPI.GetCosellDashboard`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**orgId** | **string** | Organization ID | 

### Other Parameters

Other parameters are passed through a pointer to a apiGetCosellDashboardRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------

 **contactId** | **string** | Optional contact ID to filter referrals (legacy mode) | 
 **page** | **string** | Dashboard page: performance (default), actions, logs | 
 **period** | **string** | Time period: 7d, 30d (default), quarter, year | 
 **nocache** | **bool** | Bypass cache and force fresh data | 
 **action** | **string** | Filter by cosell action type (logs page only, e.g. AutoCreate) | 
 **partner** | **string** | Filter by cloud partner (logs page only, e.g. AWS) | 
 **status** | **string** | Filter by Temporal execution status (logs page only). One of: Running, Completed, Failed, Canceled, Terminated, ContinuedAsNew, TimedOut. | 
 **search** | **string** | Search referrals by name, external ID, or UUID (logs page only) | 
 **offsetToken** | **string** | Pagination cursor for the logs page; echo the token from the previous response to fetch the next page | 
 **pageSize** | **int32** | Page size (logs page only). 1–100, default 50. | 

### Return type

[**CosellDashboardData**](CosellDashboardData.md)

### Authorization

[APIKeyAuth](../README.md#APIKeyAuth)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## GetCosellReferral

> OrmCosellReferral GetCosellReferral(ctx, orgId, referralId).Execute()

Get a co-sell referral by ID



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
	referralId := "referralId_example" // string | Cosell Referral ID

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.CosellAPI.GetCosellReferral(context.Background(), orgId, referralId).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `CosellAPI.GetCosellReferral``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `GetCosellReferral`: OrmCosellReferral
	fmt.Fprintf(os.Stdout, "Response from `CosellAPI.GetCosellReferral`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**orgId** | **string** | Organization ID | 
**referralId** | **string** | Cosell Referral ID | 

### Other Parameters

Other parameters are passed through a pointer to a apiGetCosellReferralRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------



### Return type

[**OrmCosellReferral**](OrmCosellReferral.md)

### Authorization

[APIKeyAuth](../README.md#APIKeyAuth)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## GetLead

> OrmCosellLead GetLead(ctx, orgId, leadId).Execute()

Get a co-sell lead by ID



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
	leadId := "leadId_example" // string | Co-sell Lead ID

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.CosellAPI.GetLead(context.Background(), orgId, leadId).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `CosellAPI.GetLead``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `GetLead`: OrmCosellLead
	fmt.Fprintf(os.Stdout, "Response from `CosellAPI.GetLead`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**orgId** | **string** | Organization ID | 
**leadId** | **string** | Co-sell Lead ID | 

### Other Parameters

Other parameters are passed through a pointer to a apiGetLeadRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------



### Return type

[**OrmCosellLead**](OrmCosellLead.md)

### Authorization

[APIKeyAuth](../README.md#APIKeyAuth)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## GetPartnerContacts

> PartnerContactsResponse GetPartnerContacts(ctx, orgId).CompanyDomain(companyDomain).Execute()

List known partner contacts for a buyer company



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
	companyDomain := "companyDomain_example" // string | Domain of the buyer company to look up

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.CosellAPI.GetPartnerContacts(context.Background(), orgId).CompanyDomain(companyDomain).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `CosellAPI.GetPartnerContacts``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `GetPartnerContacts`: PartnerContactsResponse
	fmt.Fprintf(os.Stdout, "Response from `CosellAPI.GetPartnerContacts`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**orgId** | **string** | Organization ID | 

### Other Parameters

Other parameters are passed through a pointer to a apiGetPartnerContactsRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------

 **companyDomain** | **string** | Domain of the buyer company to look up | 

### Return type

[**PartnerContactsResponse**](PartnerContactsResponse.md)

### Authorization

[APIKeyAuth](../README.md#APIKeyAuth)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## GetReferralFundingRecommendation

> ReferralFundingRecommendation GetReferralFundingRecommendation(ctx, orgId, referralId).TriggerId(triggerId).Execute()

Get a referral's AWS funding recommendation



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
	referralId := "referralId_example" // string | Co-sell Referral ID
	triggerId := "triggerId_example" // string | Funding card to run, from availableCards; defaults to the funding overview (optional)

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.CosellAPI.GetReferralFundingRecommendation(context.Background(), orgId, referralId).TriggerId(triggerId).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `CosellAPI.GetReferralFundingRecommendation``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `GetReferralFundingRecommendation`: ReferralFundingRecommendation
	fmt.Fprintf(os.Stdout, "Response from `CosellAPI.GetReferralFundingRecommendation`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**orgId** | **string** | Organization ID | 
**referralId** | **string** | Co-sell Referral ID | 

### Other Parameters

Other parameters are passed through a pointer to a apiGetReferralFundingRecommendationRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------


 **triggerId** | **string** | Funding card to run, from availableCards; defaults to the funding overview | 

### Return type

[**ReferralFundingRecommendation**](ReferralFundingRecommendation.md)

### Authorization

[APIKeyAuth](../README.md#APIKeyAuth)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## ListCosellReferrals

> ListCosellReferralsResponse ListCosellReferrals(ctx, orgId).PageSize(pageSize).PageNumber(pageNumber).Qs(qs).Q(q).Ss(ss).S(s).Fields(fields).EngagementScore(engagementScore).QualityScoreMin(qualityScoreMin).Execute()

List co-sell referrals (inbound + outbound)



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
	pageSize := int32(56) // int32 | Number of items per page (default 10, max 100) (optional)
	pageNumber := int32(56) // int32 | Page number (default 1) (optional)
	qs := "qs_example" // string | Query style: 'json' or 'lisp' (default 'lisp') (optional)
	q := "q_example" // string | Filter expression in the format specified by qs param (optional)
	ss := "ss_example" // string | Sort style: 'json' or 'simple' (default 'simple') (optional)
	s := "s_example" // string | Sort expression in the format specified by ss param (optional)
	fields := "fields_example" // string | Comma-separated columns and JSON paths to return (default all), e.g. id,name,status,metaInfo.partnerOps (optional)
	engagementScore := []string{"EngagementScore_example"} // []string | Keep AWS referrals whose ACE engagement score is one of these values (optional)
	qualityScoreMin := int32(56) // int32 | Keep AWS referrals whose ACE opportunity quality score is at least this value (0-100) (optional)

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.CosellAPI.ListCosellReferrals(context.Background(), orgId).PageSize(pageSize).PageNumber(pageNumber).Qs(qs).Q(q).Ss(ss).S(s).Fields(fields).EngagementScore(engagementScore).QualityScoreMin(qualityScoreMin).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `CosellAPI.ListCosellReferrals``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `ListCosellReferrals`: ListCosellReferralsResponse
	fmt.Fprintf(os.Stdout, "Response from `CosellAPI.ListCosellReferrals`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**orgId** | **string** | Organization ID | 

### Other Parameters

Other parameters are passed through a pointer to a apiListCosellReferralsRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------

 **pageSize** | **int32** | Number of items per page (default 10, max 100) | 
 **pageNumber** | **int32** | Page number (default 1) | 
 **qs** | **string** | Query style: &#39;json&#39; or &#39;lisp&#39; (default &#39;lisp&#39;) | 
 **q** | **string** | Filter expression in the format specified by qs param | 
 **ss** | **string** | Sort style: &#39;json&#39; or &#39;simple&#39; (default &#39;simple&#39;) | 
 **s** | **string** | Sort expression in the format specified by ss param | 
 **fields** | **string** | Comma-separated columns and JSON paths to return (default all), e.g. id,name,status,metaInfo.partnerOps | 
 **engagementScore** | **[]string** | Keep AWS referrals whose ACE engagement score is one of these values | 
 **qualityScoreMin** | **int32** | Keep AWS referrals whose ACE opportunity quality score is at least this value (0-100) | 

### Return type

[**ListCosellReferralsResponse**](ListCosellReferralsResponse.md)

### Authorization

[APIKeyAuth](../README.md#APIKeyAuth)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## ListLeads

> []OrmCosellLead ListLeads(ctx, orgId).InvitationStatus(invitationStatus).QualificationStatus(qualificationStatus).Status(status).SalesforceOpportunityId(salesforceOpportunityId).SalesforceAccountId(salesforceAccountId).HubspotCompanyId(hubspotCompanyId).HubspotDealId(hubspotDealId).Offset(offset).Limit(limit).Execute()

List co-sell leads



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
	invitationStatus := "invitationStatus_example" // string | Filter by invitation status: PENDING, ACCEPTED, REJECTED, EXPIRED (optional)
	qualificationStatus := "qualificationStatus_example" // string | Filter by qualification status (free text, e.g. Open, Research, Qualified, Disqualified) (optional)
	status := "status_example" // string | Filter by derived unified status (optional)
	salesforceOpportunityId := "salesforceOpportunityId_example" // string | Filter by the linked Salesforce Opportunity id (used by the Salesforce app's Opportunity-related lead panel) (optional)
	salesforceAccountId := "salesforceAccountId_example" // string | Filter by Salesforce Account: matches either the Account a lead was enriched FROM or the Account it is linked TO through CRM linkage. Used by the widget's Leads section on an Account or an Opportunity. (optional)
	hubspotCompanyId := "hubspotCompanyId_example" // string | Filter by the HubSpot Company a lead was enriched FROM. With hubspotDealId, matches either — the HubSpot deal card's leads. (optional)
	hubspotDealId := "hubspotDealId_example" // string | Filter by the HubSpot Deal a lead is linked TO. With hubspotCompanyId, matches either. (optional)
	offset := int32(56) // int32 | Pagination offset (default 0) (optional)
	limit := int32(56) // int32 | Page size, 1-200 (default 50) (optional)

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.CosellAPI.ListLeads(context.Background(), orgId).InvitationStatus(invitationStatus).QualificationStatus(qualificationStatus).Status(status).SalesforceOpportunityId(salesforceOpportunityId).SalesforceAccountId(salesforceAccountId).HubspotCompanyId(hubspotCompanyId).HubspotDealId(hubspotDealId).Offset(offset).Limit(limit).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `CosellAPI.ListLeads``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `ListLeads`: []OrmCosellLead
	fmt.Fprintf(os.Stdout, "Response from `CosellAPI.ListLeads`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**orgId** | **string** | Organization ID | 

### Other Parameters

Other parameters are passed through a pointer to a apiListLeadsRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------

 **invitationStatus** | **string** | Filter by invitation status: PENDING, ACCEPTED, REJECTED, EXPIRED | 
 **qualificationStatus** | **string** | Filter by qualification status (free text, e.g. Open, Research, Qualified, Disqualified) | 
 **status** | **string** | Filter by derived unified status | 
 **salesforceOpportunityId** | **string** | Filter by the linked Salesforce Opportunity id (used by the Salesforce app&#39;s Opportunity-related lead panel) | 
 **salesforceAccountId** | **string** | Filter by Salesforce Account: matches either the Account a lead was enriched FROM or the Account it is linked TO through CRM linkage. Used by the widget&#39;s Leads section on an Account or an Opportunity. | 
 **hubspotCompanyId** | **string** | Filter by the HubSpot Company a lead was enriched FROM. With hubspotDealId, matches either — the HubSpot deal card&#39;s leads. | 
 **hubspotDealId** | **string** | Filter by the HubSpot Deal a lead is linked TO. With hubspotCompanyId, matches either. | 
 **offset** | **int32** | Pagination offset (default 0) | 
 **limit** | **int32** | Page size, 1-200 (default 50) | 

### Return type

[**[]OrmCosellLead**](OrmCosellLead.md)

### Authorization

[APIKeyAuth](../README.md#APIKeyAuth)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## PredictReferralQualityScore

> StructsPredictQualityScoreResponse PredictReferralQualityScore(ctx, orgId).Data(data).Execute()

predict AWS opportunity quality score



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
	data := *openapiclient.NewStructsPredictQualityScoreRequest() // StructsPredictQualityScoreRequest | AWS ACE opportunity draft to score

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.CosellAPI.PredictReferralQualityScore(context.Background(), orgId).Data(data).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `CosellAPI.PredictReferralQualityScore``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `PredictReferralQualityScore`: StructsPredictQualityScoreResponse
	fmt.Fprintf(os.Stdout, "Response from `CosellAPI.PredictReferralQualityScore`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**orgId** | **string** | Organization ID | 

### Other Parameters

Other parameters are passed through a pointer to a apiPredictReferralQualityScoreRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------

 **data** | [**StructsPredictQualityScoreRequest**](StructsPredictQualityScoreRequest.md) | AWS ACE opportunity draft to score | 

### Return type

[**StructsPredictQualityScoreResponse**](StructsPredictQualityScoreResponse.md)

### Authorization

[APIKeyAuth](../README.md#APIKeyAuth)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## ProposeCosellReferralUpdate

> CosellAgentReferralState ProposeCosellReferralUpdate(ctx, orgId, referralId).Data(data).Execute()

propose an AWS referral update for a person to approve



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
	referralId := "referralId_example" // string | Referral ID
	data := *openapiclient.NewProposeCosellReferralUpdateRequest("SkillId_example", openapiclient.CosellAgentStatusCode("UPDATE_PROPOSED")) // ProposeCosellReferralUpdateRequest | The proposal or outcome

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.CosellAPI.ProposeCosellReferralUpdate(context.Background(), orgId, referralId).Data(data).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `CosellAPI.ProposeCosellReferralUpdate``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `ProposeCosellReferralUpdate`: CosellAgentReferralState
	fmt.Fprintf(os.Stdout, "Response from `CosellAPI.ProposeCosellReferralUpdate`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**orgId** | **string** | Organization ID | 
**referralId** | **string** | Referral ID | 

### Other Parameters

Other parameters are passed through a pointer to a apiProposeCosellReferralUpdateRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------


 **data** | [**ProposeCosellReferralUpdateRequest**](ProposeCosellReferralUpdateRequest.md) | The proposal or outcome | 

### Return type

[**CosellAgentReferralState**](CosellAgentReferralState.md)

### Authorization

[APIKeyAuth](../README.md#APIKeyAuth)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## SearchPartnerConnections

> []StructsPartnerConnectionSearchResult SearchPartnerConnections(ctx, orgId).Query(query).Limit(limit).Execute()

Search AWS connected partners by name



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
	query := "query_example" // string | Search query (partner name)
	limit := int32(56) // int32 | Maximum results (default 20, max 100) (optional)

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.CosellAPI.SearchPartnerConnections(context.Background(), orgId).Query(query).Limit(limit).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `CosellAPI.SearchPartnerConnections``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `SearchPartnerConnections`: []StructsPartnerConnectionSearchResult
	fmt.Fprintf(os.Stdout, "Response from `CosellAPI.SearchPartnerConnections`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**orgId** | **string** | Organization ID | 

### Other Parameters

Other parameters are passed through a pointer to a apiSearchPartnerConnectionsRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------

 **query** | **string** | Search query (partner name) | 
 **limit** | **int32** | Maximum results (default 20, max 100) | 

### Return type

[**[]StructsPartnerConnectionSearchResult**](StructsPartnerConnectionSearchResult.md)

### Authorization

No authorization required

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## SyncSingleReferral

> OperationExecutionDetails SyncSingleReferral(ctx, orgId, referralId).Direction(direction).Execute()

Sync a single co-sell referral with the partner / CRM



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
	referralId := "referralId_example" // string | Cosell Referral ID
	direction := "direction_example" // string | Sync direction: INBOUND or OUTBOUND (default INBOUND) (optional)

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.CosellAPI.SyncSingleReferral(context.Background(), orgId, referralId).Direction(direction).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `CosellAPI.SyncSingleReferral``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `SyncSingleReferral`: OperationExecutionDetails
	fmt.Fprintf(os.Stdout, "Response from `CosellAPI.SyncSingleReferral`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**orgId** | **string** | Organization ID | 
**referralId** | **string** | Cosell Referral ID | 

### Other Parameters

Other parameters are passed through a pointer to a apiSyncSingleReferralRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------


 **direction** | **string** | Sync direction: INBOUND or OUTBOUND (default INBOUND) | 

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


## UpdateCosellReferral

> OperationExecutionDetails UpdateCosellReferral(ctx, orgId, referralId).Data(data).IsLinkageUpdate(isLinkageUpdate).Merge(merge).AgentSkillId(agentSkillId).AgentRunId(agentRunId).Execute()

Update a co-sell referral (incl. status / stage transitions)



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
	referralId := "referralId_example" // string | Cosell Referral ID
	data := *openapiclient.NewOrmCosellReferral() // OrmCosellReferral | Cosell referral update data
	isLinkageUpdate := true // bool | When true, persist ONLY the CRM-linkage fields (salesforceOpportunityId / salesforceAccountId / hubspotDealId / dynamics365OpportunityId) and skip the partner update validator and outbound sync. The body's partner-opportunity content is ignored. Use this for an account/opportunity match that must link even when the referral's partner-opp would otherwise fail validation (e.g. an AWS referral at Committed stage still carrying solution \\ (optional)
	merge := true // bool | AWS and AZURE. Merge the body onto the stored referral, so it does not replace the whole record: omitted fields keep their stored values. The body must still set partner to AWS or AZURE. AI agents (an org OAuth app token through the Suger MCP server) can merge AWS referrals only. See the endpoint description for the full merge contract, its exceptions, and the cases that return 400. (optional)
	agentSkillId := "agentSkillId_example" // string | AI agents only, AWS: the id of the skill the update follows (e.g. referral-repair), recorded in the referral's agent history and counted toward that skill's 3-try limit. Ignored for other callers. (optional)
	agentRunId := "agentRunId_example" // string | AI agents only, AWS: the agent run the update belongs to, recorded in the referral's agent history. Set by Suger's own agent. Ignored for other callers. (optional)

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.CosellAPI.UpdateCosellReferral(context.Background(), orgId, referralId).Data(data).IsLinkageUpdate(isLinkageUpdate).Merge(merge).AgentSkillId(agentSkillId).AgentRunId(agentRunId).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `CosellAPI.UpdateCosellReferral``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `UpdateCosellReferral`: OperationExecutionDetails
	fmt.Fprintf(os.Stdout, "Response from `CosellAPI.UpdateCosellReferral`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**orgId** | **string** | Organization ID | 
**referralId** | **string** | Cosell Referral ID | 

### Other Parameters

Other parameters are passed through a pointer to a apiUpdateCosellReferralRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------


 **data** | [**OrmCosellReferral**](OrmCosellReferral.md) | Cosell referral update data | 
 **isLinkageUpdate** | **bool** | When true, persist ONLY the CRM-linkage fields (salesforceOpportunityId / salesforceAccountId / hubspotDealId / dynamics365OpportunityId) and skip the partner update validator and outbound sync. The body&#39;s partner-opportunity content is ignored. Use this for an account/opportunity match that must link even when the referral&#39;s partner-opp would otherwise fail validation (e.g. an AWS referral at Committed stage still carrying solution \\ | 
 **merge** | **bool** | AWS and AZURE. Merge the body onto the stored referral, so it does not replace the whole record: omitted fields keep their stored values. The body must still set partner to AWS or AZURE. AI agents (an org OAuth app token through the Suger MCP server) can merge AWS referrals only. See the endpoint description for the full merge contract, its exceptions, and the cases that return 400. | 
 **agentSkillId** | **string** | AI agents only, AWS: the id of the skill the update follows (e.g. referral-repair), recorded in the referral&#39;s agent history and counted toward that skill&#39;s 3-try limit. Ignored for other callers. | 
 **agentRunId** | **string** | AI agents only, AWS: the agent run the update belongs to, recorded in the referral&#39;s agent history. Set by Suger&#39;s own agent. Ignored for other callers. | 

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


## ValidateReferral

> StructsValidateReferralResponse ValidateReferral(ctx, orgId).Body(body).Execute()

Dry-run validate a co-sell referral against partner schema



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
	body := *openapiclient.NewStructsValidateReferralRequest() // StructsValidateReferralRequest | Validation request

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.CosellAPI.ValidateReferral(context.Background(), orgId).Body(body).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `CosellAPI.ValidateReferral``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `ValidateReferral`: StructsValidateReferralResponse
	fmt.Fprintf(os.Stdout, "Response from `CosellAPI.ValidateReferral`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**orgId** | **string** | Organization ID | 

### Other Parameters

Other parameters are passed through a pointer to a apiValidateReferralRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------

 **body** | [**StructsValidateReferralRequest**](StructsValidateReferralRequest.md) | Validation request | 

### Return type

[**StructsValidateReferralResponse**](StructsValidateReferralResponse.md)

### Authorization

[APIKeyAuth](../README.md#APIKeyAuth)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)

