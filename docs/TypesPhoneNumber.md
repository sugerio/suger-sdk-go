# TypesPhoneNumber

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**E164Number** | Pointer to **string** |  | [optional] 
**Extension** | Pointer to **string** |  | [optional] 
**ShortCode** | Pointer to [**TypesShortCode**](TypesShortCode.md) |  | [optional] 

## Methods

### NewTypesPhoneNumber

`func NewTypesPhoneNumber() *TypesPhoneNumber`

NewTypesPhoneNumber instantiates a new TypesPhoneNumber object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewTypesPhoneNumberWithDefaults

`func NewTypesPhoneNumberWithDefaults() *TypesPhoneNumber`

NewTypesPhoneNumberWithDefaults instantiates a new TypesPhoneNumber object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetE164Number

`func (o *TypesPhoneNumber) GetE164Number() string`

GetE164Number returns the E164Number field if non-nil, zero value otherwise.

### GetE164NumberOk

`func (o *TypesPhoneNumber) GetE164NumberOk() (*string, bool)`

GetE164NumberOk returns a tuple with the E164Number field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetE164Number

`func (o *TypesPhoneNumber) SetE164Number(v string)`

SetE164Number sets E164Number field to given value.

### HasE164Number

`func (o *TypesPhoneNumber) HasE164Number() bool`

HasE164Number returns a boolean if a field has been set.

### GetExtension

`func (o *TypesPhoneNumber) GetExtension() string`

GetExtension returns the Extension field if non-nil, zero value otherwise.

### GetExtensionOk

`func (o *TypesPhoneNumber) GetExtensionOk() (*string, bool)`

GetExtensionOk returns a tuple with the Extension field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetExtension

`func (o *TypesPhoneNumber) SetExtension(v string)`

SetExtension sets Extension field to given value.

### HasExtension

`func (o *TypesPhoneNumber) HasExtension() bool`

HasExtension returns a boolean if a field has been set.

### GetShortCode

`func (o *TypesPhoneNumber) GetShortCode() TypesShortCode`

GetShortCode returns the ShortCode field if non-nil, zero value otherwise.

### GetShortCodeOk

`func (o *TypesPhoneNumber) GetShortCodeOk() (*TypesShortCode, bool)`

GetShortCodeOk returns a tuple with the ShortCode field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetShortCode

`func (o *TypesPhoneNumber) SetShortCode(v TypesShortCode)`

SetShortCode sets ShortCode field to given value.

### HasShortCode

`func (o *TypesPhoneNumber) HasShortCode() bool`

HasShortCode returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


