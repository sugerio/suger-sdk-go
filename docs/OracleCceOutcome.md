# OracleCceOutcome

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**ConfirmedAt** | Pointer to **string** |  | [optional] 
**LastCorrelationId** | Pointer to **string** |  | [optional] 
**LastErrorCode** | Pointer to **string** |  | [optional] 
**LastErrorMessage** | Pointer to **string** |  | [optional] 
**Notes** | Pointer to **string** |  | [optional] 
**Outcome** | Pointer to [**StructsOracleCceOutcomeType**](StructsOracleCceOutcomeType.md) |  | [optional] 
**RequestId** | Pointer to **string** | RequestID is the ORCL-RequestId, persisted before the first send and reused on retries. | [optional] 
**SourceOpportunityId** | Pointer to **string** | SourceOpportunityID is the CRM opportunity whose close produced the outcome. | [optional] 
**SourceStage** | Pointer to **string** |  | [optional] 
**State** | Pointer to [**StructsOracleCceDecisionState**](StructsOracleCceDecisionState.md) |  | [optional] 
**SubmittedAt** | Pointer to **string** |  | [optional] 
**SubmittedBy** | Pointer to **string** | SubmittedBy is who chose the outcome by hand (Won / Lost in the Console or Salesforce); empty when the CRM -&gt; ORACLE field mapping produced it. | [optional] 

## Methods

### NewOracleCceOutcome

`func NewOracleCceOutcome() *OracleCceOutcome`

NewOracleCceOutcome instantiates a new OracleCceOutcome object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewOracleCceOutcomeWithDefaults

`func NewOracleCceOutcomeWithDefaults() *OracleCceOutcome`

NewOracleCceOutcomeWithDefaults instantiates a new OracleCceOutcome object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetConfirmedAt

`func (o *OracleCceOutcome) GetConfirmedAt() string`

GetConfirmedAt returns the ConfirmedAt field if non-nil, zero value otherwise.

### GetConfirmedAtOk

`func (o *OracleCceOutcome) GetConfirmedAtOk() (*string, bool)`

GetConfirmedAtOk returns a tuple with the ConfirmedAt field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetConfirmedAt

`func (o *OracleCceOutcome) SetConfirmedAt(v string)`

SetConfirmedAt sets ConfirmedAt field to given value.

### HasConfirmedAt

`func (o *OracleCceOutcome) HasConfirmedAt() bool`

HasConfirmedAt returns a boolean if a field has been set.

### GetLastCorrelationId

`func (o *OracleCceOutcome) GetLastCorrelationId() string`

GetLastCorrelationId returns the LastCorrelationId field if non-nil, zero value otherwise.

### GetLastCorrelationIdOk

`func (o *OracleCceOutcome) GetLastCorrelationIdOk() (*string, bool)`

GetLastCorrelationIdOk returns a tuple with the LastCorrelationId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLastCorrelationId

`func (o *OracleCceOutcome) SetLastCorrelationId(v string)`

SetLastCorrelationId sets LastCorrelationId field to given value.

### HasLastCorrelationId

`func (o *OracleCceOutcome) HasLastCorrelationId() bool`

HasLastCorrelationId returns a boolean if a field has been set.

### GetLastErrorCode

`func (o *OracleCceOutcome) GetLastErrorCode() string`

GetLastErrorCode returns the LastErrorCode field if non-nil, zero value otherwise.

### GetLastErrorCodeOk

`func (o *OracleCceOutcome) GetLastErrorCodeOk() (*string, bool)`

GetLastErrorCodeOk returns a tuple with the LastErrorCode field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLastErrorCode

`func (o *OracleCceOutcome) SetLastErrorCode(v string)`

SetLastErrorCode sets LastErrorCode field to given value.

### HasLastErrorCode

`func (o *OracleCceOutcome) HasLastErrorCode() bool`

HasLastErrorCode returns a boolean if a field has been set.

### GetLastErrorMessage

`func (o *OracleCceOutcome) GetLastErrorMessage() string`

GetLastErrorMessage returns the LastErrorMessage field if non-nil, zero value otherwise.

### GetLastErrorMessageOk

`func (o *OracleCceOutcome) GetLastErrorMessageOk() (*string, bool)`

GetLastErrorMessageOk returns a tuple with the LastErrorMessage field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLastErrorMessage

`func (o *OracleCceOutcome) SetLastErrorMessage(v string)`

SetLastErrorMessage sets LastErrorMessage field to given value.

### HasLastErrorMessage

`func (o *OracleCceOutcome) HasLastErrorMessage() bool`

HasLastErrorMessage returns a boolean if a field has been set.

### GetNotes

`func (o *OracleCceOutcome) GetNotes() string`

GetNotes returns the Notes field if non-nil, zero value otherwise.

### GetNotesOk

`func (o *OracleCceOutcome) GetNotesOk() (*string, bool)`

GetNotesOk returns a tuple with the Notes field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetNotes

`func (o *OracleCceOutcome) SetNotes(v string)`

SetNotes sets Notes field to given value.

### HasNotes

`func (o *OracleCceOutcome) HasNotes() bool`

HasNotes returns a boolean if a field has been set.

### GetOutcome

`func (o *OracleCceOutcome) GetOutcome() StructsOracleCceOutcomeType`

GetOutcome returns the Outcome field if non-nil, zero value otherwise.

### GetOutcomeOk

`func (o *OracleCceOutcome) GetOutcomeOk() (*StructsOracleCceOutcomeType, bool)`

GetOutcomeOk returns a tuple with the Outcome field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetOutcome

`func (o *OracleCceOutcome) SetOutcome(v StructsOracleCceOutcomeType)`

SetOutcome sets Outcome field to given value.

### HasOutcome

`func (o *OracleCceOutcome) HasOutcome() bool`

HasOutcome returns a boolean if a field has been set.

### GetRequestId

`func (o *OracleCceOutcome) GetRequestId() string`

GetRequestId returns the RequestId field if non-nil, zero value otherwise.

### GetRequestIdOk

`func (o *OracleCceOutcome) GetRequestIdOk() (*string, bool)`

GetRequestIdOk returns a tuple with the RequestId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRequestId

`func (o *OracleCceOutcome) SetRequestId(v string)`

SetRequestId sets RequestId field to given value.

### HasRequestId

`func (o *OracleCceOutcome) HasRequestId() bool`

HasRequestId returns a boolean if a field has been set.

### GetSourceOpportunityId

`func (o *OracleCceOutcome) GetSourceOpportunityId() string`

GetSourceOpportunityId returns the SourceOpportunityId field if non-nil, zero value otherwise.

### GetSourceOpportunityIdOk

`func (o *OracleCceOutcome) GetSourceOpportunityIdOk() (*string, bool)`

GetSourceOpportunityIdOk returns a tuple with the SourceOpportunityId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSourceOpportunityId

`func (o *OracleCceOutcome) SetSourceOpportunityId(v string)`

SetSourceOpportunityId sets SourceOpportunityId field to given value.

### HasSourceOpportunityId

`func (o *OracleCceOutcome) HasSourceOpportunityId() bool`

HasSourceOpportunityId returns a boolean if a field has been set.

### GetSourceStage

`func (o *OracleCceOutcome) GetSourceStage() string`

GetSourceStage returns the SourceStage field if non-nil, zero value otherwise.

### GetSourceStageOk

`func (o *OracleCceOutcome) GetSourceStageOk() (*string, bool)`

GetSourceStageOk returns a tuple with the SourceStage field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSourceStage

`func (o *OracleCceOutcome) SetSourceStage(v string)`

SetSourceStage sets SourceStage field to given value.

### HasSourceStage

`func (o *OracleCceOutcome) HasSourceStage() bool`

HasSourceStage returns a boolean if a field has been set.

### GetState

`func (o *OracleCceOutcome) GetState() StructsOracleCceDecisionState`

GetState returns the State field if non-nil, zero value otherwise.

### GetStateOk

`func (o *OracleCceOutcome) GetStateOk() (*StructsOracleCceDecisionState, bool)`

GetStateOk returns a tuple with the State field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetState

`func (o *OracleCceOutcome) SetState(v StructsOracleCceDecisionState)`

SetState sets State field to given value.

### HasState

`func (o *OracleCceOutcome) HasState() bool`

HasState returns a boolean if a field has been set.

### GetSubmittedAt

`func (o *OracleCceOutcome) GetSubmittedAt() string`

GetSubmittedAt returns the SubmittedAt field if non-nil, zero value otherwise.

### GetSubmittedAtOk

`func (o *OracleCceOutcome) GetSubmittedAtOk() (*string, bool)`

GetSubmittedAtOk returns a tuple with the SubmittedAt field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSubmittedAt

`func (o *OracleCceOutcome) SetSubmittedAt(v string)`

SetSubmittedAt sets SubmittedAt field to given value.

### HasSubmittedAt

`func (o *OracleCceOutcome) HasSubmittedAt() bool`

HasSubmittedAt returns a boolean if a field has been set.

### GetSubmittedBy

`func (o *OracleCceOutcome) GetSubmittedBy() string`

GetSubmittedBy returns the SubmittedBy field if non-nil, zero value otherwise.

### GetSubmittedByOk

`func (o *OracleCceOutcome) GetSubmittedByOk() (*string, bool)`

GetSubmittedByOk returns a tuple with the SubmittedBy field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSubmittedBy

`func (o *OracleCceOutcome) SetSubmittedBy(v string)`

SetSubmittedBy sets SubmittedBy field to given value.

### HasSubmittedBy

`func (o *OracleCceOutcome) HasSubmittedBy() bool`

HasSubmittedBy returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


