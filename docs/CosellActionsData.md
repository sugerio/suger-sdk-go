# CosellActionsData

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**ActionRequired** | Pointer to [**[]CosellActionReferral**](CosellActionReferral.md) |  | [optional] 
**Duplicates** | Pointer to [**CosellDuplicateSummary**](CosellDuplicateSummary.md) |  | [optional] 
**FailureReasons** | Pointer to [**[]CosellFailureReason**](CosellFailureReason.md) |  | [optional] 
**PendingAcceptance** | Pointer to [**[]CosellActionReferral**](CosellActionReferral.md) |  | [optional] 

## Methods

### NewCosellActionsData

`func NewCosellActionsData() *CosellActionsData`

NewCosellActionsData instantiates a new CosellActionsData object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewCosellActionsDataWithDefaults

`func NewCosellActionsDataWithDefaults() *CosellActionsData`

NewCosellActionsDataWithDefaults instantiates a new CosellActionsData object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetActionRequired

`func (o *CosellActionsData) GetActionRequired() []CosellActionReferral`

GetActionRequired returns the ActionRequired field if non-nil, zero value otherwise.

### GetActionRequiredOk

`func (o *CosellActionsData) GetActionRequiredOk() (*[]CosellActionReferral, bool)`

GetActionRequiredOk returns a tuple with the ActionRequired field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetActionRequired

`func (o *CosellActionsData) SetActionRequired(v []CosellActionReferral)`

SetActionRequired sets ActionRequired field to given value.

### HasActionRequired

`func (o *CosellActionsData) HasActionRequired() bool`

HasActionRequired returns a boolean if a field has been set.

### GetDuplicates

`func (o *CosellActionsData) GetDuplicates() CosellDuplicateSummary`

GetDuplicates returns the Duplicates field if non-nil, zero value otherwise.

### GetDuplicatesOk

`func (o *CosellActionsData) GetDuplicatesOk() (*CosellDuplicateSummary, bool)`

GetDuplicatesOk returns a tuple with the Duplicates field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDuplicates

`func (o *CosellActionsData) SetDuplicates(v CosellDuplicateSummary)`

SetDuplicates sets Duplicates field to given value.

### HasDuplicates

`func (o *CosellActionsData) HasDuplicates() bool`

HasDuplicates returns a boolean if a field has been set.

### GetFailureReasons

`func (o *CosellActionsData) GetFailureReasons() []CosellFailureReason`

GetFailureReasons returns the FailureReasons field if non-nil, zero value otherwise.

### GetFailureReasonsOk

`func (o *CosellActionsData) GetFailureReasonsOk() (*[]CosellFailureReason, bool)`

GetFailureReasonsOk returns a tuple with the FailureReasons field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetFailureReasons

`func (o *CosellActionsData) SetFailureReasons(v []CosellFailureReason)`

SetFailureReasons sets FailureReasons field to given value.

### HasFailureReasons

`func (o *CosellActionsData) HasFailureReasons() bool`

HasFailureReasons returns a boolean if a field has been set.

### GetPendingAcceptance

`func (o *CosellActionsData) GetPendingAcceptance() []CosellActionReferral`

GetPendingAcceptance returns the PendingAcceptance field if non-nil, zero value otherwise.

### GetPendingAcceptanceOk

`func (o *CosellActionsData) GetPendingAcceptanceOk() (*[]CosellActionReferral, bool)`

GetPendingAcceptanceOk returns a tuple with the PendingAcceptance field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPendingAcceptance

`func (o *CosellActionsData) SetPendingAcceptance(v []CosellActionReferral)`

SetPendingAcceptance sets PendingAcceptance field to given value.

### HasPendingAcceptance

`func (o *CosellActionsData) HasPendingAcceptance() bool`

HasPendingAcceptance returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


