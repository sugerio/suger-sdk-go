# OracleCcePartnerContactsWrite

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**ConfirmedAt** | Pointer to **string** |  | [optional] 
**Contacts** | Pointer to [**[]OracleCceSalesRep**](OracleCceSalesRep.md) |  | [optional] 
**LastCorrelationId** | Pointer to **string** |  | [optional] 
**LastErrorCode** | Pointer to **string** |  | [optional] 
**LastErrorMessage** | Pointer to **string** |  | [optional] 
**RequestId** | Pointer to **string** | RequestID is the ORCL-RequestId, persisted before the first send and reused on resends. | [optional] 
**State** | Pointer to [**StructsOracleCceDecisionState**](StructsOracleCceDecisionState.md) |  | [optional] 
**SubmittedAt** | Pointer to **string** |  | [optional] 
**SubmittedBy** | Pointer to **string** | SubmittedBy is the email of the person who added the reps; empty when the CRM field mapping (the outbound sync) did. | [optional] 

## Methods

### NewOracleCcePartnerContactsWrite

`func NewOracleCcePartnerContactsWrite() *OracleCcePartnerContactsWrite`

NewOracleCcePartnerContactsWrite instantiates a new OracleCcePartnerContactsWrite object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewOracleCcePartnerContactsWriteWithDefaults

`func NewOracleCcePartnerContactsWriteWithDefaults() *OracleCcePartnerContactsWrite`

NewOracleCcePartnerContactsWriteWithDefaults instantiates a new OracleCcePartnerContactsWrite object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetConfirmedAt

`func (o *OracleCcePartnerContactsWrite) GetConfirmedAt() string`

GetConfirmedAt returns the ConfirmedAt field if non-nil, zero value otherwise.

### GetConfirmedAtOk

`func (o *OracleCcePartnerContactsWrite) GetConfirmedAtOk() (*string, bool)`

GetConfirmedAtOk returns a tuple with the ConfirmedAt field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetConfirmedAt

`func (o *OracleCcePartnerContactsWrite) SetConfirmedAt(v string)`

SetConfirmedAt sets ConfirmedAt field to given value.

### HasConfirmedAt

`func (o *OracleCcePartnerContactsWrite) HasConfirmedAt() bool`

HasConfirmedAt returns a boolean if a field has been set.

### GetContacts

`func (o *OracleCcePartnerContactsWrite) GetContacts() []OracleCceSalesRep`

GetContacts returns the Contacts field if non-nil, zero value otherwise.

### GetContactsOk

`func (o *OracleCcePartnerContactsWrite) GetContactsOk() (*[]OracleCceSalesRep, bool)`

GetContactsOk returns a tuple with the Contacts field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetContacts

`func (o *OracleCcePartnerContactsWrite) SetContacts(v []OracleCceSalesRep)`

SetContacts sets Contacts field to given value.

### HasContacts

`func (o *OracleCcePartnerContactsWrite) HasContacts() bool`

HasContacts returns a boolean if a field has been set.

### GetLastCorrelationId

`func (o *OracleCcePartnerContactsWrite) GetLastCorrelationId() string`

GetLastCorrelationId returns the LastCorrelationId field if non-nil, zero value otherwise.

### GetLastCorrelationIdOk

`func (o *OracleCcePartnerContactsWrite) GetLastCorrelationIdOk() (*string, bool)`

GetLastCorrelationIdOk returns a tuple with the LastCorrelationId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLastCorrelationId

`func (o *OracleCcePartnerContactsWrite) SetLastCorrelationId(v string)`

SetLastCorrelationId sets LastCorrelationId field to given value.

### HasLastCorrelationId

`func (o *OracleCcePartnerContactsWrite) HasLastCorrelationId() bool`

HasLastCorrelationId returns a boolean if a field has been set.

### GetLastErrorCode

`func (o *OracleCcePartnerContactsWrite) GetLastErrorCode() string`

GetLastErrorCode returns the LastErrorCode field if non-nil, zero value otherwise.

### GetLastErrorCodeOk

`func (o *OracleCcePartnerContactsWrite) GetLastErrorCodeOk() (*string, bool)`

GetLastErrorCodeOk returns a tuple with the LastErrorCode field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLastErrorCode

`func (o *OracleCcePartnerContactsWrite) SetLastErrorCode(v string)`

SetLastErrorCode sets LastErrorCode field to given value.

### HasLastErrorCode

`func (o *OracleCcePartnerContactsWrite) HasLastErrorCode() bool`

HasLastErrorCode returns a boolean if a field has been set.

### GetLastErrorMessage

`func (o *OracleCcePartnerContactsWrite) GetLastErrorMessage() string`

GetLastErrorMessage returns the LastErrorMessage field if non-nil, zero value otherwise.

### GetLastErrorMessageOk

`func (o *OracleCcePartnerContactsWrite) GetLastErrorMessageOk() (*string, bool)`

GetLastErrorMessageOk returns a tuple with the LastErrorMessage field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLastErrorMessage

`func (o *OracleCcePartnerContactsWrite) SetLastErrorMessage(v string)`

SetLastErrorMessage sets LastErrorMessage field to given value.

### HasLastErrorMessage

`func (o *OracleCcePartnerContactsWrite) HasLastErrorMessage() bool`

HasLastErrorMessage returns a boolean if a field has been set.

### GetRequestId

`func (o *OracleCcePartnerContactsWrite) GetRequestId() string`

GetRequestId returns the RequestId field if non-nil, zero value otherwise.

### GetRequestIdOk

`func (o *OracleCcePartnerContactsWrite) GetRequestIdOk() (*string, bool)`

GetRequestIdOk returns a tuple with the RequestId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRequestId

`func (o *OracleCcePartnerContactsWrite) SetRequestId(v string)`

SetRequestId sets RequestId field to given value.

### HasRequestId

`func (o *OracleCcePartnerContactsWrite) HasRequestId() bool`

HasRequestId returns a boolean if a field has been set.

### GetState

`func (o *OracleCcePartnerContactsWrite) GetState() StructsOracleCceDecisionState`

GetState returns the State field if non-nil, zero value otherwise.

### GetStateOk

`func (o *OracleCcePartnerContactsWrite) GetStateOk() (*StructsOracleCceDecisionState, bool)`

GetStateOk returns a tuple with the State field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetState

`func (o *OracleCcePartnerContactsWrite) SetState(v StructsOracleCceDecisionState)`

SetState sets State field to given value.

### HasState

`func (o *OracleCcePartnerContactsWrite) HasState() bool`

HasState returns a boolean if a field has been set.

### GetSubmittedAt

`func (o *OracleCcePartnerContactsWrite) GetSubmittedAt() string`

GetSubmittedAt returns the SubmittedAt field if non-nil, zero value otherwise.

### GetSubmittedAtOk

`func (o *OracleCcePartnerContactsWrite) GetSubmittedAtOk() (*string, bool)`

GetSubmittedAtOk returns a tuple with the SubmittedAt field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSubmittedAt

`func (o *OracleCcePartnerContactsWrite) SetSubmittedAt(v string)`

SetSubmittedAt sets SubmittedAt field to given value.

### HasSubmittedAt

`func (o *OracleCcePartnerContactsWrite) HasSubmittedAt() bool`

HasSubmittedAt returns a boolean if a field has been set.

### GetSubmittedBy

`func (o *OracleCcePartnerContactsWrite) GetSubmittedBy() string`

GetSubmittedBy returns the SubmittedBy field if non-nil, zero value otherwise.

### GetSubmittedByOk

`func (o *OracleCcePartnerContactsWrite) GetSubmittedByOk() (*string, bool)`

GetSubmittedByOk returns a tuple with the SubmittedBy field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSubmittedBy

`func (o *OracleCcePartnerContactsWrite) SetSubmittedBy(v string)`

SetSubmittedBy sets SubmittedBy field to given value.

### HasSubmittedBy

`func (o *OracleCcePartnerContactsWrite) HasSubmittedBy() bool`

HasSubmittedBy returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


