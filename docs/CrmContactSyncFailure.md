# CrmContactSyncFailure

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**ContactType** | Pointer to **string** | ContactType is the contact&#39;s role on the cloud team: the ACE role (e.g. \&quot;AWS Sales Rep\&quot;) for AWS, the person&#39;s title for Azure. | [optional] 
**Crm** | Pointer to [**Partner**](Partner.md) | CRM is the CRM that refused the contact: SALESFORCE or HUBSPOT. | [optional] 
**Email** | Pointer to **string** | Email of the contact, as the cloud partner sent it. | [optional] 
**FirstFailedAt** | Pointer to **time.Time** | FirstFailedAt is when the contact first failed; it stays put while the contact keeps failing. | [optional] 
**LastFailedAt** | Pointer to **time.Time** | LastFailedAt is when the contact last failed. | [optional] 
**Message** | Pointer to **string** | Message is the CRM&#39;s error message, verbatim. | [optional] 
**Reason** | Pointer to [**CrmContactSyncFailureReason**](CrmContactSyncFailureReason.md) |  | [optional] 
**StatusCode** | Pointer to **string** | StatusCode is the CRM&#39;s error code (e.g. DUPLICATES_DETECTED), or the HTTP status for HubSpot. | [optional] 

## Methods

### NewCrmContactSyncFailure

`func NewCrmContactSyncFailure() *CrmContactSyncFailure`

NewCrmContactSyncFailure instantiates a new CrmContactSyncFailure object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewCrmContactSyncFailureWithDefaults

`func NewCrmContactSyncFailureWithDefaults() *CrmContactSyncFailure`

NewCrmContactSyncFailureWithDefaults instantiates a new CrmContactSyncFailure object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetContactType

`func (o *CrmContactSyncFailure) GetContactType() string`

GetContactType returns the ContactType field if non-nil, zero value otherwise.

### GetContactTypeOk

`func (o *CrmContactSyncFailure) GetContactTypeOk() (*string, bool)`

GetContactTypeOk returns a tuple with the ContactType field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetContactType

`func (o *CrmContactSyncFailure) SetContactType(v string)`

SetContactType sets ContactType field to given value.

### HasContactType

`func (o *CrmContactSyncFailure) HasContactType() bool`

HasContactType returns a boolean if a field has been set.

### GetCrm

`func (o *CrmContactSyncFailure) GetCrm() Partner`

GetCrm returns the Crm field if non-nil, zero value otherwise.

### GetCrmOk

`func (o *CrmContactSyncFailure) GetCrmOk() (*Partner, bool)`

GetCrmOk returns a tuple with the Crm field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCrm

`func (o *CrmContactSyncFailure) SetCrm(v Partner)`

SetCrm sets Crm field to given value.

### HasCrm

`func (o *CrmContactSyncFailure) HasCrm() bool`

HasCrm returns a boolean if a field has been set.

### GetEmail

`func (o *CrmContactSyncFailure) GetEmail() string`

GetEmail returns the Email field if non-nil, zero value otherwise.

### GetEmailOk

`func (o *CrmContactSyncFailure) GetEmailOk() (*string, bool)`

GetEmailOk returns a tuple with the Email field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetEmail

`func (o *CrmContactSyncFailure) SetEmail(v string)`

SetEmail sets Email field to given value.

### HasEmail

`func (o *CrmContactSyncFailure) HasEmail() bool`

HasEmail returns a boolean if a field has been set.

### GetFirstFailedAt

`func (o *CrmContactSyncFailure) GetFirstFailedAt() time.Time`

GetFirstFailedAt returns the FirstFailedAt field if non-nil, zero value otherwise.

### GetFirstFailedAtOk

`func (o *CrmContactSyncFailure) GetFirstFailedAtOk() (*time.Time, bool)`

GetFirstFailedAtOk returns a tuple with the FirstFailedAt field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetFirstFailedAt

`func (o *CrmContactSyncFailure) SetFirstFailedAt(v time.Time)`

SetFirstFailedAt sets FirstFailedAt field to given value.

### HasFirstFailedAt

`func (o *CrmContactSyncFailure) HasFirstFailedAt() bool`

HasFirstFailedAt returns a boolean if a field has been set.

### GetLastFailedAt

`func (o *CrmContactSyncFailure) GetLastFailedAt() time.Time`

GetLastFailedAt returns the LastFailedAt field if non-nil, zero value otherwise.

### GetLastFailedAtOk

`func (o *CrmContactSyncFailure) GetLastFailedAtOk() (*time.Time, bool)`

GetLastFailedAtOk returns a tuple with the LastFailedAt field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLastFailedAt

`func (o *CrmContactSyncFailure) SetLastFailedAt(v time.Time)`

SetLastFailedAt sets LastFailedAt field to given value.

### HasLastFailedAt

`func (o *CrmContactSyncFailure) HasLastFailedAt() bool`

HasLastFailedAt returns a boolean if a field has been set.

### GetMessage

`func (o *CrmContactSyncFailure) GetMessage() string`

GetMessage returns the Message field if non-nil, zero value otherwise.

### GetMessageOk

`func (o *CrmContactSyncFailure) GetMessageOk() (*string, bool)`

GetMessageOk returns a tuple with the Message field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMessage

`func (o *CrmContactSyncFailure) SetMessage(v string)`

SetMessage sets Message field to given value.

### HasMessage

`func (o *CrmContactSyncFailure) HasMessage() bool`

HasMessage returns a boolean if a field has been set.

### GetReason

`func (o *CrmContactSyncFailure) GetReason() CrmContactSyncFailureReason`

GetReason returns the Reason field if non-nil, zero value otherwise.

### GetReasonOk

`func (o *CrmContactSyncFailure) GetReasonOk() (*CrmContactSyncFailureReason, bool)`

GetReasonOk returns a tuple with the Reason field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetReason

`func (o *CrmContactSyncFailure) SetReason(v CrmContactSyncFailureReason)`

SetReason sets Reason field to given value.

### HasReason

`func (o *CrmContactSyncFailure) HasReason() bool`

HasReason returns a boolean if a field has been set.

### GetStatusCode

`func (o *CrmContactSyncFailure) GetStatusCode() string`

GetStatusCode returns the StatusCode field if non-nil, zero value otherwise.

### GetStatusCodeOk

`func (o *CrmContactSyncFailure) GetStatusCodeOk() (*string, bool)`

GetStatusCodeOk returns a tuple with the StatusCode field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetStatusCode

`func (o *CrmContactSyncFailure) SetStatusCode(v string)`

SetStatusCode sets StatusCode field to given value.

### HasStatusCode

`func (o *CrmContactSyncFailure) HasStatusCode() bool`

HasStatusCode returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


