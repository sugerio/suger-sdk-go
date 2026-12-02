# EntityFieldOption

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Field** | Pointer to [**EntityField**](EntityField.md) |  | [optional] 
**Label** | Pointer to **string** |  | [optional] 

## Methods

### NewEntityFieldOption

`func NewEntityFieldOption() *EntityFieldOption`

NewEntityFieldOption instantiates a new EntityFieldOption object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewEntityFieldOptionWithDefaults

`func NewEntityFieldOptionWithDefaults() *EntityFieldOption`

NewEntityFieldOptionWithDefaults instantiates a new EntityFieldOption object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetField

`func (o *EntityFieldOption) GetField() EntityField`

GetField returns the Field field if non-nil, zero value otherwise.

### GetFieldOk

`func (o *EntityFieldOption) GetFieldOk() (*EntityField, bool)`

GetFieldOk returns a tuple with the Field field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetField

`func (o *EntityFieldOption) SetField(v EntityField)`

SetField sets Field field to given value.

### HasField

`func (o *EntityFieldOption) HasField() bool`

HasField returns a boolean if a field has been set.

### GetLabel

`func (o *EntityFieldOption) GetLabel() string`

GetLabel returns the Label field if non-nil, zero value otherwise.

### GetLabelOk

`func (o *EntityFieldOption) GetLabelOk() (*string, bool)`

GetLabelOk returns a tuple with the Label field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLabel

`func (o *EntityFieldOption) SetLabel(v string)`

SetLabel sets Label field to given value.

### HasLabel

`func (o *EntityFieldOption) HasLabel() bool`

HasLabel returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


