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
**OracleCceCommercialLinesWrite** | Pointer to [**OracleCceCommercialLinesWrite**](OracleCceCommercialLinesWrite.md) | OracleCceCommercialLinesWrite is the latest commercial lines change Suger sent (or is sending) to Oracle for an outbound partner&#x3D;ORACLE referral after its create, and its state. It is bookkeeping, not an input. The inbound sync never overwrites it. | [optional] 
**OracleCceCreate** | Pointer to [**OracleCceCreate**](OracleCceCreate.md) | OracleCceCreate is the create-engagement request of an outbound partner&#x3D;ORACLE referral and the state of sending it. It is bookkeeping, not an input: clients describe the engagement in info.oracleCceEngagement. The inbound sync never overwrites it. | [optional] 
**OracleCceDecision** | Pointer to [**OracleCceDecision**](OracleCceDecision.md) | OracleCceDecision holds the partner&#39;s accept/decline request for partner&#x3D;ORACLE referrals and the state of sending it to Oracle. The inbound sync never overwrites it. | [optional] 
**OracleCceEngagement** | Pointer to [**OracleCceEngagement**](OracleCceEngagement.md) | OracleCceEngagement mirrors the Oracle CCE engagement for partner&#x3D;ORACLE referrals. Only the inbound sync writes it; client updates never change it. | [optional] 
**OracleCceOutcome** | Pointer to [**OracleCceOutcome**](OracleCceOutcome.md) | OracleCceOutcome holds the deal outcome (WON/LOST) reported to Oracle for partner&#x3D;ORACLE referrals once the linked CRM opportunity closed. The inbound sync never overwrites it. | [optional] 
**OracleCcePartnerContactsWrite** | Pointer to [**OracleCcePartnerContactsWrite**](OracleCcePartnerContactsWrite.md) | OracleCcePartnerContactsWrite is the latest partner sales reps write Suger sent (or is sending) to Oracle for partner&#x3D;ORACLE referrals, and its state. It is bookkeeping, not an input: clients send the reps they want as info.oracleCceEngagement.contacts, and Suger appends the ones Oracle does not have. The inbound sync never overwrites it. | [optional] 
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

### GetOracleCceCommercialLinesWrite

`func (o *ReferralInfo) GetOracleCceCommercialLinesWrite() OracleCceCommercialLinesWrite`

GetOracleCceCommercialLinesWrite returns the OracleCceCommercialLinesWrite field if non-nil, zero value otherwise.

### GetOracleCceCommercialLinesWriteOk

`func (o *ReferralInfo) GetOracleCceCommercialLinesWriteOk() (*OracleCceCommercialLinesWrite, bool)`

GetOracleCceCommercialLinesWriteOk returns a tuple with the OracleCceCommercialLinesWrite field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetOracleCceCommercialLinesWrite

`func (o *ReferralInfo) SetOracleCceCommercialLinesWrite(v OracleCceCommercialLinesWrite)`

SetOracleCceCommercialLinesWrite sets OracleCceCommercialLinesWrite field to given value.

### HasOracleCceCommercialLinesWrite

`func (o *ReferralInfo) HasOracleCceCommercialLinesWrite() bool`

HasOracleCceCommercialLinesWrite returns a boolean if a field has been set.

### GetOracleCceCreate

`func (o *ReferralInfo) GetOracleCceCreate() OracleCceCreate`

GetOracleCceCreate returns the OracleCceCreate field if non-nil, zero value otherwise.

### GetOracleCceCreateOk

`func (o *ReferralInfo) GetOracleCceCreateOk() (*OracleCceCreate, bool)`

GetOracleCceCreateOk returns a tuple with the OracleCceCreate field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetOracleCceCreate

`func (o *ReferralInfo) SetOracleCceCreate(v OracleCceCreate)`

SetOracleCceCreate sets OracleCceCreate field to given value.

### HasOracleCceCreate

`func (o *ReferralInfo) HasOracleCceCreate() bool`

HasOracleCceCreate returns a boolean if a field has been set.

### GetOracleCceDecision

`func (o *ReferralInfo) GetOracleCceDecision() OracleCceDecision`

GetOracleCceDecision returns the OracleCceDecision field if non-nil, zero value otherwise.

### GetOracleCceDecisionOk

`func (o *ReferralInfo) GetOracleCceDecisionOk() (*OracleCceDecision, bool)`

GetOracleCceDecisionOk returns a tuple with the OracleCceDecision field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetOracleCceDecision

`func (o *ReferralInfo) SetOracleCceDecision(v OracleCceDecision)`

SetOracleCceDecision sets OracleCceDecision field to given value.

### HasOracleCceDecision

`func (o *ReferralInfo) HasOracleCceDecision() bool`

HasOracleCceDecision returns a boolean if a field has been set.

### GetOracleCceEngagement

`func (o *ReferralInfo) GetOracleCceEngagement() OracleCceEngagement`

GetOracleCceEngagement returns the OracleCceEngagement field if non-nil, zero value otherwise.

### GetOracleCceEngagementOk

`func (o *ReferralInfo) GetOracleCceEngagementOk() (*OracleCceEngagement, bool)`

GetOracleCceEngagementOk returns a tuple with the OracleCceEngagement field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetOracleCceEngagement

`func (o *ReferralInfo) SetOracleCceEngagement(v OracleCceEngagement)`

SetOracleCceEngagement sets OracleCceEngagement field to given value.

### HasOracleCceEngagement

`func (o *ReferralInfo) HasOracleCceEngagement() bool`

HasOracleCceEngagement returns a boolean if a field has been set.

### GetOracleCceOutcome

`func (o *ReferralInfo) GetOracleCceOutcome() OracleCceOutcome`

GetOracleCceOutcome returns the OracleCceOutcome field if non-nil, zero value otherwise.

### GetOracleCceOutcomeOk

`func (o *ReferralInfo) GetOracleCceOutcomeOk() (*OracleCceOutcome, bool)`

GetOracleCceOutcomeOk returns a tuple with the OracleCceOutcome field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetOracleCceOutcome

`func (o *ReferralInfo) SetOracleCceOutcome(v OracleCceOutcome)`

SetOracleCceOutcome sets OracleCceOutcome field to given value.

### HasOracleCceOutcome

`func (o *ReferralInfo) HasOracleCceOutcome() bool`

HasOracleCceOutcome returns a boolean if a field has been set.

### GetOracleCcePartnerContactsWrite

`func (o *ReferralInfo) GetOracleCcePartnerContactsWrite() OracleCcePartnerContactsWrite`

GetOracleCcePartnerContactsWrite returns the OracleCcePartnerContactsWrite field if non-nil, zero value otherwise.

### GetOracleCcePartnerContactsWriteOk

`func (o *ReferralInfo) GetOracleCcePartnerContactsWriteOk() (*OracleCcePartnerContactsWrite, bool)`

GetOracleCcePartnerContactsWriteOk returns a tuple with the OracleCcePartnerContactsWrite field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetOracleCcePartnerContactsWrite

`func (o *ReferralInfo) SetOracleCcePartnerContactsWrite(v OracleCcePartnerContactsWrite)`

SetOracleCcePartnerContactsWrite sets OracleCcePartnerContactsWrite field to given value.

### HasOracleCcePartnerContactsWrite

`func (o *ReferralInfo) HasOracleCcePartnerContactsWrite() bool`

HasOracleCcePartnerContactsWrite returns a boolean if a field has been set.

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


