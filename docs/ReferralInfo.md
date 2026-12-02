# ReferralInfo

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**AceEngagementInvitation** | Pointer to [**TypesEngagementInvitation**](TypesEngagementInvitation.md) | AceEngagementInvitation stores the inbound engagement invitation received from AWS Partner Central. | [optional] 
**AceOpportunity** | Pointer to [**AceOpportunity**](AceOpportunity.md) | The ACE Opportunity for AWS Cosell S3 referrals. | [optional] 
**AceOpportunityV2** | Pointer to [**TypesAceOpportunityV2**](TypesAceOpportunityV2.md) | The ACE opportunity for AWS Cosell API referrals | [optional] 
**AceOutboundEngagementInvitations** | Pointer to [**[]TypesEngagementInvitation**](TypesEngagementInvitation.md) | AceOutboundEngagementInvitations stores all outbound engagement invitations sent to partners. | [optional] 
**CreateMicrosoftReferralRequest** | Pointer to [**CreateReferralRequest**](CreateReferralRequest.md) |  | [optional] 
**GcpOpportunity** | Pointer to [**GCPOpportunity**](GCPOpportunity.md) |  | [optional] 
**GcpOpportunityV2** | Pointer to [**TypesOpportunity**](TypesOpportunity.md) |  | [optional] 
**MicrosoftReferralSet** | Pointer to [**MicrosoftReferralSet**](MicrosoftReferralSet.md) |  | [optional] 
**SugerOpportunity** | Pointer to [**SugerOpportunity**](SugerOpportunity.md) | SugerOpportunity stores the PRM co-sell opportunity data for partner&#x3D;SUGER referrals. | [optional] 

## Methods

### NewReferralInfo

`func NewReferralInfo() *ReferralInfo`

NewReferralInfo instantiates a new ReferralInfo object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewReferralInfoWithDefaults

`func NewReferralInfoWithDefaults() *ReferralInfo`

NewReferralInfoWithDefaults instantiates a new ReferralInfo object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetAceEngagementInvitation

`func (o *ReferralInfo) GetAceEngagementInvitation() TypesEngagementInvitation`

GetAceEngagementInvitation returns the AceEngagementInvitation field if non-nil, zero value otherwise.

### GetAceEngagementInvitationOk

`func (o *ReferralInfo) GetAceEngagementInvitationOk() (*TypesEngagementInvitation, bool)`

GetAceEngagementInvitationOk returns a tuple with the AceEngagementInvitation field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAceEngagementInvitation

`func (o *ReferralInfo) SetAceEngagementInvitation(v TypesEngagementInvitation)`

SetAceEngagementInvitation sets AceEngagementInvitation field to given value.

### HasAceEngagementInvitation

`func (o *ReferralInfo) HasAceEngagementInvitation() bool`

HasAceEngagementInvitation returns a boolean if a field has been set.

### GetAceOpportunity

`func (o *ReferralInfo) GetAceOpportunity() AceOpportunity`

GetAceOpportunity returns the AceOpportunity field if non-nil, zero value otherwise.

### GetAceOpportunityOk

`func (o *ReferralInfo) GetAceOpportunityOk() (*AceOpportunity, bool)`

GetAceOpportunityOk returns a tuple with the AceOpportunity field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAceOpportunity

`func (o *ReferralInfo) SetAceOpportunity(v AceOpportunity)`

SetAceOpportunity sets AceOpportunity field to given value.

### HasAceOpportunity

`func (o *ReferralInfo) HasAceOpportunity() bool`

HasAceOpportunity returns a boolean if a field has been set.

### GetAceOpportunityV2

`func (o *ReferralInfo) GetAceOpportunityV2() TypesAceOpportunityV2`

GetAceOpportunityV2 returns the AceOpportunityV2 field if non-nil, zero value otherwise.

### GetAceOpportunityV2Ok

`func (o *ReferralInfo) GetAceOpportunityV2Ok() (*TypesAceOpportunityV2, bool)`

GetAceOpportunityV2Ok returns a tuple with the AceOpportunityV2 field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAceOpportunityV2

`func (o *ReferralInfo) SetAceOpportunityV2(v TypesAceOpportunityV2)`

SetAceOpportunityV2 sets AceOpportunityV2 field to given value.

### HasAceOpportunityV2

`func (o *ReferralInfo) HasAceOpportunityV2() bool`

HasAceOpportunityV2 returns a boolean if a field has been set.

### GetAceOutboundEngagementInvitations

`func (o *ReferralInfo) GetAceOutboundEngagementInvitations() []TypesEngagementInvitation`

GetAceOutboundEngagementInvitations returns the AceOutboundEngagementInvitations field if non-nil, zero value otherwise.

### GetAceOutboundEngagementInvitationsOk

`func (o *ReferralInfo) GetAceOutboundEngagementInvitationsOk() (*[]TypesEngagementInvitation, bool)`

GetAceOutboundEngagementInvitationsOk returns a tuple with the AceOutboundEngagementInvitations field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAceOutboundEngagementInvitations

`func (o *ReferralInfo) SetAceOutboundEngagementInvitations(v []TypesEngagementInvitation)`

SetAceOutboundEngagementInvitations sets AceOutboundEngagementInvitations field to given value.

### HasAceOutboundEngagementInvitations

`func (o *ReferralInfo) HasAceOutboundEngagementInvitations() bool`

HasAceOutboundEngagementInvitations returns a boolean if a field has been set.

### GetCreateMicrosoftReferralRequest

`func (o *ReferralInfo) GetCreateMicrosoftReferralRequest() CreateReferralRequest`

GetCreateMicrosoftReferralRequest returns the CreateMicrosoftReferralRequest field if non-nil, zero value otherwise.

### GetCreateMicrosoftReferralRequestOk

`func (o *ReferralInfo) GetCreateMicrosoftReferralRequestOk() (*CreateReferralRequest, bool)`

GetCreateMicrosoftReferralRequestOk returns a tuple with the CreateMicrosoftReferralRequest field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCreateMicrosoftReferralRequest

`func (o *ReferralInfo) SetCreateMicrosoftReferralRequest(v CreateReferralRequest)`

SetCreateMicrosoftReferralRequest sets CreateMicrosoftReferralRequest field to given value.

### HasCreateMicrosoftReferralRequest

`func (o *ReferralInfo) HasCreateMicrosoftReferralRequest() bool`

HasCreateMicrosoftReferralRequest returns a boolean if a field has been set.

### GetGcpOpportunity

`func (o *ReferralInfo) GetGcpOpportunity() GCPOpportunity`

GetGcpOpportunity returns the GcpOpportunity field if non-nil, zero value otherwise.

### GetGcpOpportunityOk

`func (o *ReferralInfo) GetGcpOpportunityOk() (*GCPOpportunity, bool)`

GetGcpOpportunityOk returns a tuple with the GcpOpportunity field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetGcpOpportunity

`func (o *ReferralInfo) SetGcpOpportunity(v GCPOpportunity)`

SetGcpOpportunity sets GcpOpportunity field to given value.

### HasGcpOpportunity

`func (o *ReferralInfo) HasGcpOpportunity() bool`

HasGcpOpportunity returns a boolean if a field has been set.

### GetGcpOpportunityV2

`func (o *ReferralInfo) GetGcpOpportunityV2() TypesOpportunity`

GetGcpOpportunityV2 returns the GcpOpportunityV2 field if non-nil, zero value otherwise.

### GetGcpOpportunityV2Ok

`func (o *ReferralInfo) GetGcpOpportunityV2Ok() (*TypesOpportunity, bool)`

GetGcpOpportunityV2Ok returns a tuple with the GcpOpportunityV2 field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetGcpOpportunityV2

`func (o *ReferralInfo) SetGcpOpportunityV2(v TypesOpportunity)`

SetGcpOpportunityV2 sets GcpOpportunityV2 field to given value.

### HasGcpOpportunityV2

`func (o *ReferralInfo) HasGcpOpportunityV2() bool`

HasGcpOpportunityV2 returns a boolean if a field has been set.

### GetMicrosoftReferralSet

`func (o *ReferralInfo) GetMicrosoftReferralSet() MicrosoftReferralSet`

GetMicrosoftReferralSet returns the MicrosoftReferralSet field if non-nil, zero value otherwise.

### GetMicrosoftReferralSetOk

`func (o *ReferralInfo) GetMicrosoftReferralSetOk() (*MicrosoftReferralSet, bool)`

GetMicrosoftReferralSetOk returns a tuple with the MicrosoftReferralSet field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMicrosoftReferralSet

`func (o *ReferralInfo) SetMicrosoftReferralSet(v MicrosoftReferralSet)`

SetMicrosoftReferralSet sets MicrosoftReferralSet field to given value.

### HasMicrosoftReferralSet

`func (o *ReferralInfo) HasMicrosoftReferralSet() bool`

HasMicrosoftReferralSet returns a boolean if a field has been set.

### GetSugerOpportunity

`func (o *ReferralInfo) GetSugerOpportunity() SugerOpportunity`

GetSugerOpportunity returns the SugerOpportunity field if non-nil, zero value otherwise.

### GetSugerOpportunityOk

`func (o *ReferralInfo) GetSugerOpportunityOk() (*SugerOpportunity, bool)`

GetSugerOpportunityOk returns a tuple with the SugerOpportunity field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSugerOpportunity

`func (o *ReferralInfo) SetSugerOpportunity(v SugerOpportunity)`

SetSugerOpportunity sets SugerOpportunity field to given value.

### HasSugerOpportunity

`func (o *ReferralInfo) HasSugerOpportunity() bool`

HasSugerOpportunity returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


