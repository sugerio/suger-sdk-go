# CreateCreditWalletParam

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Amount** | Pointer to **float32** |  | [optional] 
**ExpireTime** | Pointer to **time.Time** | nullable | [optional] 
**Name** | Pointer to **string** |  | [optional] 
**StartTime** | Pointer to **time.Time** |  | [optional] 

## Methods

### NewCreateCreditWalletParam

`func NewCreateCreditWalletParam() *CreateCreditWalletParam`

NewCreateCreditWalletParam instantiates a new CreateCreditWalletParam object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewCreateCreditWalletParamWithDefaults

`func NewCreateCreditWalletParamWithDefaults() *CreateCreditWalletParam`

NewCreateCreditWalletParamWithDefaults instantiates a new CreateCreditWalletParam object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetAmount

`func (o *CreateCreditWalletParam) GetAmount() float32`

GetAmount returns the Amount field if non-nil, zero value otherwise.

### GetAmountOk

`func (o *CreateCreditWalletParam) GetAmountOk() (*float32, bool)`

GetAmountOk returns a tuple with the Amount field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAmount

`func (o *CreateCreditWalletParam) SetAmount(v float32)`

SetAmount sets Amount field to given value.

### HasAmount

`func (o *CreateCreditWalletParam) HasAmount() bool`

HasAmount returns a boolean if a field has been set.

### GetExpireTime

`func (o *CreateCreditWalletParam) GetExpireTime() time.Time`

GetExpireTime returns the ExpireTime field if non-nil, zero value otherwise.

### GetExpireTimeOk

`func (o *CreateCreditWalletParam) GetExpireTimeOk() (*time.Time, bool)`

GetExpireTimeOk returns a tuple with the ExpireTime field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetExpireTime

`func (o *CreateCreditWalletParam) SetExpireTime(v time.Time)`

SetExpireTime sets ExpireTime field to given value.

### HasExpireTime

`func (o *CreateCreditWalletParam) HasExpireTime() bool`

HasExpireTime returns a boolean if a field has been set.

### GetName

`func (o *CreateCreditWalletParam) GetName() string`

GetName returns the Name field if non-nil, zero value otherwise.

### GetNameOk

`func (o *CreateCreditWalletParam) GetNameOk() (*string, bool)`

GetNameOk returns a tuple with the Name field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetName

`func (o *CreateCreditWalletParam) SetName(v string)`

SetName sets Name field to given value.

### HasName

`func (o *CreateCreditWalletParam) HasName() bool`

HasName returns a boolean if a field has been set.

### GetStartTime

`func (o *CreateCreditWalletParam) GetStartTime() time.Time`

GetStartTime returns the StartTime field if non-nil, zero value otherwise.

### GetStartTimeOk

`func (o *CreateCreditWalletParam) GetStartTimeOk() (*time.Time, bool)`

GetStartTimeOk returns a tuple with the StartTime field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetStartTime

`func (o *CreateCreditWalletParam) SetStartTime(v time.Time)`

SetStartTime sets StartTime field to given value.

### HasStartTime

`func (o *CreateCreditWalletParam) HasStartTime() bool`

HasStartTime returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


