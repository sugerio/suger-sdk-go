# UpdateProductPriceRequest

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Plans** | Pointer to [**[]UnifiedPlan**](UnifiedPlan.md) | Plans is the set of plans to update. AWS uses exactly one (planId omitted); Azure/GCP use one or more. | [optional] 
**PropagateToPrivateOffers** | Pointer to **bool** | PropagateToPrivateOffers, when true, opts this AWS product reprice into propagating the new list price to the product&#39;s released private offers: after the product change set succeeds, each private offer carrying a stored discount is re-priced as listRate*(1-discount/100) (offers without a stored discount are skipped). AWS-only; default false (behaviour unchanged). Azure percentage / GCP offers track list price natively and need no propagation. | [optional] 
**SkipProductUpdate** | Pointer to **bool** | SkipProductUpdate, when true, leaves the product&#39;s list price untouched and only re-prices the USAGE DIMENSIONS of the product&#39;s released private offers, from the CURRENT stored list price and each offer&#39;s stored discount. Use it to re-apply discounts after they drifted (e.g. an offer was repriced outside Suger, or a discount was backfilled later) without submitting a product change set. Offers priced with committed/upfront terms are not re-priced. AWS-only, must be sent without Plans, and honoured only by the product update-pricing endpoint — the offer update-pricing endpoint shares this request type but ignores this field. | [optional] 

## Methods

### NewUpdateProductPriceRequest

`func NewUpdateProductPriceRequest() *UpdateProductPriceRequest`

NewUpdateProductPriceRequest instantiates a new UpdateProductPriceRequest object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewUpdateProductPriceRequestWithDefaults

`func NewUpdateProductPriceRequestWithDefaults() *UpdateProductPriceRequest`

NewUpdateProductPriceRequestWithDefaults instantiates a new UpdateProductPriceRequest object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetPlans

`func (o *UpdateProductPriceRequest) GetPlans() []UnifiedPlan`

GetPlans returns the Plans field if non-nil, zero value otherwise.

### GetPlansOk

`func (o *UpdateProductPriceRequest) GetPlansOk() (*[]UnifiedPlan, bool)`

GetPlansOk returns a tuple with the Plans field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPlans

`func (o *UpdateProductPriceRequest) SetPlans(v []UnifiedPlan)`

SetPlans sets Plans field to given value.

### HasPlans

`func (o *UpdateProductPriceRequest) HasPlans() bool`

HasPlans returns a boolean if a field has been set.

### GetPropagateToPrivateOffers

`func (o *UpdateProductPriceRequest) GetPropagateToPrivateOffers() bool`

GetPropagateToPrivateOffers returns the PropagateToPrivateOffers field if non-nil, zero value otherwise.

### GetPropagateToPrivateOffersOk

`func (o *UpdateProductPriceRequest) GetPropagateToPrivateOffersOk() (*bool, bool)`

GetPropagateToPrivateOffersOk returns a tuple with the PropagateToPrivateOffers field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPropagateToPrivateOffers

`func (o *UpdateProductPriceRequest) SetPropagateToPrivateOffers(v bool)`

SetPropagateToPrivateOffers sets PropagateToPrivateOffers field to given value.

### HasPropagateToPrivateOffers

`func (o *UpdateProductPriceRequest) HasPropagateToPrivateOffers() bool`

HasPropagateToPrivateOffers returns a boolean if a field has been set.

### GetSkipProductUpdate

`func (o *UpdateProductPriceRequest) GetSkipProductUpdate() bool`

GetSkipProductUpdate returns the SkipProductUpdate field if non-nil, zero value otherwise.

### GetSkipProductUpdateOk

`func (o *UpdateProductPriceRequest) GetSkipProductUpdateOk() (*bool, bool)`

GetSkipProductUpdateOk returns a tuple with the SkipProductUpdate field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSkipProductUpdate

`func (o *UpdateProductPriceRequest) SetSkipProductUpdate(v bool)`

SetSkipProductUpdate sets SkipProductUpdate field to given value.

### HasSkipProductUpdate

`func (o *UpdateProductPriceRequest) HasSkipProductUpdate() bool`

HasSkipProductUpdate returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


