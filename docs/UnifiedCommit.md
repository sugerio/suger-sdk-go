# UnifiedCommit

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**BillingFrequency** | Pointer to [**UnifiedTerm**](UnifiedTerm.md) |  | [optional] 
**ContractDuration** | Pointer to [**UnifiedTerm**](UnifiedTerm.md) |  | [optional] 
**Key** | Pointer to **string** | Key locates AWS commits. Quantity is ignored by update-pricing; new AWS commits are not supported here. | [optional] 
**PaymentOption** | Pointer to [**UnifiedTerm**](UnifiedTerm.md) | Azure-only locator fields used when multiple recurrent prices share the same billing term. | [optional] 
**Quantity** | Pointer to **int32** |  | [optional] 
**Rate** | Pointer to **float32** | AWS commit rate / Azure recurrentPrice (PricePerPaymentInUsd) | [optional] 
**Term** | Pointer to [**UnifiedTerm**](UnifiedTerm.md) | Term is the billing term and is part of the locator. AWS -&gt; the commit/contract duration. Azure -&gt; matched against recurrentPrice.billingTerm. | [optional] 

## Methods

### NewUnifiedCommit

`func NewUnifiedCommit() *UnifiedCommit`

NewUnifiedCommit instantiates a new UnifiedCommit object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewUnifiedCommitWithDefaults

`func NewUnifiedCommitWithDefaults() *UnifiedCommit`

NewUnifiedCommitWithDefaults instantiates a new UnifiedCommit object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetBillingFrequency

`func (o *UnifiedCommit) GetBillingFrequency() UnifiedTerm`

GetBillingFrequency returns the BillingFrequency field if non-nil, zero value otherwise.

### GetBillingFrequencyOk

`func (o *UnifiedCommit) GetBillingFrequencyOk() (*UnifiedTerm, bool)`

GetBillingFrequencyOk returns a tuple with the BillingFrequency field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetBillingFrequency

`func (o *UnifiedCommit) SetBillingFrequency(v UnifiedTerm)`

SetBillingFrequency sets BillingFrequency field to given value.

### HasBillingFrequency

`func (o *UnifiedCommit) HasBillingFrequency() bool`

HasBillingFrequency returns a boolean if a field has been set.

### GetContractDuration

`func (o *UnifiedCommit) GetContractDuration() UnifiedTerm`

GetContractDuration returns the ContractDuration field if non-nil, zero value otherwise.

### GetContractDurationOk

`func (o *UnifiedCommit) GetContractDurationOk() (*UnifiedTerm, bool)`

GetContractDurationOk returns a tuple with the ContractDuration field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetContractDuration

`func (o *UnifiedCommit) SetContractDuration(v UnifiedTerm)`

SetContractDuration sets ContractDuration field to given value.

### HasContractDuration

`func (o *UnifiedCommit) HasContractDuration() bool`

HasContractDuration returns a boolean if a field has been set.

### GetKey

`func (o *UnifiedCommit) GetKey() string`

GetKey returns the Key field if non-nil, zero value otherwise.

### GetKeyOk

`func (o *UnifiedCommit) GetKeyOk() (*string, bool)`

GetKeyOk returns a tuple with the Key field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetKey

`func (o *UnifiedCommit) SetKey(v string)`

SetKey sets Key field to given value.

### HasKey

`func (o *UnifiedCommit) HasKey() bool`

HasKey returns a boolean if a field has been set.

### GetPaymentOption

`func (o *UnifiedCommit) GetPaymentOption() UnifiedTerm`

GetPaymentOption returns the PaymentOption field if non-nil, zero value otherwise.

### GetPaymentOptionOk

`func (o *UnifiedCommit) GetPaymentOptionOk() (*UnifiedTerm, bool)`

GetPaymentOptionOk returns a tuple with the PaymentOption field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPaymentOption

`func (o *UnifiedCommit) SetPaymentOption(v UnifiedTerm)`

SetPaymentOption sets PaymentOption field to given value.

### HasPaymentOption

`func (o *UnifiedCommit) HasPaymentOption() bool`

HasPaymentOption returns a boolean if a field has been set.

### GetQuantity

`func (o *UnifiedCommit) GetQuantity() int32`

GetQuantity returns the Quantity field if non-nil, zero value otherwise.

### GetQuantityOk

`func (o *UnifiedCommit) GetQuantityOk() (*int32, bool)`

GetQuantityOk returns a tuple with the Quantity field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetQuantity

`func (o *UnifiedCommit) SetQuantity(v int32)`

SetQuantity sets Quantity field to given value.

### HasQuantity

`func (o *UnifiedCommit) HasQuantity() bool`

HasQuantity returns a boolean if a field has been set.

### GetRate

`func (o *UnifiedCommit) GetRate() float32`

GetRate returns the Rate field if non-nil, zero value otherwise.

### GetRateOk

`func (o *UnifiedCommit) GetRateOk() (*float32, bool)`

GetRateOk returns a tuple with the Rate field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRate

`func (o *UnifiedCommit) SetRate(v float32)`

SetRate sets Rate field to given value.

### HasRate

`func (o *UnifiedCommit) HasRate() bool`

HasRate returns a boolean if a field has been set.

### GetTerm

`func (o *UnifiedCommit) GetTerm() UnifiedTerm`

GetTerm returns the Term field if non-nil, zero value otherwise.

### GetTermOk

`func (o *UnifiedCommit) GetTermOk() (*UnifiedTerm, bool)`

GetTermOk returns a tuple with the Term field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTerm

`func (o *UnifiedCommit) SetTerm(v UnifiedTerm)`

SetTerm sets Term field to given value.

### HasTerm

`func (o *UnifiedCommit) HasTerm() bool`

HasTerm returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


