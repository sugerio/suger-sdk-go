# OracleCceDecision

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**ConfirmedAt** | Pointer to **string** |  | [optional] 
**Decision** | Pointer to [**StructsOracleCceDecisionType**](StructsOracleCceDecisionType.md) |  | [optional] 
**LastCorrelationId** | Pointer to **string** |  | [optional] 
**LastErrorCode** | Pointer to **string** |  | [optional] 
**LastErrorMessage** | Pointer to **string** |  | [optional] 
**PartnerReferralId** | Pointer to **string** |  | [optional] 
**Reason** | Pointer to **string** |  | [optional] 
**RequestId** | Pointer to **string** | RequestID is the ORCL-RequestId. It is persisted before the first send so a retry after a worker restart reuses it. | [optional] 
**SalesReps** | Pointer to [**[]OracleCceSalesRep**](OracleCceSalesRep.md) |  | [optional] 
**State** | Pointer to [**StructsOracleCceDecisionState**](StructsOracleCceDecisionState.md) |  | [optional] 
**SubmittedAt** | Pointer to **string** |  | [optional] 
**SubmittedBy** | Pointer to **string** |  | [optional] 

## Methods

### NewOracleCceDecision

`func NewOracleCceDecision() *OracleCceDecision`

NewOracleCceDecision instantiates a new OracleCceDecision object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewOracleCceDecisionWithDefaults

`func NewOracleCceDecisionWithDefaults() *OracleCceDecision`

NewOracleCceDecisionWithDefaults instantiates a new OracleCceDecision object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetConfirmedAt

`func (o *OracleCceDecision) GetConfirmedAt() string`

GetConfirmedAt returns the ConfirmedAt field if non-nil, zero value otherwise.

### GetConfirmedAtOk

`func (o *OracleCceDecision) GetConfirmedAtOk() (*string, bool)`

GetConfirmedAtOk returns a tuple with the ConfirmedAt field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetConfirmedAt

`func (o *OracleCceDecision) SetConfirmedAt(v string)`

SetConfirmedAt sets ConfirmedAt field to given value.

### HasConfirmedAt

`func (o *OracleCceDecision) HasConfirmedAt() bool`

HasConfirmedAt returns a boolean if a field has been set.

### GetDecision

`func (o *OracleCceDecision) GetDecision() StructsOracleCceDecisionType`

GetDecision returns the Decision field if non-nil, zero value otherwise.

### GetDecisionOk

`func (o *OracleCceDecision) GetDecisionOk() (*StructsOracleCceDecisionType, bool)`

GetDecisionOk returns a tuple with the Decision field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDecision

`func (o *OracleCceDecision) SetDecision(v StructsOracleCceDecisionType)`

SetDecision sets Decision field to given value.

### HasDecision

`func (o *OracleCceDecision) HasDecision() bool`

HasDecision returns a boolean if a field has been set.

### GetLastCorrelationId

`func (o *OracleCceDecision) GetLastCorrelationId() string`

GetLastCorrelationId returns the LastCorrelationId field if non-nil, zero value otherwise.

### GetLastCorrelationIdOk

`func (o *OracleCceDecision) GetLastCorrelationIdOk() (*string, bool)`

GetLastCorrelationIdOk returns a tuple with the LastCorrelationId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLastCorrelationId

`func (o *OracleCceDecision) SetLastCorrelationId(v string)`

SetLastCorrelationId sets LastCorrelationId field to given value.

### HasLastCorrelationId

`func (o *OracleCceDecision) HasLastCorrelationId() bool`

HasLastCorrelationId returns a boolean if a field has been set.

### GetLastErrorCode

`func (o *OracleCceDecision) GetLastErrorCode() string`

GetLastErrorCode returns the LastErrorCode field if non-nil, zero value otherwise.

### GetLastErrorCodeOk

`func (o *OracleCceDecision) GetLastErrorCodeOk() (*string, bool)`

GetLastErrorCodeOk returns a tuple with the LastErrorCode field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLastErrorCode

`func (o *OracleCceDecision) SetLastErrorCode(v string)`

SetLastErrorCode sets LastErrorCode field to given value.

### HasLastErrorCode

`func (o *OracleCceDecision) HasLastErrorCode() bool`

HasLastErrorCode returns a boolean if a field has been set.

### GetLastErrorMessage

`func (o *OracleCceDecision) GetLastErrorMessage() string`

GetLastErrorMessage returns the LastErrorMessage field if non-nil, zero value otherwise.

### GetLastErrorMessageOk

`func (o *OracleCceDecision) GetLastErrorMessageOk() (*string, bool)`

GetLastErrorMessageOk returns a tuple with the LastErrorMessage field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLastErrorMessage

`func (o *OracleCceDecision) SetLastErrorMessage(v string)`

SetLastErrorMessage sets LastErrorMessage field to given value.

### HasLastErrorMessage

`func (o *OracleCceDecision) HasLastErrorMessage() bool`

HasLastErrorMessage returns a boolean if a field has been set.

### GetPartnerReferralId

`func (o *OracleCceDecision) GetPartnerReferralId() string`

GetPartnerReferralId returns the PartnerReferralId field if non-nil, zero value otherwise.

### GetPartnerReferralIdOk

`func (o *OracleCceDecision) GetPartnerReferralIdOk() (*string, bool)`

GetPartnerReferralIdOk returns a tuple with the PartnerReferralId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPartnerReferralId

`func (o *OracleCceDecision) SetPartnerReferralId(v string)`

SetPartnerReferralId sets PartnerReferralId field to given value.

### HasPartnerReferralId

`func (o *OracleCceDecision) HasPartnerReferralId() bool`

HasPartnerReferralId returns a boolean if a field has been set.

### GetReason

`func (o *OracleCceDecision) GetReason() string`

GetReason returns the Reason field if non-nil, zero value otherwise.

### GetReasonOk

`func (o *OracleCceDecision) GetReasonOk() (*string, bool)`

GetReasonOk returns a tuple with the Reason field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetReason

`func (o *OracleCceDecision) SetReason(v string)`

SetReason sets Reason field to given value.

### HasReason

`func (o *OracleCceDecision) HasReason() bool`

HasReason returns a boolean if a field has been set.

### GetRequestId

`func (o *OracleCceDecision) GetRequestId() string`

GetRequestId returns the RequestId field if non-nil, zero value otherwise.

### GetRequestIdOk

`func (o *OracleCceDecision) GetRequestIdOk() (*string, bool)`

GetRequestIdOk returns a tuple with the RequestId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRequestId

`func (o *OracleCceDecision) SetRequestId(v string)`

SetRequestId sets RequestId field to given value.

### HasRequestId

`func (o *OracleCceDecision) HasRequestId() bool`

HasRequestId returns a boolean if a field has been set.

### GetSalesReps

`func (o *OracleCceDecision) GetSalesReps() []OracleCceSalesRep`

GetSalesReps returns the SalesReps field if non-nil, zero value otherwise.

### GetSalesRepsOk

`func (o *OracleCceDecision) GetSalesRepsOk() (*[]OracleCceSalesRep, bool)`

GetSalesRepsOk returns a tuple with the SalesReps field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSalesReps

`func (o *OracleCceDecision) SetSalesReps(v []OracleCceSalesRep)`

SetSalesReps sets SalesReps field to given value.

### HasSalesReps

`func (o *OracleCceDecision) HasSalesReps() bool`

HasSalesReps returns a boolean if a field has been set.

### GetState

`func (o *OracleCceDecision) GetState() StructsOracleCceDecisionState`

GetState returns the State field if non-nil, zero value otherwise.

### GetStateOk

`func (o *OracleCceDecision) GetStateOk() (*StructsOracleCceDecisionState, bool)`

GetStateOk returns a tuple with the State field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetState

`func (o *OracleCceDecision) SetState(v StructsOracleCceDecisionState)`

SetState sets State field to given value.

### HasState

`func (o *OracleCceDecision) HasState() bool`

HasState returns a boolean if a field has been set.

### GetSubmittedAt

`func (o *OracleCceDecision) GetSubmittedAt() string`

GetSubmittedAt returns the SubmittedAt field if non-nil, zero value otherwise.

### GetSubmittedAtOk

`func (o *OracleCceDecision) GetSubmittedAtOk() (*string, bool)`

GetSubmittedAtOk returns a tuple with the SubmittedAt field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSubmittedAt

`func (o *OracleCceDecision) SetSubmittedAt(v string)`

SetSubmittedAt sets SubmittedAt field to given value.

### HasSubmittedAt

`func (o *OracleCceDecision) HasSubmittedAt() bool`

HasSubmittedAt returns a boolean if a field has been set.

### GetSubmittedBy

`func (o *OracleCceDecision) GetSubmittedBy() string`

GetSubmittedBy returns the SubmittedBy field if non-nil, zero value otherwise.

### GetSubmittedByOk

`func (o *OracleCceDecision) GetSubmittedByOk() (*string, bool)`

GetSubmittedByOk returns a tuple with the SubmittedBy field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSubmittedBy

`func (o *OracleCceDecision) SetSubmittedBy(v string)`

SetSubmittedBy sets SubmittedBy field to given value.

### HasSubmittedBy

`func (o *OracleCceDecision) HasSubmittedBy() bool`

HasSubmittedBy returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


