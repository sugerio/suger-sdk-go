# \OfferAPI

All URIs are relative to *https://api.suger.cloud*

Method | HTTP request | Description
------------- | ------------- | -------------
[**CancelOffer**](OfferAPI.md#CancelOffer) | **Post** /org/{orgId}/offer/{offerId}/cancel | cancel offer
[**CreateOffer**](OfferAPI.md#CreateOffer) | **Post** /org/{orgId}/offer | create offer
[**CreateOrUpdateDraftOffer**](OfferAPI.md#CreateOrUpdateDraftOffer) | **Post** /org/{orgId}/draftOffer | create or update draft offer
[**DeleteOffer**](OfferAPI.md#DeleteOffer) | **Delete** /org/{orgId}/offer/{offerId} | delete offer
[**ExtendPrivateOfferExpiryDate**](OfferAPI.md#ExtendPrivateOfferExpiryDate) | **Post** /org/{orgId}/offer/{offerId}/extendExpiryDate | extend offer expiry date
[**GetOffer**](OfferAPI.md#GetOffer) | **Get** /org/{orgId}/offer/{offerId} | get offer
[**GetOfferByExternalId**](OfferAPI.md#GetOfferByExternalId) | **Get** /org/{orgId}/offerExternalId/{offerExternalId} | get offer by external ID
[**GetOfferEula**](OfferAPI.md#GetOfferEula) | **Get** /org/{orgId}/offer/{offerId}/eula | get offer EULA
[**GetOfferPdf**](OfferAPI.md#GetOfferPdf) | **Get** /org/{orgId}/offer/{offerId}/pdf | get offer PDF
[**GetOfferResellerEula**](OfferAPI.md#GetOfferResellerEula) | **Get** /org/{orgId}/offer/{offerId}/resellerEula | get offer reseller EULA
[**ListOffers**](OfferAPI.md#ListOffers) | **Get** /org/{orgId}/offer | list offers
[**QueryOffers**](OfferAPI.md#QueryOffers) | **Get** /org/{orgId}/offer/query | query offers
[**SendOfferNotifications**](OfferAPI.md#SendOfferNotifications) | **Post** /org/{orgId}/offer/{offerId}/notifyContacts | notify offer contacts
[**SyncOffer**](OfferAPI.md#SyncOffer) | **Post** /org/{orgId}/offer/{offerId}/sync | Sync Offer
[**UpdateOfferMetaInfo**](OfferAPI.md#UpdateOfferMetaInfo) | **Patch** /org/{orgId}/offer/{offerId}/metaInfo | update offer meta info
[**UpdateOfferPrice**](OfferAPI.md#UpdateOfferPrice) | **Patch** /org/{orgId}/offer/{offerId}/price | Update offer pricing (unified format)



## CancelOffer

> WorkloadOffer CancelOffer(ctx, orgId, offerId).Execute()

cancel offer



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
	offerId := "offerId_example" // string | Offer ID

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.OfferAPI.CancelOffer(context.Background(), orgId, offerId).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `OfferAPI.CancelOffer``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `CancelOffer`: WorkloadOffer
	fmt.Fprintf(os.Stdout, "Response from `OfferAPI.CancelOffer`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**orgId** | **string** | Organization ID | 
**offerId** | **string** | Offer ID | 

### Other Parameters

Other parameters are passed through a pointer to a apiCancelOfferRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------



### Return type

[**WorkloadOffer**](WorkloadOffer.md)

### Authorization

[APIKeyAuth](../README.md#APIKeyAuth)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## CreateOffer

> WorkloadOffer CreateOffer(ctx, orgId).Data(data).View(view).Execute()

create offer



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
	data := *openapiclient.NewWorkloadOffer() // WorkloadOffer | Offer to create
	view := "view_example" // string | Response format: 'id' or 'full' (default: full). 'id' returns an object holding only the created offer's id field, for callers that read nothing else; a full response repeats the whole stored offer, which can be several MB for an offer on an aggregator-shaped product. (optional)

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.OfferAPI.CreateOffer(context.Background(), orgId).Data(data).View(view).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `OfferAPI.CreateOffer``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `CreateOffer`: WorkloadOffer
	fmt.Fprintf(os.Stdout, "Response from `OfferAPI.CreateOffer`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**orgId** | **string** | Organization ID | 

### Other Parameters

Other parameters are passed through a pointer to a apiCreateOfferRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------

 **data** | [**WorkloadOffer**](WorkloadOffer.md) | Offer to create | 
 **view** | **string** | Response format: &#39;id&#39; or &#39;full&#39; (default: full). &#39;id&#39; returns an object holding only the created offer&#39;s id field, for callers that read nothing else; a full response repeats the whole stored offer, which can be several MB for an offer on an aggregator-shaped product. | 

### Return type

[**WorkloadOffer**](WorkloadOffer.md)

### Authorization

[APIKeyAuth](../README.md#APIKeyAuth)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## CreateOrUpdateDraftOffer

> WorkloadOffer CreateOrUpdateDraftOffer(ctx, orgId).Data(data).Contacts(contacts).View(view).Execute()

create or update draft offer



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
	data := *openapiclient.NewWorkloadOffer() // WorkloadOffer | the draft offer to create
	contacts := "contacts_example" // string | How to merge offer.ContactIds with the existing offer's contacts. REPLACE (default): the submitted list is the source of truth — contacts not in the body are dropped. UNION: merge the submitted contacts with what is already on the offer. Use UNION for partial updates that should not clobber contacts the user added separately. (optional)
	view := "view_example" // string | Response format: 'id' or 'full' (default: full). 'id' returns an object holding only the saved draft offer's id field, for callers that read nothing else; a full response repeats the whole stored offer, which can be several MB for an offer on an aggregator-shaped product. (optional)

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.OfferAPI.CreateOrUpdateDraftOffer(context.Background(), orgId).Data(data).Contacts(contacts).View(view).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `OfferAPI.CreateOrUpdateDraftOffer``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `CreateOrUpdateDraftOffer`: WorkloadOffer
	fmt.Fprintf(os.Stdout, "Response from `OfferAPI.CreateOrUpdateDraftOffer`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**orgId** | **string** | Organization ID | 

### Other Parameters

Other parameters are passed through a pointer to a apiCreateOrUpdateDraftOfferRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------

 **data** | [**WorkloadOffer**](WorkloadOffer.md) | the draft offer to create | 
 **contacts** | **string** | How to merge offer.ContactIds with the existing offer&#39;s contacts. REPLACE (default): the submitted list is the source of truth — contacts not in the body are dropped. UNION: merge the submitted contacts with what is already on the offer. Use UNION for partial updates that should not clobber contacts the user added separately. | 
 **view** | **string** | Response format: &#39;id&#39; or &#39;full&#39; (default: full). &#39;id&#39; returns an object holding only the saved draft offer&#39;s id field, for callers that read nothing else; a full response repeats the whole stored offer, which can be several MB for an offer on an aggregator-shaped product. | 

### Return type

[**WorkloadOffer**](WorkloadOffer.md)

### Authorization

[APIKeyAuth](../README.md#APIKeyAuth)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## DeleteOffer

> string DeleteOffer(ctx, orgId, offerId).Execute()

delete offer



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
	offerId := "offerId_example" // string | Offer ID

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.OfferAPI.DeleteOffer(context.Background(), orgId, offerId).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `OfferAPI.DeleteOffer``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `DeleteOffer`: string
	fmt.Fprintf(os.Stdout, "Response from `OfferAPI.DeleteOffer`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**orgId** | **string** | Organization ID | 
**offerId** | **string** | Offer ID | 

### Other Parameters

Other parameters are passed through a pointer to a apiDeleteOfferRequest struct via the builder pattern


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


## ExtendPrivateOfferExpiryDate

> WorkloadOffer ExtendPrivateOfferExpiryDate(ctx, orgId, offerId).NewExpiryDate(newExpiryDate).Execute()

extend offer expiry date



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
	offerId := "offerId_example" // string | Offer ID
	newExpiryDate := "newExpiryDate_example" // string | new expiry date in YYYY-MM-DD format

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.OfferAPI.ExtendPrivateOfferExpiryDate(context.Background(), orgId, offerId).NewExpiryDate(newExpiryDate).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `OfferAPI.ExtendPrivateOfferExpiryDate``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `ExtendPrivateOfferExpiryDate`: WorkloadOffer
	fmt.Fprintf(os.Stdout, "Response from `OfferAPI.ExtendPrivateOfferExpiryDate`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**orgId** | **string** | Organization ID | 
**offerId** | **string** | Offer ID | 

### Other Parameters

Other parameters are passed through a pointer to a apiExtendPrivateOfferExpiryDateRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------


 **newExpiryDate** | **string** | new expiry date in YYYY-MM-DD format | 

### Return type

[**WorkloadOffer**](WorkloadOffer.md)

### Authorization

[APIKeyAuth](../README.md#APIKeyAuth)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## GetOffer

> WorkloadOffer GetOffer(ctx, orgId, offerId).Execute()

get offer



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
	offerId := "offerId_example" // string | Offer ID

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.OfferAPI.GetOffer(context.Background(), orgId, offerId).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `OfferAPI.GetOffer``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `GetOffer`: WorkloadOffer
	fmt.Fprintf(os.Stdout, "Response from `OfferAPI.GetOffer`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**orgId** | **string** | Organization ID | 
**offerId** | **string** | Offer ID | 

### Other Parameters

Other parameters are passed through a pointer to a apiGetOfferRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------



### Return type

[**WorkloadOffer**](WorkloadOffer.md)

### Authorization

[APIKeyAuth](../README.md#APIKeyAuth)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## GetOfferByExternalId

> WorkloadOffer GetOfferByExternalId(ctx, orgId, offerExternalId).Execute()

get offer by external ID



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
	offerExternalId := "offerExternalId_example" // string | Offer External ID

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.OfferAPI.GetOfferByExternalId(context.Background(), orgId, offerExternalId).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `OfferAPI.GetOfferByExternalId``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `GetOfferByExternalId`: WorkloadOffer
	fmt.Fprintf(os.Stdout, "Response from `OfferAPI.GetOfferByExternalId`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**orgId** | **string** | Organization ID | 
**offerExternalId** | **string** | Offer External ID | 

### Other Parameters

Other parameters are passed through a pointer to a apiGetOfferByExternalIdRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------



### Return type

[**WorkloadOffer**](WorkloadOffer.md)

### Authorization

[APIKeyAuth](../README.md#APIKeyAuth)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## GetOfferEula

> string GetOfferEula(ctx, orgId, offerId).Format(format).Execute()

get offer EULA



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
	offerId := "offerId_example" // string | Offer ID
	format := "format_example" // string | response format in JSON or string (optional)

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.OfferAPI.GetOfferEula(context.Background(), orgId, offerId).Format(format).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `OfferAPI.GetOfferEula``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `GetOfferEula`: string
	fmt.Fprintf(os.Stdout, "Response from `OfferAPI.GetOfferEula`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**orgId** | **string** | Organization ID | 
**offerId** | **string** | Offer ID | 

### Other Parameters

Other parameters are passed through a pointer to a apiGetOfferEulaRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------


 **format** | **string** | response format in JSON or string | 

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


## GetOfferPdf

> string GetOfferPdf(ctx, orgId, offerId).Format(format).Execute()

get offer PDF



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
	offerId := "offerId_example" // string | Offer ID
	format := "format_example" // string | response format in JSON or string (optional)

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.OfferAPI.GetOfferPdf(context.Background(), orgId, offerId).Format(format).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `OfferAPI.GetOfferPdf``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `GetOfferPdf`: string
	fmt.Fprintf(os.Stdout, "Response from `OfferAPI.GetOfferPdf`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**orgId** | **string** | Organization ID | 
**offerId** | **string** | Offer ID | 

### Other Parameters

Other parameters are passed through a pointer to a apiGetOfferPdfRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------


 **format** | **string** | response format in JSON or string | 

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


## GetOfferResellerEula

> string GetOfferResellerEula(ctx, orgId, offerId).Format(format).Execute()

get offer reseller EULA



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
	offerId := "offerId_example" // string | Offer ID
	format := "format_example" // string | response format in JSON or string (optional)

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.OfferAPI.GetOfferResellerEula(context.Background(), orgId, offerId).Format(format).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `OfferAPI.GetOfferResellerEula``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `GetOfferResellerEula`: string
	fmt.Fprintf(os.Stdout, "Response from `OfferAPI.GetOfferResellerEula`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**orgId** | **string** | Organization ID | 
**offerId** | **string** | Offer ID | 

### Other Parameters

Other parameters are passed through a pointer to a apiGetOfferResellerEulaRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------


 **format** | **string** | response format in JSON or string | 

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


## ListOffers

> []WorkloadOffer ListOffers(ctx, orgId).Status(status).Partner(partner).OfferType(offerType).ProductId(productId).BuyerId(buyerId).HubspotDealId(hubspotDealId).SalesforceOpportunityId(salesforceOpportunityId).Dynamics365OpportunityId(dynamics365OpportunityId).ContactId(contactId).ChannelType(channelType).PricingType(pricingType).ProductType(productType).Limit(limit).Offset(offset).Execute()

list offers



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
	status := "status_example" // string | filter by offer status (optional)
	partner := "partner_example" // string | filter by partner (optional)
	offerType := "offerType_example" // string | filter by offerType (optional)
	productId := "productId_example" // string | filter by productId (optional)
	buyerId := "buyerId_example" // string | filter by buyerId (optional)
	hubspotDealId := "hubspotDealId_example" // string | filter by hubspot Deal ID (optional)
	salesforceOpportunityId := "salesforceOpportunityId_example" // string | filter by salesforce Opportunity ID (optional)
	dynamics365OpportunityId := "dynamics365OpportunityId_example" // string | filter by Microsoft Dynamics 365 Opportunity ID (lowercased GUID, no braces) (optional)
	contactId := "contactId_example" // string | filter by contactId (optional)
	channelType := "channelType_example" // string | filter by channelType (DIRECT, RESALE) (optional)
	pricingType := "pricingType_example" // string | filter by pricingType (CONTRACT, CUD, FIXED_FEE, etc.) (optional)
	productType := "productType_example" // string | filter by productType (AMI, SAAS, CONTAINER, etc.) (optional)
	limit := int32(56) // int32 | List pagination size, default 1000, max value is 1000 (optional)
	offset := int32(56) // int32 | List pagination offset, default 0 (optional)

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.OfferAPI.ListOffers(context.Background(), orgId).Status(status).Partner(partner).OfferType(offerType).ProductId(productId).BuyerId(buyerId).HubspotDealId(hubspotDealId).SalesforceOpportunityId(salesforceOpportunityId).Dynamics365OpportunityId(dynamics365OpportunityId).ContactId(contactId).ChannelType(channelType).PricingType(pricingType).ProductType(productType).Limit(limit).Offset(offset).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `OfferAPI.ListOffers``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `ListOffers`: []WorkloadOffer
	fmt.Fprintf(os.Stdout, "Response from `OfferAPI.ListOffers`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**orgId** | **string** | Organization ID | 

### Other Parameters

Other parameters are passed through a pointer to a apiListOffersRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------

 **status** | **string** | filter by offer status | 
 **partner** | **string** | filter by partner | 
 **offerType** | **string** | filter by offerType | 
 **productId** | **string** | filter by productId | 
 **buyerId** | **string** | filter by buyerId | 
 **hubspotDealId** | **string** | filter by hubspot Deal ID | 
 **salesforceOpportunityId** | **string** | filter by salesforce Opportunity ID | 
 **dynamics365OpportunityId** | **string** | filter by Microsoft Dynamics 365 Opportunity ID (lowercased GUID, no braces) | 
 **contactId** | **string** | filter by contactId | 
 **channelType** | **string** | filter by channelType (DIRECT, RESALE) | 
 **pricingType** | **string** | filter by pricingType (CONTRACT, CUD, FIXED_FEE, etc.) | 
 **productType** | **string** | filter by productType (AMI, SAAS, CONTAINER, etc.) | 
 **limit** | **int32** | List pagination size, default 1000, max value is 1000 | 
 **offset** | **int32** | List pagination offset, default 0 | 

### Return type

[**[]WorkloadOffer**](WorkloadOffer.md)

### Authorization

[APIKeyAuth](../README.md#APIKeyAuth)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## QueryOffers

> CrudListBaseResponseOrmWorkloadOffer QueryOffers(ctx, orgId).PageSize(pageSize).PageNumber(pageNumber).Fields(fields).Q(q).S(s).Search(search).Execute()

query offers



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
	fields := "fields_example" // string | Comma-separated fields to return (e.g., 'id,name,status'). Dot notation supported for JSONB paths (e.g., 'info.awsResaleAuthorizationId'). (optional)
	q := "q_example" // string | LISP-style filter expression (e.g., '(= status \\ (optional)
	s := "s_example" // string | Sort fields: 'field:asc,field2:desc' or '-field,field2' format (e.g., 'creation_time:desc,name:asc' or '-creation_time,name') (optional)
	search := "search_example" // string | Free-text substring search (case-insensitive, max 256 chars) over name, buyer name, product name, external_id, product_id, buyer_id, partner, service, offer_type, status, sub_status, currency, commit amount, expiry date, CRM opportunity/deal IDs, billing accounts, and AWS/Azure/GCP account IDs. Comma-separated terms are AND-combined (max 8 terms; more returns 400). Combines with q filters and s sort. (optional)

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.OfferAPI.QueryOffers(context.Background(), orgId).PageSize(pageSize).PageNumber(pageNumber).Fields(fields).Q(q).S(s).Search(search).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `OfferAPI.QueryOffers``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `QueryOffers`: CrudListBaseResponseOrmWorkloadOffer
	fmt.Fprintf(os.Stdout, "Response from `OfferAPI.QueryOffers`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**orgId** | **string** | Organization ID | 

### Other Parameters

Other parameters are passed through a pointer to a apiQueryOffersRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------

 **pageSize** | **int32** | Number of items per page (default 20, max 1000) | 
 **pageNumber** | **int32** | Page number (default 1) | 
 **fields** | **string** | Comma-separated fields to return (e.g., &#39;id,name,status&#39;). Dot notation supported for JSONB paths (e.g., &#39;info.awsResaleAuthorizationId&#39;). | 
 **q** | **string** | LISP-style filter expression (e.g., &#39;(&#x3D; status \\ | 
 **s** | **string** | Sort fields: &#39;field:asc,field2:desc&#39; or &#39;-field,field2&#39; format (e.g., &#39;creation_time:desc,name:asc&#39; or &#39;-creation_time,name&#39;) | 
 **search** | **string** | Free-text substring search (case-insensitive, max 256 chars) over name, buyer name, product name, external_id, product_id, buyer_id, partner, service, offer_type, status, sub_status, currency, commit amount, expiry date, CRM opportunity/deal IDs, billing accounts, and AWS/Azure/GCP account IDs. Comma-separated terms are AND-combined (max 8 terms; more returns 400). Combines with q filters and s sort. | 

### Return type

[**CrudListBaseResponseOrmWorkloadOffer**](CrudListBaseResponseOrmWorkloadOffer.md)

### Authorization

[APIKeyAuth](../README.md#APIKeyAuth)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## SendOfferNotifications

> string SendOfferNotifications(ctx, orgId, offerId).ContactIDs(contactIDs).Execute()

notify offer contacts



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
	offerId := "offerId_example" // string | Offer ID
	contactIDs := []string{"Property_example"} // []string | List of Contact IDs, if emoty or nil, send notifications to all contacts of the offer (optional)

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.OfferAPI.SendOfferNotifications(context.Background(), orgId, offerId).ContactIDs(contactIDs).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `OfferAPI.SendOfferNotifications``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `SendOfferNotifications`: string
	fmt.Fprintf(os.Stdout, "Response from `OfferAPI.SendOfferNotifications`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**orgId** | **string** | Organization ID | 
**offerId** | **string** | Offer ID | 

### Other Parameters

Other parameters are passed through a pointer to a apiSendOfferNotificationsRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------


 **contactIDs** | **[]string** | List of Contact IDs, if emoty or nil, send notifications to all contacts of the offer | 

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


## SyncOffer

> string SyncOffer(ctx, orgId, offerId).Execute()

Sync Offer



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
	offerId := "offerId_example" // string | Offer ID

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.OfferAPI.SyncOffer(context.Background(), orgId, offerId).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `OfferAPI.SyncOffer``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `SyncOffer`: string
	fmt.Fprintf(os.Stdout, "Response from `OfferAPI.SyncOffer`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**orgId** | **string** | Organization ID | 
**offerId** | **string** | Offer ID | 

### Other Parameters

Other parameters are passed through a pointer to a apiSyncOfferRequest struct via the builder pattern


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


## UpdateOfferMetaInfo

> WorkloadMetaInfo UpdateOfferMetaInfo(ctx, orgId, offerId).Data(data).Execute()

update offer meta info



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
	offerId := "offerId_example" // string | Offer ID
	data := *openapiclient.NewWorkloadMetaInfo() // WorkloadMetaInfo | Offer meta info to update

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.OfferAPI.UpdateOfferMetaInfo(context.Background(), orgId, offerId).Data(data).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `OfferAPI.UpdateOfferMetaInfo``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `UpdateOfferMetaInfo`: WorkloadMetaInfo
	fmt.Fprintf(os.Stdout, "Response from `OfferAPI.UpdateOfferMetaInfo`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**orgId** | **string** | Organization ID | 
**offerId** | **string** | Offer ID | 

### Other Parameters

Other parameters are passed through a pointer to a apiUpdateOfferMetaInfoRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------


 **data** | [**WorkloadMetaInfo**](WorkloadMetaInfo.md) | Offer meta info to update | 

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


## UpdateOfferPrice

> UpdateProductPriceResponse UpdateOfferPrice(ctx, orgId, offerId).Data(data).Execute()

Update offer pricing (unified format)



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
	offerId := "offerId_example" // string | Offer ID
	data := *openapiclient.NewUpdateProductPriceRequest() // UpdateProductPriceRequest | the unified pricing changes

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.OfferAPI.UpdateOfferPrice(context.Background(), orgId, offerId).Data(data).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `OfferAPI.UpdateOfferPrice``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `UpdateOfferPrice`: UpdateProductPriceResponse
	fmt.Fprintf(os.Stdout, "Response from `OfferAPI.UpdateOfferPrice`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**orgId** | **string** | Organization ID | 
**offerId** | **string** | Offer ID | 

### Other Parameters

Other parameters are passed through a pointer to a apiUpdateOfferPriceRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------


 **data** | [**UpdateProductPriceRequest**](UpdateProductPriceRequest.md) | the unified pricing changes | 

### Return type

[**UpdateProductPriceResponse**](UpdateProductPriceResponse.md)

### Authorization

[APIKeyAuth](../README.md#APIKeyAuth)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)

