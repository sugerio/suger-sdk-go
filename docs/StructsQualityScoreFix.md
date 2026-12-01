# StructsQualityScoreFix

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Field** | Pointer to **string** | Field is the ACE opportunity field path the fix applies to (e.g. Project.CustomerBusinessProblem, LifeCycle.NextSteps), so the UI can offer to apply a draft or jump to the field. Empty when unknown. | [optional] 
**FieldLabel** | Pointer to **string** | FieldLabel is the form display name of Field (e.g. \&quot;Customer business problem\&quot;), for showing to sellers instead of the JSON path. | [optional] 
**Points** | Pointer to **int32** |  | [optional] 
**Suggestion** | Pointer to **string** |  | [optional] 

## Methods

### NewStructsQualityScoreFix

`func NewStructsQualityScoreFix() *StructsQualityScoreFix`

NewStructsQualityScoreFix instantiates a new StructsQualityScoreFix object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewStructsQualityScoreFixWithDefaults

`func NewStructsQualityScoreFixWithDefaults() *StructsQualityScoreFix`

NewStructsQualityScoreFixWithDefaults instantiates a new StructsQualityScoreFix object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetField

`func (o *StructsQualityScoreFix) GetField() string`

GetField returns the Field field if non-nil, zero value otherwise.

### GetFieldOk

`func (o *StructsQualityScoreFix) GetFieldOk() (*string, bool)`

GetFieldOk returns a tuple with the Field field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetField

`func (o *StructsQualityScoreFix) SetField(v string)`

SetField sets Field field to given value.

### HasField

`func (o *StructsQualityScoreFix) HasField() bool`

HasField returns a boolean if a field has been set.

### GetFieldLabel

`func (o *StructsQualityScoreFix) GetFieldLabel() string`

GetFieldLabel returns the FieldLabel field if non-nil, zero value otherwise.

### GetFieldLabelOk

`func (o *StructsQualityScoreFix) GetFieldLabelOk() (*string, bool)`

GetFieldLabelOk returns a tuple with the FieldLabel field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetFieldLabel

`func (o *StructsQualityScoreFix) SetFieldLabel(v string)`

SetFieldLabel sets FieldLabel field to given value.

### HasFieldLabel

`func (o *StructsQualityScoreFix) HasFieldLabel() bool`

HasFieldLabel returns a boolean if a field has been set.

### GetPoints

`func (o *StructsQualityScoreFix) GetPoints() int32`

GetPoints returns the Points field if non-nil, zero value otherwise.

### GetPointsOk

`func (o *StructsQualityScoreFix) GetPointsOk() (*int32, bool)`

GetPointsOk returns a tuple with the Points field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPoints

`func (o *StructsQualityScoreFix) SetPoints(v int32)`

SetPoints sets Points field to given value.

### HasPoints

`func (o *StructsQualityScoreFix) HasPoints() bool`

HasPoints returns a boolean if a field has been set.

### GetSuggestion

`func (o *StructsQualityScoreFix) GetSuggestion() string`

GetSuggestion returns the Suggestion field if non-nil, zero value otherwise.

### GetSuggestionOk

`func (o *StructsQualityScoreFix) GetSuggestionOk() (*string, bool)`

GetSuggestionOk returns a tuple with the Suggestion field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSuggestion

`func (o *StructsQualityScoreFix) SetSuggestion(v string)`

SetSuggestion sets Suggestion field to given value.

### HasSuggestion

`func (o *StructsQualityScoreFix) HasSuggestion() bool`

HasSuggestion returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


