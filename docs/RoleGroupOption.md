# RoleGroupOption

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Label** | Pointer to **string** |  | [optional] 
**Role** | Pointer to [**UserRole**](UserRole.md) |  | [optional] 

## Methods

### NewRoleGroupOption

`func NewRoleGroupOption() *RoleGroupOption`

NewRoleGroupOption instantiates a new RoleGroupOption object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewRoleGroupOptionWithDefaults

`func NewRoleGroupOptionWithDefaults() *RoleGroupOption`

NewRoleGroupOptionWithDefaults instantiates a new RoleGroupOption object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetLabel

`func (o *RoleGroupOption) GetLabel() string`

GetLabel returns the Label field if non-nil, zero value otherwise.

### GetLabelOk

`func (o *RoleGroupOption) GetLabelOk() (*string, bool)`

GetLabelOk returns a tuple with the Label field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLabel

`func (o *RoleGroupOption) SetLabel(v string)`

SetLabel sets Label field to given value.

### HasLabel

`func (o *RoleGroupOption) HasLabel() bool`

HasLabel returns a boolean if a field has been set.

### GetRole

`func (o *RoleGroupOption) GetRole() UserRole`

GetRole returns the Role field if non-nil, zero value otherwise.

### GetRoleOk

`func (o *RoleGroupOption) GetRoleOk() (*UserRole, bool)`

GetRoleOk returns a tuple with the Role field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRole

`func (o *RoleGroupOption) SetRole(v UserRole)`

SetRole sets Role field to given value.

### HasRole

`func (o *RoleGroupOption) HasRole() bool`

HasRole returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


