# AzureMarketplacePriceAndAvailabilityRecurrentPriceItem

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**BillingFrequency** | Pointer to [**AzureMarketplaceTerm**](AzureMarketplaceTerm.md) | billingFrequency defines the frequency of the billing for recurring price. | [optional] 
**BillingTerm** | Pointer to [**AzureMarketplaceTerm**](AzureMarketplaceTerm.md) |  | [optional] 
**ContractDuration** | Pointer to [**AzureMarketplaceTerm**](AzureMarketplaceTerm.md) | contractDuration defines the duration of the contract: month terms 1-120 (excluding multiples of 12 — use the year unit instead) or year terms 1-10. Custom (non-plan-derived) values require the early-access pricing schema 2026-07-01-preview1. | [optional] 
**FlexibleSchedule** | Pointer to [**AzureMarketplacePriceFlexibleSchedule**](AzureMarketplacePriceFlexibleSchedule.md) | flexibleSchedule defines the payment installments for flexible billing. | [optional] 
**PaymentOption** | Pointer to [**AzureMarketplaceTerm**](AzureMarketplaceTerm.md) |  | [optional] 
**PricePerPaymentInUsd** | Pointer to **float32** | Using omitempty | [optional] 
**Prices** | Pointer to [**[]AzureMarketplacePrice**](AzureMarketplacePrice.md) |  | [optional] 
**RenewalBehavior** | Pointer to **string** | renewalBehavior controls what the subscription renews into when its term ends (pricing schema 2026-07-01, SaaS only). Values: \&quot;renewToPrivateOffer\&quot; (renew on the private offer terms while it is active, then fall back to the selected public offer term), \&quot;renewToPublicOffer\&quot; (renew directly to the selected public offer term). The 2026-07-01-preview1 names renewToBaseAtEndOfPrivateOffer / renewToBaseAtEndOfSubscription are accepted on input and normalized to the GA values on write. Pair it with renewalContractDuration (the term the subscription renews into, which must be a term published on the base public plan) and renewalBillingFrequency (a billing frequency published with that term: month or year — flexible is not allowed for a renewal). All three travel together; payloads carrying them are stamped with the 2026-07-01 pricing schema. | [optional] 
**RenewalBillingFrequency** | Pointer to [**AzureMarketplaceTerm**](AzureMarketplaceTerm.md) |  | [optional] 
**RenewalContractDuration** | Pointer to [**AzureMarketplaceTerm**](AzureMarketplaceTerm.md) |  | [optional] 

## Methods

### NewAzureMarketplacePriceAndAvailabilityRecurrentPriceItem

`func NewAzureMarketplacePriceAndAvailabilityRecurrentPriceItem() *AzureMarketplacePriceAndAvailabilityRecurrentPriceItem`

NewAzureMarketplacePriceAndAvailabilityRecurrentPriceItem instantiates a new AzureMarketplacePriceAndAvailabilityRecurrentPriceItem object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewAzureMarketplacePriceAndAvailabilityRecurrentPriceItemWithDefaults

`func NewAzureMarketplacePriceAndAvailabilityRecurrentPriceItemWithDefaults() *AzureMarketplacePriceAndAvailabilityRecurrentPriceItem`

NewAzureMarketplacePriceAndAvailabilityRecurrentPriceItemWithDefaults instantiates a new AzureMarketplacePriceAndAvailabilityRecurrentPriceItem object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetBillingFrequency

`func (o *AzureMarketplacePriceAndAvailabilityRecurrentPriceItem) GetBillingFrequency() AzureMarketplaceTerm`

GetBillingFrequency returns the BillingFrequency field if non-nil, zero value otherwise.

### GetBillingFrequencyOk

`func (o *AzureMarketplacePriceAndAvailabilityRecurrentPriceItem) GetBillingFrequencyOk() (*AzureMarketplaceTerm, bool)`

GetBillingFrequencyOk returns a tuple with the BillingFrequency field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetBillingFrequency

`func (o *AzureMarketplacePriceAndAvailabilityRecurrentPriceItem) SetBillingFrequency(v AzureMarketplaceTerm)`

SetBillingFrequency sets BillingFrequency field to given value.

### HasBillingFrequency

`func (o *AzureMarketplacePriceAndAvailabilityRecurrentPriceItem) HasBillingFrequency() bool`

HasBillingFrequency returns a boolean if a field has been set.

### GetBillingTerm

`func (o *AzureMarketplacePriceAndAvailabilityRecurrentPriceItem) GetBillingTerm() AzureMarketplaceTerm`

GetBillingTerm returns the BillingTerm field if non-nil, zero value otherwise.

### GetBillingTermOk

`func (o *AzureMarketplacePriceAndAvailabilityRecurrentPriceItem) GetBillingTermOk() (*AzureMarketplaceTerm, bool)`

GetBillingTermOk returns a tuple with the BillingTerm field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetBillingTerm

`func (o *AzureMarketplacePriceAndAvailabilityRecurrentPriceItem) SetBillingTerm(v AzureMarketplaceTerm)`

SetBillingTerm sets BillingTerm field to given value.

### HasBillingTerm

`func (o *AzureMarketplacePriceAndAvailabilityRecurrentPriceItem) HasBillingTerm() bool`

HasBillingTerm returns a boolean if a field has been set.

### GetContractDuration

`func (o *AzureMarketplacePriceAndAvailabilityRecurrentPriceItem) GetContractDuration() AzureMarketplaceTerm`

GetContractDuration returns the ContractDuration field if non-nil, zero value otherwise.

### GetContractDurationOk

`func (o *AzureMarketplacePriceAndAvailabilityRecurrentPriceItem) GetContractDurationOk() (*AzureMarketplaceTerm, bool)`

GetContractDurationOk returns a tuple with the ContractDuration field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetContractDuration

`func (o *AzureMarketplacePriceAndAvailabilityRecurrentPriceItem) SetContractDuration(v AzureMarketplaceTerm)`

SetContractDuration sets ContractDuration field to given value.

### HasContractDuration

`func (o *AzureMarketplacePriceAndAvailabilityRecurrentPriceItem) HasContractDuration() bool`

HasContractDuration returns a boolean if a field has been set.

### GetFlexibleSchedule

`func (o *AzureMarketplacePriceAndAvailabilityRecurrentPriceItem) GetFlexibleSchedule() AzureMarketplacePriceFlexibleSchedule`

GetFlexibleSchedule returns the FlexibleSchedule field if non-nil, zero value otherwise.

### GetFlexibleScheduleOk

`func (o *AzureMarketplacePriceAndAvailabilityRecurrentPriceItem) GetFlexibleScheduleOk() (*AzureMarketplacePriceFlexibleSchedule, bool)`

GetFlexibleScheduleOk returns a tuple with the FlexibleSchedule field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetFlexibleSchedule

`func (o *AzureMarketplacePriceAndAvailabilityRecurrentPriceItem) SetFlexibleSchedule(v AzureMarketplacePriceFlexibleSchedule)`

SetFlexibleSchedule sets FlexibleSchedule field to given value.

### HasFlexibleSchedule

`func (o *AzureMarketplacePriceAndAvailabilityRecurrentPriceItem) HasFlexibleSchedule() bool`

HasFlexibleSchedule returns a boolean if a field has been set.

### GetPaymentOption

`func (o *AzureMarketplacePriceAndAvailabilityRecurrentPriceItem) GetPaymentOption() AzureMarketplaceTerm`

GetPaymentOption returns the PaymentOption field if non-nil, zero value otherwise.

### GetPaymentOptionOk

`func (o *AzureMarketplacePriceAndAvailabilityRecurrentPriceItem) GetPaymentOptionOk() (*AzureMarketplaceTerm, bool)`

GetPaymentOptionOk returns a tuple with the PaymentOption field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPaymentOption

`func (o *AzureMarketplacePriceAndAvailabilityRecurrentPriceItem) SetPaymentOption(v AzureMarketplaceTerm)`

SetPaymentOption sets PaymentOption field to given value.

### HasPaymentOption

`func (o *AzureMarketplacePriceAndAvailabilityRecurrentPriceItem) HasPaymentOption() bool`

HasPaymentOption returns a boolean if a field has been set.

### GetPricePerPaymentInUsd

`func (o *AzureMarketplacePriceAndAvailabilityRecurrentPriceItem) GetPricePerPaymentInUsd() float32`

GetPricePerPaymentInUsd returns the PricePerPaymentInUsd field if non-nil, zero value otherwise.

### GetPricePerPaymentInUsdOk

`func (o *AzureMarketplacePriceAndAvailabilityRecurrentPriceItem) GetPricePerPaymentInUsdOk() (*float32, bool)`

GetPricePerPaymentInUsdOk returns a tuple with the PricePerPaymentInUsd field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPricePerPaymentInUsd

`func (o *AzureMarketplacePriceAndAvailabilityRecurrentPriceItem) SetPricePerPaymentInUsd(v float32)`

SetPricePerPaymentInUsd sets PricePerPaymentInUsd field to given value.

### HasPricePerPaymentInUsd

`func (o *AzureMarketplacePriceAndAvailabilityRecurrentPriceItem) HasPricePerPaymentInUsd() bool`

HasPricePerPaymentInUsd returns a boolean if a field has been set.

### GetPrices

`func (o *AzureMarketplacePriceAndAvailabilityRecurrentPriceItem) GetPrices() []AzureMarketplacePrice`

GetPrices returns the Prices field if non-nil, zero value otherwise.

### GetPricesOk

`func (o *AzureMarketplacePriceAndAvailabilityRecurrentPriceItem) GetPricesOk() (*[]AzureMarketplacePrice, bool)`

GetPricesOk returns a tuple with the Prices field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPrices

`func (o *AzureMarketplacePriceAndAvailabilityRecurrentPriceItem) SetPrices(v []AzureMarketplacePrice)`

SetPrices sets Prices field to given value.

### HasPrices

`func (o *AzureMarketplacePriceAndAvailabilityRecurrentPriceItem) HasPrices() bool`

HasPrices returns a boolean if a field has been set.

### GetRenewalBehavior

`func (o *AzureMarketplacePriceAndAvailabilityRecurrentPriceItem) GetRenewalBehavior() string`

GetRenewalBehavior returns the RenewalBehavior field if non-nil, zero value otherwise.

### GetRenewalBehaviorOk

`func (o *AzureMarketplacePriceAndAvailabilityRecurrentPriceItem) GetRenewalBehaviorOk() (*string, bool)`

GetRenewalBehaviorOk returns a tuple with the RenewalBehavior field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRenewalBehavior

`func (o *AzureMarketplacePriceAndAvailabilityRecurrentPriceItem) SetRenewalBehavior(v string)`

SetRenewalBehavior sets RenewalBehavior field to given value.

### HasRenewalBehavior

`func (o *AzureMarketplacePriceAndAvailabilityRecurrentPriceItem) HasRenewalBehavior() bool`

HasRenewalBehavior returns a boolean if a field has been set.

### GetRenewalBillingFrequency

`func (o *AzureMarketplacePriceAndAvailabilityRecurrentPriceItem) GetRenewalBillingFrequency() AzureMarketplaceTerm`

GetRenewalBillingFrequency returns the RenewalBillingFrequency field if non-nil, zero value otherwise.

### GetRenewalBillingFrequencyOk

`func (o *AzureMarketplacePriceAndAvailabilityRecurrentPriceItem) GetRenewalBillingFrequencyOk() (*AzureMarketplaceTerm, bool)`

GetRenewalBillingFrequencyOk returns a tuple with the RenewalBillingFrequency field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRenewalBillingFrequency

`func (o *AzureMarketplacePriceAndAvailabilityRecurrentPriceItem) SetRenewalBillingFrequency(v AzureMarketplaceTerm)`

SetRenewalBillingFrequency sets RenewalBillingFrequency field to given value.

### HasRenewalBillingFrequency

`func (o *AzureMarketplacePriceAndAvailabilityRecurrentPriceItem) HasRenewalBillingFrequency() bool`

HasRenewalBillingFrequency returns a boolean if a field has been set.

### GetRenewalContractDuration

`func (o *AzureMarketplacePriceAndAvailabilityRecurrentPriceItem) GetRenewalContractDuration() AzureMarketplaceTerm`

GetRenewalContractDuration returns the RenewalContractDuration field if non-nil, zero value otherwise.

### GetRenewalContractDurationOk

`func (o *AzureMarketplacePriceAndAvailabilityRecurrentPriceItem) GetRenewalContractDurationOk() (*AzureMarketplaceTerm, bool)`

GetRenewalContractDurationOk returns a tuple with the RenewalContractDuration field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRenewalContractDuration

`func (o *AzureMarketplacePriceAndAvailabilityRecurrentPriceItem) SetRenewalContractDuration(v AzureMarketplaceTerm)`

SetRenewalContractDuration sets RenewalContractDuration field to given value.

### HasRenewalContractDuration

`func (o *AzureMarketplacePriceAndAvailabilityRecurrentPriceItem) HasRenewalContractDuration() bool`

HasRenewalContractDuration returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


