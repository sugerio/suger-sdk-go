# StructsValidateReferralFieldError

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**AutoFixable** | Pointer to **bool** | AutoFixable says whether the AI auto-fix that runs when an AWS or GCP referral is created may repair this error, if the organization&#39;s AI credit and AI policy let it run. False means only the seller can fix it, on the deal or in its field mapping; the one exception is an AWS postal-code error, which clears when the fix sets a country without postal codes (such as the UAE). Absent for AZURE, whose create fills values in by fixed rules instead, and for an error that names no field. | [optional] 
**Field** | Pointer to **string** |  | [optional] 
**Message** | Pointer to **string** |  | [optional] 

## Methods

### NewStructsValidateReferralFieldError

`func NewStructsValidateReferralFieldError() *StructsValidateReferralFieldError`

NewStructsValidateReferralFieldError instantiates a new StructsValidateReferralFieldError object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewStructsValidateReferralFieldErrorWithDefaults

`func NewStructsValidateReferralFieldErrorWithDefaults() *StructsValidateReferralFieldError`

NewStructsValidateReferralFieldErrorWithDefaults instantiates a new StructsValidateReferralFieldError object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetAutoFixable

`func (o *StructsValidateReferralFieldError) GetAutoFixable() bool`

GetAutoFixable returns the AutoFixable field if non-nil, zero value otherwise.

### GetAutoFixableOk

`func (o *StructsValidateReferralFieldError) GetAutoFixableOk() (*bool, bool)`

GetAutoFixableOk returns a tuple with the AutoFixable field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAutoFixable

`func (o *StructsValidateReferralFieldError) SetAutoFixable(v bool)`

SetAutoFixable sets AutoFixable field to given value.

### HasAutoFixable

`func (o *StructsValidateReferralFieldError) HasAutoFixable() bool`

HasAutoFixable returns a boolean if a field has been set.

### GetField

`func (o *StructsValidateReferralFieldError) GetField() string`

GetField returns the Field field if non-nil, zero value otherwise.

### GetFieldOk

`func (o *StructsValidateReferralFieldError) GetFieldOk() (*string, bool)`

GetFieldOk returns a tuple with the Field field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetField

`func (o *StructsValidateReferralFieldError) SetField(v string)`

SetField sets Field field to given value.

### HasField

`func (o *StructsValidateReferralFieldError) HasField() bool`

HasField returns a boolean if a field has been set.

### GetMessage

`func (o *StructsValidateReferralFieldError) GetMessage() string`

GetMessage returns the Message field if non-nil, zero value otherwise.

### GetMessageOk

`func (o *StructsValidateReferralFieldError) GetMessageOk() (*string, bool)`

GetMessageOk returns a tuple with the Message field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMessage

`func (o *StructsValidateReferralFieldError) SetMessage(v string)`

SetMessage sets Message field to given value.

### HasMessage

`func (o *StructsValidateReferralFieldError) HasMessage() bool`

HasMessage returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


