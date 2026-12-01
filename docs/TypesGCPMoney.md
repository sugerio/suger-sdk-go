# TypesGCPMoney

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**CurrencyCode** | Pointer to **string** | The three-letter currency code defined in ISO 4217. | [optional] 
**Nanos** | Pointer to **int32** | Number of nano (10^-9) units of the amount. The value must be between -999,999,999 and +999,999,999 inclusive | [optional] 
**Units** | Pointer to **string** | The whole units of the amount. For example if currencyCode is \&quot;USD\&quot;, then 1 unit is one US dollar. | [optional] 

## Methods

### NewTypesGCPMoney

`func NewTypesGCPMoney() *TypesGCPMoney`

NewTypesGCPMoney instantiates a new TypesGCPMoney object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewTypesGCPMoneyWithDefaults

`func NewTypesGCPMoneyWithDefaults() *TypesGCPMoney`

NewTypesGCPMoneyWithDefaults instantiates a new TypesGCPMoney object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetCurrencyCode

`func (o *TypesGCPMoney) GetCurrencyCode() string`

GetCurrencyCode returns the CurrencyCode field if non-nil, zero value otherwise.

### GetCurrencyCodeOk

`func (o *TypesGCPMoney) GetCurrencyCodeOk() (*string, bool)`

GetCurrencyCodeOk returns a tuple with the CurrencyCode field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCurrencyCode

`func (o *TypesGCPMoney) SetCurrencyCode(v string)`

SetCurrencyCode sets CurrencyCode field to given value.

### HasCurrencyCode

`func (o *TypesGCPMoney) HasCurrencyCode() bool`

HasCurrencyCode returns a boolean if a field has been set.

### GetNanos

`func (o *TypesGCPMoney) GetNanos() int32`

GetNanos returns the Nanos field if non-nil, zero value otherwise.

### GetNanosOk

`func (o *TypesGCPMoney) GetNanosOk() (*int32, bool)`

GetNanosOk returns a tuple with the Nanos field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetNanos

`func (o *TypesGCPMoney) SetNanos(v int32)`

SetNanos sets Nanos field to given value.

### HasNanos

`func (o *TypesGCPMoney) HasNanos() bool`

HasNanos returns a boolean if a field has been set.

### GetUnits

`func (o *TypesGCPMoney) GetUnits() string`

GetUnits returns the Units field if non-nil, zero value otherwise.

### GetUnitsOk

`func (o *TypesGCPMoney) GetUnitsOk() (*string, bool)`

GetUnitsOk returns a tuple with the Units field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetUnits

`func (o *TypesGCPMoney) SetUnits(v string)`

SetUnits sets Units field to given value.

### HasUnits

`func (o *TypesGCPMoney) HasUnits() bool`

HasUnits returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


