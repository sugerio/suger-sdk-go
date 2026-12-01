# CrmFieldOption

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Crm** | Pointer to [**CrmSource**](CrmSource.md) |  | [optional] 
**Label** | Pointer to **string** |  | [optional] 
**Path** | Pointer to **string** |  | [optional] 

## Methods

### NewCrmFieldOption

`func NewCrmFieldOption() *CrmFieldOption`

NewCrmFieldOption instantiates a new CrmFieldOption object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewCrmFieldOptionWithDefaults

`func NewCrmFieldOptionWithDefaults() *CrmFieldOption`

NewCrmFieldOptionWithDefaults instantiates a new CrmFieldOption object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetCrm

`func (o *CrmFieldOption) GetCrm() CrmSource`

GetCrm returns the Crm field if non-nil, zero value otherwise.

### GetCrmOk

`func (o *CrmFieldOption) GetCrmOk() (*CrmSource, bool)`

GetCrmOk returns a tuple with the Crm field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCrm

`func (o *CrmFieldOption) SetCrm(v CrmSource)`

SetCrm sets Crm field to given value.

### HasCrm

`func (o *CrmFieldOption) HasCrm() bool`

HasCrm returns a boolean if a field has been set.

### GetLabel

`func (o *CrmFieldOption) GetLabel() string`

GetLabel returns the Label field if non-nil, zero value otherwise.

### GetLabelOk

`func (o *CrmFieldOption) GetLabelOk() (*string, bool)`

GetLabelOk returns a tuple with the Label field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLabel

`func (o *CrmFieldOption) SetLabel(v string)`

SetLabel sets Label field to given value.

### HasLabel

`func (o *CrmFieldOption) HasLabel() bool`

HasLabel returns a boolean if a field has been set.

### GetPath

`func (o *CrmFieldOption) GetPath() string`

GetPath returns the Path field if non-nil, zero value otherwise.

### GetPathOk

`func (o *CrmFieldOption) GetPathOk() (*string, bool)`

GetPathOk returns a tuple with the Path field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPath

`func (o *CrmFieldOption) SetPath(v string)`

SetPath sets Path field to given value.

### HasPath

`func (o *CrmFieldOption) HasPath() bool`

HasPath returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


