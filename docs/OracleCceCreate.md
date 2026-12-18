# OracleCceCreate

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**ConfirmedAt** | Pointer to **string** |  | [optional] 
**EngagementId** | Pointer to **string** | EngagementID is the engagement Oracle created, set once confirmed. | [optional] 
**LastCorrelationId** | Pointer to **string** |  | [optional] 
**LastErrorCode** | Pointer to **string** |  | [optional] 
**LastErrorMessage** | Pointer to **string** |  | [optional] 
**Request** | Pointer to [**OracleCceCreateEngagementRequest**](OracleCceCreateEngagementRequest.md) |  | [optional] 
**RequestId** | Pointer to **string** | RequestID is the ORCL-RequestId, persisted before the first send and reused on resends. | [optional] 
**ResultUnknown** | Pointer to **bool** | ResultUnknown is true on a FAILED create Oracle never answered (it may have created the engagement). Submitting the same request again reuses RequestID, so Oracle answers with what it did instead of refusing a second engagement for the referral. | [optional] 
**State** | Pointer to [**StructsOracleCceDecisionState**](StructsOracleCceDecisionState.md) |  | [optional] 
**SubmittedAt** | Pointer to **string** |  | [optional] 
**SubmittedBy** | Pointer to **string** |  | [optional] 

## Methods

### NewOracleCceCreate

`func NewOracleCceCreate() *OracleCceCreate`

NewOracleCceCreate instantiates a new OracleCceCreate object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewOracleCceCreateWithDefaults

`func NewOracleCceCreateWithDefaults() *OracleCceCreate`

NewOracleCceCreateWithDefaults instantiates a new OracleCceCreate object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetConfirmedAt

`func (o *OracleCceCreate) GetConfirmedAt() string`

GetConfirmedAt returns the ConfirmedAt field if non-nil, zero value otherwise.

### GetConfirmedAtOk

`func (o *OracleCceCreate) GetConfirmedAtOk() (*string, bool)`

GetConfirmedAtOk returns a tuple with the ConfirmedAt field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetConfirmedAt

`func (o *OracleCceCreate) SetConfirmedAt(v string)`

SetConfirmedAt sets ConfirmedAt field to given value.

### HasConfirmedAt

`func (o *OracleCceCreate) HasConfirmedAt() bool`

HasConfirmedAt returns a boolean if a field has been set.

### GetEngagementId

`func (o *OracleCceCreate) GetEngagementId() string`

GetEngagementId returns the EngagementId field if non-nil, zero value otherwise.

### GetEngagementIdOk

`func (o *OracleCceCreate) GetEngagementIdOk() (*string, bool)`

GetEngagementIdOk returns a tuple with the EngagementId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetEngagementId

`func (o *OracleCceCreate) SetEngagementId(v string)`

SetEngagementId sets EngagementId field to given value.

### HasEngagementId

`func (o *OracleCceCreate) HasEngagementId() bool`

HasEngagementId returns a boolean if a field has been set.

### GetLastCorrelationId

`func (o *OracleCceCreate) GetLastCorrelationId() string`

GetLastCorrelationId returns the LastCorrelationId field if non-nil, zero value otherwise.

### GetLastCorrelationIdOk

`func (o *OracleCceCreate) GetLastCorrelationIdOk() (*string, bool)`

GetLastCorrelationIdOk returns a tuple with the LastCorrelationId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLastCorrelationId

`func (o *OracleCceCreate) SetLastCorrelationId(v string)`

SetLastCorrelationId sets LastCorrelationId field to given value.

### HasLastCorrelationId

`func (o *OracleCceCreate) HasLastCorrelationId() bool`

HasLastCorrelationId returns a boolean if a field has been set.

### GetLastErrorCode

`func (o *OracleCceCreate) GetLastErrorCode() string`

GetLastErrorCode returns the LastErrorCode field if non-nil, zero value otherwise.

### GetLastErrorCodeOk

`func (o *OracleCceCreate) GetLastErrorCodeOk() (*string, bool)`

GetLastErrorCodeOk returns a tuple with the LastErrorCode field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLastErrorCode

`func (o *OracleCceCreate) SetLastErrorCode(v string)`

SetLastErrorCode sets LastErrorCode field to given value.

### HasLastErrorCode

`func (o *OracleCceCreate) HasLastErrorCode() bool`

HasLastErrorCode returns a boolean if a field has been set.

### GetLastErrorMessage

`func (o *OracleCceCreate) GetLastErrorMessage() string`

GetLastErrorMessage returns the LastErrorMessage field if non-nil, zero value otherwise.

### GetLastErrorMessageOk

`func (o *OracleCceCreate) GetLastErrorMessageOk() (*string, bool)`

GetLastErrorMessageOk returns a tuple with the LastErrorMessage field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLastErrorMessage

`func (o *OracleCceCreate) SetLastErrorMessage(v string)`

SetLastErrorMessage sets LastErrorMessage field to given value.

### HasLastErrorMessage

`func (o *OracleCceCreate) HasLastErrorMessage() bool`

HasLastErrorMessage returns a boolean if a field has been set.

### GetRequest

`func (o *OracleCceCreate) GetRequest() OracleCceCreateEngagementRequest`

GetRequest returns the Request field if non-nil, zero value otherwise.

### GetRequestOk

`func (o *OracleCceCreate) GetRequestOk() (*OracleCceCreateEngagementRequest, bool)`

GetRequestOk returns a tuple with the Request field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRequest

`func (o *OracleCceCreate) SetRequest(v OracleCceCreateEngagementRequest)`

SetRequest sets Request field to given value.

### HasRequest

`func (o *OracleCceCreate) HasRequest() bool`

HasRequest returns a boolean if a field has been set.

### GetRequestId

`func (o *OracleCceCreate) GetRequestId() string`

GetRequestId returns the RequestId field if non-nil, zero value otherwise.

### GetRequestIdOk

`func (o *OracleCceCreate) GetRequestIdOk() (*string, bool)`

GetRequestIdOk returns a tuple with the RequestId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRequestId

`func (o *OracleCceCreate) SetRequestId(v string)`

SetRequestId sets RequestId field to given value.

### HasRequestId

`func (o *OracleCceCreate) HasRequestId() bool`

HasRequestId returns a boolean if a field has been set.

### GetResultUnknown

`func (o *OracleCceCreate) GetResultUnknown() bool`

GetResultUnknown returns the ResultUnknown field if non-nil, zero value otherwise.

### GetResultUnknownOk

`func (o *OracleCceCreate) GetResultUnknownOk() (*bool, bool)`

GetResultUnknownOk returns a tuple with the ResultUnknown field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetResultUnknown

`func (o *OracleCceCreate) SetResultUnknown(v bool)`

SetResultUnknown sets ResultUnknown field to given value.

### HasResultUnknown

`func (o *OracleCceCreate) HasResultUnknown() bool`

HasResultUnknown returns a boolean if a field has been set.

### GetState

`func (o *OracleCceCreate) GetState() StructsOracleCceDecisionState`

GetState returns the State field if non-nil, zero value otherwise.

### GetStateOk

`func (o *OracleCceCreate) GetStateOk() (*StructsOracleCceDecisionState, bool)`

GetStateOk returns a tuple with the State field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetState

`func (o *OracleCceCreate) SetState(v StructsOracleCceDecisionState)`

SetState sets State field to given value.

### HasState

`func (o *OracleCceCreate) HasState() bool`

HasState returns a boolean if a field has been set.

### GetSubmittedAt

`func (o *OracleCceCreate) GetSubmittedAt() string`

GetSubmittedAt returns the SubmittedAt field if non-nil, zero value otherwise.

### GetSubmittedAtOk

`func (o *OracleCceCreate) GetSubmittedAtOk() (*string, bool)`

GetSubmittedAtOk returns a tuple with the SubmittedAt field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSubmittedAt

`func (o *OracleCceCreate) SetSubmittedAt(v string)`

SetSubmittedAt sets SubmittedAt field to given value.

### HasSubmittedAt

`func (o *OracleCceCreate) HasSubmittedAt() bool`

HasSubmittedAt returns a boolean if a field has been set.

### GetSubmittedBy

`func (o *OracleCceCreate) GetSubmittedBy() string`

GetSubmittedBy returns the SubmittedBy field if non-nil, zero value otherwise.

### GetSubmittedByOk

`func (o *OracleCceCreate) GetSubmittedByOk() (*string, bool)`

GetSubmittedByOk returns a tuple with the SubmittedBy field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSubmittedBy

`func (o *OracleCceCreate) SetSubmittedBy(v string)`

SetSubmittedBy sets SubmittedBy field to given value.

### HasSubmittedBy

`func (o *OracleCceCreate) HasSubmittedBy() bool`

HasSubmittedBy returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


