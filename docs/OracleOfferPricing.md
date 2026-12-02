# OracleOfferPricing

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**BillingCycle** | Pointer to **string** | BillingCycle is the billing frequency, e.g. ONE_TIME. | [optional] 
**CurrencyType** | Pointer to **string** | CurrencyType is the ISO-4217 currency code, e.g. USD. | [optional] 
**TotalAmount** | Pointer to **int32** | TotalAmount is the total amount the offer costs. | [optional] 

## Methods

### NewOracleOfferPricing

`func NewOracleOfferPricing() *OracleOfferPricing`

NewOracleOfferPricing instantiates a new OracleOfferPricing object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewOracleOfferPricingWithDefaults

`func NewOracleOfferPricingWithDefaults() *OracleOfferPricing`

NewOracleOfferPricingWithDefaults instantiates a new OracleOfferPricing object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetBillingCycle

`func (o *OracleOfferPricing) GetBillingCycle() string`

GetBillingCycle returns the BillingCycle field if non-nil, zero value otherwise.

### GetBillingCycleOk

`func (o *OracleOfferPricing) GetBillingCycleOk() (*string, bool)`

GetBillingCycleOk returns a tuple with the BillingCycle field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetBillingCycle

`func (o *OracleOfferPricing) SetBillingCycle(v string)`

SetBillingCycle sets BillingCycle field to given value.

### HasBillingCycle

`func (o *OracleOfferPricing) HasBillingCycle() bool`

HasBillingCycle returns a boolean if a field has been set.

### GetCurrencyType

`func (o *OracleOfferPricing) GetCurrencyType() string`

GetCurrencyType returns the CurrencyType field if non-nil, zero value otherwise.

### GetCurrencyTypeOk

`func (o *OracleOfferPricing) GetCurrencyTypeOk() (*string, bool)`

GetCurrencyTypeOk returns a tuple with the CurrencyType field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCurrencyType

`func (o *OracleOfferPricing) SetCurrencyType(v string)`

SetCurrencyType sets CurrencyType field to given value.

### HasCurrencyType

`func (o *OracleOfferPricing) HasCurrencyType() bool`

HasCurrencyType returns a boolean if a field has been set.

### GetTotalAmount

`func (o *OracleOfferPricing) GetTotalAmount() int32`

GetTotalAmount returns the TotalAmount field if non-nil, zero value otherwise.

### GetTotalAmountOk

`func (o *OracleOfferPricing) GetTotalAmountOk() (*int32, bool)`

GetTotalAmountOk returns a tuple with the TotalAmount field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTotalAmount

`func (o *OracleOfferPricing) SetTotalAmount(v int32)`

SetTotalAmount sets TotalAmount field to given value.

### HasTotalAmount

`func (o *OracleOfferPricing) HasTotalAmount() bool`

HasTotalAmount returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


