# SugerPublicRegistration

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**AttributionRole** | Pointer to **string** | AttributionRole is the role the partner picked on the form (\&quot;sourced\&quot; / \&quot;influenced\&quot; / \&quot;transacted\&quot;), empty when it picked none. The partner&#39;s copy, written once the partner exists, claims it; none is no claim. | [optional] 
**InvitationId** | Pointer to **string** | InvitationID is the held PartnerInvitation raised for this submission, so accepting the co-sell can mark it accepted too. | [optional] 
**RegisteredAt** | Pointer to **time.Time** | RegisteredAt is when the public form was submitted. | [optional] 
**SubmitterEmail** | Pointer to **string** | SubmitterEmail / SubmitterName identify who registered the deal via the public form (the partner-side contact). Display + audit only. | [optional] 
**SubmitterName** | Pointer to **string** |  | [optional] 

## Methods

### NewSugerPublicRegistration

`func NewSugerPublicRegistration() *SugerPublicRegistration`

NewSugerPublicRegistration instantiates a new SugerPublicRegistration object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewSugerPublicRegistrationWithDefaults

`func NewSugerPublicRegistrationWithDefaults() *SugerPublicRegistration`

NewSugerPublicRegistrationWithDefaults instantiates a new SugerPublicRegistration object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetAttributionRole

`func (o *SugerPublicRegistration) GetAttributionRole() string`

GetAttributionRole returns the AttributionRole field if non-nil, zero value otherwise.

### GetAttributionRoleOk

`func (o *SugerPublicRegistration) GetAttributionRoleOk() (*string, bool)`

GetAttributionRoleOk returns a tuple with the AttributionRole field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAttributionRole

`func (o *SugerPublicRegistration) SetAttributionRole(v string)`

SetAttributionRole sets AttributionRole field to given value.

### HasAttributionRole

`func (o *SugerPublicRegistration) HasAttributionRole() bool`

HasAttributionRole returns a boolean if a field has been set.

### GetInvitationId

`func (o *SugerPublicRegistration) GetInvitationId() string`

GetInvitationId returns the InvitationId field if non-nil, zero value otherwise.

### GetInvitationIdOk

`func (o *SugerPublicRegistration) GetInvitationIdOk() (*string, bool)`

GetInvitationIdOk returns a tuple with the InvitationId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetInvitationId

`func (o *SugerPublicRegistration) SetInvitationId(v string)`

SetInvitationId sets InvitationId field to given value.

### HasInvitationId

`func (o *SugerPublicRegistration) HasInvitationId() bool`

HasInvitationId returns a boolean if a field has been set.

### GetRegisteredAt

`func (o *SugerPublicRegistration) GetRegisteredAt() time.Time`

GetRegisteredAt returns the RegisteredAt field if non-nil, zero value otherwise.

### GetRegisteredAtOk

`func (o *SugerPublicRegistration) GetRegisteredAtOk() (*time.Time, bool)`

GetRegisteredAtOk returns a tuple with the RegisteredAt field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRegisteredAt

`func (o *SugerPublicRegistration) SetRegisteredAt(v time.Time)`

SetRegisteredAt sets RegisteredAt field to given value.

### HasRegisteredAt

`func (o *SugerPublicRegistration) HasRegisteredAt() bool`

HasRegisteredAt returns a boolean if a field has been set.

### GetSubmitterEmail

`func (o *SugerPublicRegistration) GetSubmitterEmail() string`

GetSubmitterEmail returns the SubmitterEmail field if non-nil, zero value otherwise.

### GetSubmitterEmailOk

`func (o *SugerPublicRegistration) GetSubmitterEmailOk() (*string, bool)`

GetSubmitterEmailOk returns a tuple with the SubmitterEmail field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSubmitterEmail

`func (o *SugerPublicRegistration) SetSubmitterEmail(v string)`

SetSubmitterEmail sets SubmitterEmail field to given value.

### HasSubmitterEmail

`func (o *SugerPublicRegistration) HasSubmitterEmail() bool`

HasSubmitterEmail returns a boolean if a field has been set.

### GetSubmitterName

`func (o *SugerPublicRegistration) GetSubmitterName() string`

GetSubmitterName returns the SubmitterName field if non-nil, zero value otherwise.

### GetSubmitterNameOk

`func (o *SugerPublicRegistration) GetSubmitterNameOk() (*string, bool)`

GetSubmitterNameOk returns a tuple with the SubmitterName field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSubmitterName

`func (o *SugerPublicRegistration) SetSubmitterName(v string)`

SetSubmitterName sets SubmitterName field to given value.

### HasSubmitterName

`func (o *SugerPublicRegistration) HasSubmitterName() bool`

HasSubmitterName returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


