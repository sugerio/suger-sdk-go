# OracleCceCommercialLinesWrite

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**ConfirmedAt** | Pointer to **string** |  | [optional] 
**LastCorrelationId** | Pointer to **string** |  | [optional] 
**LastErrorCode** | Pointer to **string** |  | [optional] 
**LastErrorMessage** | Pointer to **string** |  | [optional] 
**Lines** | Pointer to [**[]OracleCceCommercialLineInput**](OracleCceCommercialLineInput.md) |  | [optional] 
**RequestId** | Pointer to **string** | RequestID is the base of the ORCL-RequestId of each line write, persisted before the first send: a resend of the same write reuses its ID, so Oracle applies it once. | [optional] 
**State** | Pointer to [**StructsOracleCceDecisionState**](StructsOracleCceDecisionState.md) |  | [optional] 
**SubmittedAt** | Pointer to **string** |  | [optional] 

## Methods

### NewOracleCceCommercialLinesWrite

`func NewOracleCceCommercialLinesWrite() *OracleCceCommercialLinesWrite`

NewOracleCceCommercialLinesWrite instantiates a new OracleCceCommercialLinesWrite object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewOracleCceCommercialLinesWriteWithDefaults

`func NewOracleCceCommercialLinesWriteWithDefaults() *OracleCceCommercialLinesWrite`

NewOracleCceCommercialLinesWriteWithDefaults instantiates a new OracleCceCommercialLinesWrite object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetConfirmedAt

`func (o *OracleCceCommercialLinesWrite) GetConfirmedAt() string`

GetConfirmedAt returns the ConfirmedAt field if non-nil, zero value otherwise.

### GetConfirmedAtOk

`func (o *OracleCceCommercialLinesWrite) GetConfirmedAtOk() (*string, bool)`

GetConfirmedAtOk returns a tuple with the ConfirmedAt field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetConfirmedAt

`func (o *OracleCceCommercialLinesWrite) SetConfirmedAt(v string)`

SetConfirmedAt sets ConfirmedAt field to given value.

### HasConfirmedAt

`func (o *OracleCceCommercialLinesWrite) HasConfirmedAt() bool`

HasConfirmedAt returns a boolean if a field has been set.

### GetLastCorrelationId

`func (o *OracleCceCommercialLinesWrite) GetLastCorrelationId() string`

GetLastCorrelationId returns the LastCorrelationId field if non-nil, zero value otherwise.

### GetLastCorrelationIdOk

`func (o *OracleCceCommercialLinesWrite) GetLastCorrelationIdOk() (*string, bool)`

GetLastCorrelationIdOk returns a tuple with the LastCorrelationId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLastCorrelationId

`func (o *OracleCceCommercialLinesWrite) SetLastCorrelationId(v string)`

SetLastCorrelationId sets LastCorrelationId field to given value.

### HasLastCorrelationId

`func (o *OracleCceCommercialLinesWrite) HasLastCorrelationId() bool`

HasLastCorrelationId returns a boolean if a field has been set.

### GetLastErrorCode

`func (o *OracleCceCommercialLinesWrite) GetLastErrorCode() string`

GetLastErrorCode returns the LastErrorCode field if non-nil, zero value otherwise.

### GetLastErrorCodeOk

`func (o *OracleCceCommercialLinesWrite) GetLastErrorCodeOk() (*string, bool)`

GetLastErrorCodeOk returns a tuple with the LastErrorCode field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLastErrorCode

`func (o *OracleCceCommercialLinesWrite) SetLastErrorCode(v string)`

SetLastErrorCode sets LastErrorCode field to given value.

### HasLastErrorCode

`func (o *OracleCceCommercialLinesWrite) HasLastErrorCode() bool`

HasLastErrorCode returns a boolean if a field has been set.

### GetLastErrorMessage

`func (o *OracleCceCommercialLinesWrite) GetLastErrorMessage() string`

GetLastErrorMessage returns the LastErrorMessage field if non-nil, zero value otherwise.

### GetLastErrorMessageOk

`func (o *OracleCceCommercialLinesWrite) GetLastErrorMessageOk() (*string, bool)`

GetLastErrorMessageOk returns a tuple with the LastErrorMessage field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLastErrorMessage

`func (o *OracleCceCommercialLinesWrite) SetLastErrorMessage(v string)`

SetLastErrorMessage sets LastErrorMessage field to given value.

### HasLastErrorMessage

`func (o *OracleCceCommercialLinesWrite) HasLastErrorMessage() bool`

HasLastErrorMessage returns a boolean if a field has been set.

### GetLines

`func (o *OracleCceCommercialLinesWrite) GetLines() []OracleCceCommercialLineInput`

GetLines returns the Lines field if non-nil, zero value otherwise.

### GetLinesOk

`func (o *OracleCceCommercialLinesWrite) GetLinesOk() (*[]OracleCceCommercialLineInput, bool)`

GetLinesOk returns a tuple with the Lines field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLines

`func (o *OracleCceCommercialLinesWrite) SetLines(v []OracleCceCommercialLineInput)`

SetLines sets Lines field to given value.

### HasLines

`func (o *OracleCceCommercialLinesWrite) HasLines() bool`

HasLines returns a boolean if a field has been set.

### GetRequestId

`func (o *OracleCceCommercialLinesWrite) GetRequestId() string`

GetRequestId returns the RequestId field if non-nil, zero value otherwise.

### GetRequestIdOk

`func (o *OracleCceCommercialLinesWrite) GetRequestIdOk() (*string, bool)`

GetRequestIdOk returns a tuple with the RequestId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRequestId

`func (o *OracleCceCommercialLinesWrite) SetRequestId(v string)`

SetRequestId sets RequestId field to given value.

### HasRequestId

`func (o *OracleCceCommercialLinesWrite) HasRequestId() bool`

HasRequestId returns a boolean if a field has been set.

### GetState

`func (o *OracleCceCommercialLinesWrite) GetState() StructsOracleCceDecisionState`

GetState returns the State field if non-nil, zero value otherwise.

### GetStateOk

`func (o *OracleCceCommercialLinesWrite) GetStateOk() (*StructsOracleCceDecisionState, bool)`

GetStateOk returns a tuple with the State field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetState

`func (o *OracleCceCommercialLinesWrite) SetState(v StructsOracleCceDecisionState)`

SetState sets State field to given value.

### HasState

`func (o *OracleCceCommercialLinesWrite) HasState() bool`

HasState returns a boolean if a field has been set.

### GetSubmittedAt

`func (o *OracleCceCommercialLinesWrite) GetSubmittedAt() string`

GetSubmittedAt returns the SubmittedAt field if non-nil, zero value otherwise.

### GetSubmittedAtOk

`func (o *OracleCceCommercialLinesWrite) GetSubmittedAtOk() (*string, bool)`

GetSubmittedAtOk returns a tuple with the SubmittedAt field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSubmittedAt

`func (o *OracleCceCommercialLinesWrite) SetSubmittedAt(v string)`

SetSubmittedAt sets SubmittedAt field to given value.

### HasSubmittedAt

`func (o *OracleCceCommercialLinesWrite) HasSubmittedAt() bool`

HasSubmittedAt returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


