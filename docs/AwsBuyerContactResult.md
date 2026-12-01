# AwsBuyerContactResult

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**CheckedAt** | **time.Time** | CheckedAt is when the successful AWS answer was obtained; it is required on saved results. | 
**Contact** | Pointer to [**AwsBuyerContact**](AwsBuyerContact.md) | Contact is nil when nothing was shared. An incomplete non-nil object is still shared. | [optional] 

## Methods

### NewAwsBuyerContactResult

`func NewAwsBuyerContactResult(checkedAt time.Time, ) *AwsBuyerContactResult`

NewAwsBuyerContactResult instantiates a new AwsBuyerContactResult object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewAwsBuyerContactResultWithDefaults

`func NewAwsBuyerContactResultWithDefaults() *AwsBuyerContactResult`

NewAwsBuyerContactResultWithDefaults instantiates a new AwsBuyerContactResult object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetCheckedAt

`func (o *AwsBuyerContactResult) GetCheckedAt() time.Time`

GetCheckedAt returns the CheckedAt field if non-nil, zero value otherwise.

### GetCheckedAtOk

`func (o *AwsBuyerContactResult) GetCheckedAtOk() (*time.Time, bool)`

GetCheckedAtOk returns a tuple with the CheckedAt field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCheckedAt

`func (o *AwsBuyerContactResult) SetCheckedAt(v time.Time)`

SetCheckedAt sets CheckedAt field to given value.


### GetContact

`func (o *AwsBuyerContactResult) GetContact() AwsBuyerContact`

GetContact returns the Contact field if non-nil, zero value otherwise.

### GetContactOk

`func (o *AwsBuyerContactResult) GetContactOk() (*AwsBuyerContact, bool)`

GetContactOk returns a tuple with the Contact field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetContact

`func (o *AwsBuyerContactResult) SetContact(v AwsBuyerContact)`

SetContact sets Contact field to given value.

### HasContact

`func (o *AwsBuyerContactResult) HasContact() bool`

HasContact returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


