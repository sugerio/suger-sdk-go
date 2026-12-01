# SugerCommissionPreview

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Amount** | Pointer to **float32** | Amount is the computed commission. 0 is a legitimate resolved value (Percentage&#x3D;0, Fixed&#x3D;0, or deal-below-MinDealValue); see ComputeCommissionValue for the resolution rules. | [optional] 
**Currency** | Pointer to **string** | Currency is the ISO 4217 code paired with Amount. For Fixed Amount model this is ShareCurrency; for Percentage / TBD it rides the deal currency. | [optional] 
**GuardrailReason** | Pointer to [**StructsSugerCommissionGuardrailReason**](StructsSugerCommissionGuardrailReason.md) | GuardrailReason explains why the displayed amount may differ from a naive rate × deal-value computation, so the frontend can surface a caption without recomputing or needing the deal value. Empty when no guardrail applies. | [optional] 

## Methods

### NewSugerCommissionPreview

`func NewSugerCommissionPreview() *SugerCommissionPreview`

NewSugerCommissionPreview instantiates a new SugerCommissionPreview object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewSugerCommissionPreviewWithDefaults

`func NewSugerCommissionPreviewWithDefaults() *SugerCommissionPreview`

NewSugerCommissionPreviewWithDefaults instantiates a new SugerCommissionPreview object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetAmount

`func (o *SugerCommissionPreview) GetAmount() float32`

GetAmount returns the Amount field if non-nil, zero value otherwise.

### GetAmountOk

`func (o *SugerCommissionPreview) GetAmountOk() (*float32, bool)`

GetAmountOk returns a tuple with the Amount field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAmount

`func (o *SugerCommissionPreview) SetAmount(v float32)`

SetAmount sets Amount field to given value.

### HasAmount

`func (o *SugerCommissionPreview) HasAmount() bool`

HasAmount returns a boolean if a field has been set.

### GetCurrency

`func (o *SugerCommissionPreview) GetCurrency() string`

GetCurrency returns the Currency field if non-nil, zero value otherwise.

### GetCurrencyOk

`func (o *SugerCommissionPreview) GetCurrencyOk() (*string, bool)`

GetCurrencyOk returns a tuple with the Currency field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCurrency

`func (o *SugerCommissionPreview) SetCurrency(v string)`

SetCurrency sets Currency field to given value.

### HasCurrency

`func (o *SugerCommissionPreview) HasCurrency() bool`

HasCurrency returns a boolean if a field has been set.

### GetGuardrailReason

`func (o *SugerCommissionPreview) GetGuardrailReason() StructsSugerCommissionGuardrailReason`

GetGuardrailReason returns the GuardrailReason field if non-nil, zero value otherwise.

### GetGuardrailReasonOk

`func (o *SugerCommissionPreview) GetGuardrailReasonOk() (*StructsSugerCommissionGuardrailReason, bool)`

GetGuardrailReasonOk returns a tuple with the GuardrailReason field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetGuardrailReason

`func (o *SugerCommissionPreview) SetGuardrailReason(v StructsSugerCommissionGuardrailReason)`

SetGuardrailReason sets GuardrailReason field to given value.

### HasGuardrailReason

`func (o *SugerCommissionPreview) HasGuardrailReason() bool`

HasGuardrailReason returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


