# EntityFieldRecipient

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Field** | Pointer to [**EntityField**](EntityField.md) |  | [optional] 
**Label** | Pointer to **string** | Label is the human-readable label shown on the recipient pill in the console. Optional. | [optional] 

## Methods

### NewEntityFieldRecipient

`func NewEntityFieldRecipient() *EntityFieldRecipient`

NewEntityFieldRecipient instantiates a new EntityFieldRecipient object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewEntityFieldRecipientWithDefaults

`func NewEntityFieldRecipientWithDefaults() *EntityFieldRecipient`

NewEntityFieldRecipientWithDefaults instantiates a new EntityFieldRecipient object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetField

`func (o *EntityFieldRecipient) GetField() EntityField`

GetField returns the Field field if non-nil, zero value otherwise.

### GetFieldOk

`func (o *EntityFieldRecipient) GetFieldOk() (*EntityField, bool)`

GetFieldOk returns a tuple with the Field field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetField

`func (o *EntityFieldRecipient) SetField(v EntityField)`

SetField sets Field field to given value.

### HasField

`func (o *EntityFieldRecipient) HasField() bool`

HasField returns a boolean if a field has been set.

### GetLabel

`func (o *EntityFieldRecipient) GetLabel() string`

GetLabel returns the Label field if non-nil, zero value otherwise.

### GetLabelOk

`func (o *EntityFieldRecipient) GetLabelOk() (*string, bool)`

GetLabelOk returns a tuple with the Label field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLabel

`func (o *EntityFieldRecipient) SetLabel(v string)`

SetLabel sets Label field to given value.

### HasLabel

`func (o *EntityFieldRecipient) HasLabel() bool`

HasLabel returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


