# OperationExecutionDetails

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**NewWorkflowStarted** | Pointer to **bool** |  | [optional] 
**ReferralId** | Pointer to **string** | ReferralID is the created referral&#39;s id, set by the SUGER co-sell create so the caller can chain follow-up calls (e.g. InviteCosellPartners) onto the new engagement without re-querying. Empty elsewhere. | [optional] 
**RunID** | Pointer to **string** |  | [optional] 
**SlackMirrorWarning** | Pointer to **string** | SlackMirrorWarning is a non-blocking advisory set when a SUGER co-sell console message was saved but could not be mirrored to the partner&#39;s Slack channel (no workspace connected, no channel mapped, bot not in the channel, or a transient post failure). Empty when the message mirrored or Slack is not involved. The console surfaces it as a warning toast; the message is always persisted regardless (best-effort mirror). | [optional] 
**Status** | Pointer to **string** |  | [optional] 
**WorkflowID** | Pointer to **string** |  | [optional] 

## Methods

### NewOperationExecutionDetails

`func NewOperationExecutionDetails() *OperationExecutionDetails`

NewOperationExecutionDetails instantiates a new OperationExecutionDetails object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewOperationExecutionDetailsWithDefaults

`func NewOperationExecutionDetailsWithDefaults() *OperationExecutionDetails`

NewOperationExecutionDetailsWithDefaults instantiates a new OperationExecutionDetails object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetNewWorkflowStarted

`func (o *OperationExecutionDetails) GetNewWorkflowStarted() bool`

GetNewWorkflowStarted returns the NewWorkflowStarted field if non-nil, zero value otherwise.

### GetNewWorkflowStartedOk

`func (o *OperationExecutionDetails) GetNewWorkflowStartedOk() (*bool, bool)`

GetNewWorkflowStartedOk returns a tuple with the NewWorkflowStarted field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetNewWorkflowStarted

`func (o *OperationExecutionDetails) SetNewWorkflowStarted(v bool)`

SetNewWorkflowStarted sets NewWorkflowStarted field to given value.

### HasNewWorkflowStarted

`func (o *OperationExecutionDetails) HasNewWorkflowStarted() bool`

HasNewWorkflowStarted returns a boolean if a field has been set.

### GetReferralId

`func (o *OperationExecutionDetails) GetReferralId() string`

GetReferralId returns the ReferralId field if non-nil, zero value otherwise.

### GetReferralIdOk

`func (o *OperationExecutionDetails) GetReferralIdOk() (*string, bool)`

GetReferralIdOk returns a tuple with the ReferralId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetReferralId

`func (o *OperationExecutionDetails) SetReferralId(v string)`

SetReferralId sets ReferralId field to given value.

### HasReferralId

`func (o *OperationExecutionDetails) HasReferralId() bool`

HasReferralId returns a boolean if a field has been set.

### GetRunID

`func (o *OperationExecutionDetails) GetRunID() string`

GetRunID returns the RunID field if non-nil, zero value otherwise.

### GetRunIDOk

`func (o *OperationExecutionDetails) GetRunIDOk() (*string, bool)`

GetRunIDOk returns a tuple with the RunID field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRunID

`func (o *OperationExecutionDetails) SetRunID(v string)`

SetRunID sets RunID field to given value.

### HasRunID

`func (o *OperationExecutionDetails) HasRunID() bool`

HasRunID returns a boolean if a field has been set.

### GetSlackMirrorWarning

`func (o *OperationExecutionDetails) GetSlackMirrorWarning() string`

GetSlackMirrorWarning returns the SlackMirrorWarning field if non-nil, zero value otherwise.

### GetSlackMirrorWarningOk

`func (o *OperationExecutionDetails) GetSlackMirrorWarningOk() (*string, bool)`

GetSlackMirrorWarningOk returns a tuple with the SlackMirrorWarning field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSlackMirrorWarning

`func (o *OperationExecutionDetails) SetSlackMirrorWarning(v string)`

SetSlackMirrorWarning sets SlackMirrorWarning field to given value.

### HasSlackMirrorWarning

`func (o *OperationExecutionDetails) HasSlackMirrorWarning() bool`

HasSlackMirrorWarning returns a boolean if a field has been set.

### GetStatus

`func (o *OperationExecutionDetails) GetStatus() string`

GetStatus returns the Status field if non-nil, zero value otherwise.

### GetStatusOk

`func (o *OperationExecutionDetails) GetStatusOk() (*string, bool)`

GetStatusOk returns a tuple with the Status field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetStatus

`func (o *OperationExecutionDetails) SetStatus(v string)`

SetStatus sets Status field to given value.

### HasStatus

`func (o *OperationExecutionDetails) HasStatus() bool`

HasStatus returns a boolean if a field has been set.

### GetWorkflowID

`func (o *OperationExecutionDetails) GetWorkflowID() string`

GetWorkflowID returns the WorkflowID field if non-nil, zero value otherwise.

### GetWorkflowIDOk

`func (o *OperationExecutionDetails) GetWorkflowIDOk() (*string, bool)`

GetWorkflowIDOk returns a tuple with the WorkflowID field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetWorkflowID

`func (o *OperationExecutionDetails) SetWorkflowID(v string)`

SetWorkflowID sets WorkflowID field to given value.

### HasWorkflowID

`func (o *OperationExecutionDetails) HasWorkflowID() bool`

HasWorkflowID returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


