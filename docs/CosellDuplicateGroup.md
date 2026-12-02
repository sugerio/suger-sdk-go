# CosellDuplicateGroup

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**CrmId** | Pointer to **string** |  | [optional] 
**CrmType** | Pointer to **string** | \&quot;salesforce\&quot; or \&quot;hubspot\&quot; | [optional] 
**Duplicates** | Pointer to [**[]CosellDuplicateRef**](CosellDuplicateRef.md) |  | [optional] 
**Primary** | Pointer to [**CosellDuplicateRef**](CosellDuplicateRef.md) |  | [optional] 
**Reason** | Pointer to **string** |  | [optional] 

## Methods

### NewCosellDuplicateGroup

`func NewCosellDuplicateGroup() *CosellDuplicateGroup`

NewCosellDuplicateGroup instantiates a new CosellDuplicateGroup object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewCosellDuplicateGroupWithDefaults

`func NewCosellDuplicateGroupWithDefaults() *CosellDuplicateGroup`

NewCosellDuplicateGroupWithDefaults instantiates a new CosellDuplicateGroup object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetCrmId

`func (o *CosellDuplicateGroup) GetCrmId() string`

GetCrmId returns the CrmId field if non-nil, zero value otherwise.

### GetCrmIdOk

`func (o *CosellDuplicateGroup) GetCrmIdOk() (*string, bool)`

GetCrmIdOk returns a tuple with the CrmId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCrmId

`func (o *CosellDuplicateGroup) SetCrmId(v string)`

SetCrmId sets CrmId field to given value.

### HasCrmId

`func (o *CosellDuplicateGroup) HasCrmId() bool`

HasCrmId returns a boolean if a field has been set.

### GetCrmType

`func (o *CosellDuplicateGroup) GetCrmType() string`

GetCrmType returns the CrmType field if non-nil, zero value otherwise.

### GetCrmTypeOk

`func (o *CosellDuplicateGroup) GetCrmTypeOk() (*string, bool)`

GetCrmTypeOk returns a tuple with the CrmType field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCrmType

`func (o *CosellDuplicateGroup) SetCrmType(v string)`

SetCrmType sets CrmType field to given value.

### HasCrmType

`func (o *CosellDuplicateGroup) HasCrmType() bool`

HasCrmType returns a boolean if a field has been set.

### GetDuplicates

`func (o *CosellDuplicateGroup) GetDuplicates() []CosellDuplicateRef`

GetDuplicates returns the Duplicates field if non-nil, zero value otherwise.

### GetDuplicatesOk

`func (o *CosellDuplicateGroup) GetDuplicatesOk() (*[]CosellDuplicateRef, bool)`

GetDuplicatesOk returns a tuple with the Duplicates field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDuplicates

`func (o *CosellDuplicateGroup) SetDuplicates(v []CosellDuplicateRef)`

SetDuplicates sets Duplicates field to given value.

### HasDuplicates

`func (o *CosellDuplicateGroup) HasDuplicates() bool`

HasDuplicates returns a boolean if a field has been set.

### GetPrimary

`func (o *CosellDuplicateGroup) GetPrimary() CosellDuplicateRef`

GetPrimary returns the Primary field if non-nil, zero value otherwise.

### GetPrimaryOk

`func (o *CosellDuplicateGroup) GetPrimaryOk() (*CosellDuplicateRef, bool)`

GetPrimaryOk returns a tuple with the Primary field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPrimary

`func (o *CosellDuplicateGroup) SetPrimary(v CosellDuplicateRef)`

SetPrimary sets Primary field to given value.

### HasPrimary

`func (o *CosellDuplicateGroup) HasPrimary() bool`

HasPrimary returns a boolean if a field has been set.

### GetReason

`func (o *CosellDuplicateGroup) GetReason() string`

GetReason returns the Reason field if non-nil, zero value otherwise.

### GetReasonOk

`func (o *CosellDuplicateGroup) GetReasonOk() (*string, bool)`

GetReasonOk returns a tuple with the Reason field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetReason

`func (o *CosellDuplicateGroup) SetReason(v string)`

SetReason sets Reason field to given value.

### HasReason

`func (o *CosellDuplicateGroup) HasReason() bool`

HasReason returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


