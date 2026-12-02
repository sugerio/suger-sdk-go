# CosellMonthlyTCV

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Month** | Pointer to **string** |  | [optional] 
**Tcv** | Pointer to [**[]CosellTCVByMonth**](CosellTCVByMonth.md) |  | [optional] 

## Methods

### NewCosellMonthlyTCV

`func NewCosellMonthlyTCV() *CosellMonthlyTCV`

NewCosellMonthlyTCV instantiates a new CosellMonthlyTCV object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewCosellMonthlyTCVWithDefaults

`func NewCosellMonthlyTCVWithDefaults() *CosellMonthlyTCV`

NewCosellMonthlyTCVWithDefaults instantiates a new CosellMonthlyTCV object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetMonth

`func (o *CosellMonthlyTCV) GetMonth() string`

GetMonth returns the Month field if non-nil, zero value otherwise.

### GetMonthOk

`func (o *CosellMonthlyTCV) GetMonthOk() (*string, bool)`

GetMonthOk returns a tuple with the Month field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMonth

`func (o *CosellMonthlyTCV) SetMonth(v string)`

SetMonth sets Month field to given value.

### HasMonth

`func (o *CosellMonthlyTCV) HasMonth() bool`

HasMonth returns a boolean if a field has been set.

### GetTcv

`func (o *CosellMonthlyTCV) GetTcv() []CosellTCVByMonth`

GetTcv returns the Tcv field if non-nil, zero value otherwise.

### GetTcvOk

`func (o *CosellMonthlyTCV) GetTcvOk() (*[]CosellTCVByMonth, bool)`

GetTcvOk returns a tuple with the Tcv field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTcv

`func (o *CosellMonthlyTCV) SetTcv(v []CosellTCVByMonth)`

SetTcv sets Tcv field to given value.

### HasTcv

`func (o *CosellMonthlyTCV) HasTcv() bool`

HasTcv returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


