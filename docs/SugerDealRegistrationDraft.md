# SugerDealRegistrationDraft

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**AskMessageIds** | Pointer to **[]string** | AskMessageIDs is the subset of KnownMessageIDs that are OUR OWN outbound gap-filling asks (ActivityMaybeAskDealRegGaps), in send order. | [optional] 
**AskRounds** | Pointer to **int32** | AskRounds counts how many gap-filling asks have been sent. ActivityMaybeAskDealRegGaps caps this at 2 so an unresponsive or endlessly-partial thread doesn&#39;t nag a partner forever. | [optional] 
**AskedContacts** | Pointer to **[]string** | AskedContacts is every recipient email a gap-filling ask has been sent to — a reply from any of them is accepted onto this draft&#39;s thread even when it doesn&#39;t equal SenderEmail. | [optional] 
**CreatedReferralId** | Pointer to **string** | CreatedReferralID is set when the ISV confirmed this draft (ConfirmDealRegistrationDraft) — the referral the thread now belongs to. Only ever set on a soft-deleted (status DELETED) draft row: a later reply on the same thread correlates to the draft by Message-ID as before, but is routed onto this referral&#39;s Activity timeline (recordInboundEmailForReferral) instead of resurrecting a new draft. | [optional] 
**ExtractedContacts** | Pointer to [**[]SugerDealRegistrationContact**](SugerDealRegistrationContact.md) | ExtractedContacts are the customer-side contacts the AI extraction (PE-11531 slice 3, cosell/suger.ActivityExtractDealRegistrationDraft) found in the source email. Surfaced on the ISV review screen for reference only — they are NOT auto-mapped onto the referral (neither SugerCustomerInfo nor SugerOpportunity has a customer-contacts field); an ISV who wants to act on one copies it in manually. | [optional] 
**ExtractionError** | Pointer to **string** |  | [optional] 
**ExtractionStatus** | Pointer to **string** | PENDING | COMPLETED | FAILED | [optional] 
**KnownMessageIds** | Pointer to **[]string** | KnownMessageIDs is every Message-ID belonging to this draft&#39;s email thread — the originating email, every correlated reply, and every outbound gap-filling ask — used to correlate a newly inbound email to this draft via its In-Reply-To/References headers (recordDealRegistrationDraft&#39;s thread-correlation step). | [optional] 
**LastAskAt** | Pointer to **time.Time** | LastAskAt is when the most recent gap-filling ask was sent. | [optional] 
**MatchedPartnershipId** | Pointer to **string** |  | [optional] 
**OriginatingMessageId** | Pointer to **string** | RFC 5322 Message-ID | [optional] 
**ReadyNotifiedAt** | Pointer to **time.Time** | ReadyNotifiedAt stamps the one-and-only \&quot;ready to confirm\&quot; notification (ActivityNotifyDealRegReady). Non-nil means it has been sent — the notification must never repeat, or every later reply on the thread would re-send it. | [optional] 
**SenderAuthTier** | Pointer to **string** | SenderAuthTier is stamped at draft creation — see SugerDealRegistrationDraftSenderAuthTier. | [optional] 
**SenderEmail** | Pointer to **string** |  | [optional] 
**SenderName** | Pointer to **string** |  | [optional] 
**Slack** | Pointer to [**SugerDealRegistrationSlackSource**](SugerDealRegistrationSlackSource.md) | Slack is set only on Source&#x3D;SLACK drafts (PE-11532): the thread the deal was discussed in. ConfirmDealRegistrationDraft posts its receipt there. | [optional] 
**Source** | Pointer to **string** | \&quot;EMAIL\&quot; | [optional] 
**SourceObjects** | Pointer to [**[]SugerDealRegistrationSourceObject**](SugerDealRegistrationSourceObject.md) | SourceObjects is every email — the originating message plus every correlated follow-up reply — that has contributed extraction input to this draft, oldest first. | [optional] 
**SuggestedConfirmationContact** | Pointer to [**PartnerChampionContact**](PartnerChampionContact.md) | SuggestedConfirmationContact is who at the partner should confirm a Slack draft&#39;s deal (PE-11532): the Slack member who raised it, when that person is not one of the ISV&#39;s own Suger members. Resolved server-side from their Slack profile; the console prefills the confirm dialog&#39;s confirmation contact with it, and the ISV can change it. | [optional] 
**ThreadParticipants** | Pointer to **[]string** | ThreadParticipants is every To/Cc address on the draft&#39;s originating email, lowercased, excluding our own sesDomain addresses (the dealreg-&lt;orgId&gt;@ / cosell-&lt;referralId&gt;@ sinks themselves) — threadParticipantsFromEnvelope in inbound_email.go. This is the ISV member&#39;s per-deal trust grant: a reply from any of these addresses is accepted onto the thread as a follow-up (dealRegistrationFollowUpAuthorized) even though it isn&#39;t SenderEmail. Since PE-11531 restricted draft creation to ORG_MEMBER only, this is how a partner participates in a thread they could never have originated themselves — the ISV CCs (or TOs) them on the original email. | [optional] 

## Methods

### NewSugerDealRegistrationDraft

`func NewSugerDealRegistrationDraft() *SugerDealRegistrationDraft`

NewSugerDealRegistrationDraft instantiates a new SugerDealRegistrationDraft object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewSugerDealRegistrationDraftWithDefaults

`func NewSugerDealRegistrationDraftWithDefaults() *SugerDealRegistrationDraft`

NewSugerDealRegistrationDraftWithDefaults instantiates a new SugerDealRegistrationDraft object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetAskMessageIds

`func (o *SugerDealRegistrationDraft) GetAskMessageIds() []string`

GetAskMessageIds returns the AskMessageIds field if non-nil, zero value otherwise.

### GetAskMessageIdsOk

`func (o *SugerDealRegistrationDraft) GetAskMessageIdsOk() (*[]string, bool)`

GetAskMessageIdsOk returns a tuple with the AskMessageIds field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAskMessageIds

`func (o *SugerDealRegistrationDraft) SetAskMessageIds(v []string)`

SetAskMessageIds sets AskMessageIds field to given value.

### HasAskMessageIds

`func (o *SugerDealRegistrationDraft) HasAskMessageIds() bool`

HasAskMessageIds returns a boolean if a field has been set.

### GetAskRounds

`func (o *SugerDealRegistrationDraft) GetAskRounds() int32`

GetAskRounds returns the AskRounds field if non-nil, zero value otherwise.

### GetAskRoundsOk

`func (o *SugerDealRegistrationDraft) GetAskRoundsOk() (*int32, bool)`

GetAskRoundsOk returns a tuple with the AskRounds field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAskRounds

`func (o *SugerDealRegistrationDraft) SetAskRounds(v int32)`

SetAskRounds sets AskRounds field to given value.

### HasAskRounds

`func (o *SugerDealRegistrationDraft) HasAskRounds() bool`

HasAskRounds returns a boolean if a field has been set.

### GetAskedContacts

`func (o *SugerDealRegistrationDraft) GetAskedContacts() []string`

GetAskedContacts returns the AskedContacts field if non-nil, zero value otherwise.

### GetAskedContactsOk

`func (o *SugerDealRegistrationDraft) GetAskedContactsOk() (*[]string, bool)`

GetAskedContactsOk returns a tuple with the AskedContacts field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAskedContacts

`func (o *SugerDealRegistrationDraft) SetAskedContacts(v []string)`

SetAskedContacts sets AskedContacts field to given value.

### HasAskedContacts

`func (o *SugerDealRegistrationDraft) HasAskedContacts() bool`

HasAskedContacts returns a boolean if a field has been set.

### GetCreatedReferralId

`func (o *SugerDealRegistrationDraft) GetCreatedReferralId() string`

GetCreatedReferralId returns the CreatedReferralId field if non-nil, zero value otherwise.

### GetCreatedReferralIdOk

`func (o *SugerDealRegistrationDraft) GetCreatedReferralIdOk() (*string, bool)`

GetCreatedReferralIdOk returns a tuple with the CreatedReferralId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCreatedReferralId

`func (o *SugerDealRegistrationDraft) SetCreatedReferralId(v string)`

SetCreatedReferralId sets CreatedReferralId field to given value.

### HasCreatedReferralId

`func (o *SugerDealRegistrationDraft) HasCreatedReferralId() bool`

HasCreatedReferralId returns a boolean if a field has been set.

### GetExtractedContacts

`func (o *SugerDealRegistrationDraft) GetExtractedContacts() []SugerDealRegistrationContact`

GetExtractedContacts returns the ExtractedContacts field if non-nil, zero value otherwise.

### GetExtractedContactsOk

`func (o *SugerDealRegistrationDraft) GetExtractedContactsOk() (*[]SugerDealRegistrationContact, bool)`

GetExtractedContactsOk returns a tuple with the ExtractedContacts field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetExtractedContacts

`func (o *SugerDealRegistrationDraft) SetExtractedContacts(v []SugerDealRegistrationContact)`

SetExtractedContacts sets ExtractedContacts field to given value.

### HasExtractedContacts

`func (o *SugerDealRegistrationDraft) HasExtractedContacts() bool`

HasExtractedContacts returns a boolean if a field has been set.

### GetExtractionError

`func (o *SugerDealRegistrationDraft) GetExtractionError() string`

GetExtractionError returns the ExtractionError field if non-nil, zero value otherwise.

### GetExtractionErrorOk

`func (o *SugerDealRegistrationDraft) GetExtractionErrorOk() (*string, bool)`

GetExtractionErrorOk returns a tuple with the ExtractionError field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetExtractionError

`func (o *SugerDealRegistrationDraft) SetExtractionError(v string)`

SetExtractionError sets ExtractionError field to given value.

### HasExtractionError

`func (o *SugerDealRegistrationDraft) HasExtractionError() bool`

HasExtractionError returns a boolean if a field has been set.

### GetExtractionStatus

`func (o *SugerDealRegistrationDraft) GetExtractionStatus() string`

GetExtractionStatus returns the ExtractionStatus field if non-nil, zero value otherwise.

### GetExtractionStatusOk

`func (o *SugerDealRegistrationDraft) GetExtractionStatusOk() (*string, bool)`

GetExtractionStatusOk returns a tuple with the ExtractionStatus field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetExtractionStatus

`func (o *SugerDealRegistrationDraft) SetExtractionStatus(v string)`

SetExtractionStatus sets ExtractionStatus field to given value.

### HasExtractionStatus

`func (o *SugerDealRegistrationDraft) HasExtractionStatus() bool`

HasExtractionStatus returns a boolean if a field has been set.

### GetKnownMessageIds

`func (o *SugerDealRegistrationDraft) GetKnownMessageIds() []string`

GetKnownMessageIds returns the KnownMessageIds field if non-nil, zero value otherwise.

### GetKnownMessageIdsOk

`func (o *SugerDealRegistrationDraft) GetKnownMessageIdsOk() (*[]string, bool)`

GetKnownMessageIdsOk returns a tuple with the KnownMessageIds field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetKnownMessageIds

`func (o *SugerDealRegistrationDraft) SetKnownMessageIds(v []string)`

SetKnownMessageIds sets KnownMessageIds field to given value.

### HasKnownMessageIds

`func (o *SugerDealRegistrationDraft) HasKnownMessageIds() bool`

HasKnownMessageIds returns a boolean if a field has been set.

### GetLastAskAt

`func (o *SugerDealRegistrationDraft) GetLastAskAt() time.Time`

GetLastAskAt returns the LastAskAt field if non-nil, zero value otherwise.

### GetLastAskAtOk

`func (o *SugerDealRegistrationDraft) GetLastAskAtOk() (*time.Time, bool)`

GetLastAskAtOk returns a tuple with the LastAskAt field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLastAskAt

`func (o *SugerDealRegistrationDraft) SetLastAskAt(v time.Time)`

SetLastAskAt sets LastAskAt field to given value.

### HasLastAskAt

`func (o *SugerDealRegistrationDraft) HasLastAskAt() bool`

HasLastAskAt returns a boolean if a field has been set.

### GetMatchedPartnershipId

`func (o *SugerDealRegistrationDraft) GetMatchedPartnershipId() string`

GetMatchedPartnershipId returns the MatchedPartnershipId field if non-nil, zero value otherwise.

### GetMatchedPartnershipIdOk

`func (o *SugerDealRegistrationDraft) GetMatchedPartnershipIdOk() (*string, bool)`

GetMatchedPartnershipIdOk returns a tuple with the MatchedPartnershipId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMatchedPartnershipId

`func (o *SugerDealRegistrationDraft) SetMatchedPartnershipId(v string)`

SetMatchedPartnershipId sets MatchedPartnershipId field to given value.

### HasMatchedPartnershipId

`func (o *SugerDealRegistrationDraft) HasMatchedPartnershipId() bool`

HasMatchedPartnershipId returns a boolean if a field has been set.

### GetOriginatingMessageId

`func (o *SugerDealRegistrationDraft) GetOriginatingMessageId() string`

GetOriginatingMessageId returns the OriginatingMessageId field if non-nil, zero value otherwise.

### GetOriginatingMessageIdOk

`func (o *SugerDealRegistrationDraft) GetOriginatingMessageIdOk() (*string, bool)`

GetOriginatingMessageIdOk returns a tuple with the OriginatingMessageId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetOriginatingMessageId

`func (o *SugerDealRegistrationDraft) SetOriginatingMessageId(v string)`

SetOriginatingMessageId sets OriginatingMessageId field to given value.

### HasOriginatingMessageId

`func (o *SugerDealRegistrationDraft) HasOriginatingMessageId() bool`

HasOriginatingMessageId returns a boolean if a field has been set.

### GetReadyNotifiedAt

`func (o *SugerDealRegistrationDraft) GetReadyNotifiedAt() time.Time`

GetReadyNotifiedAt returns the ReadyNotifiedAt field if non-nil, zero value otherwise.

### GetReadyNotifiedAtOk

`func (o *SugerDealRegistrationDraft) GetReadyNotifiedAtOk() (*time.Time, bool)`

GetReadyNotifiedAtOk returns a tuple with the ReadyNotifiedAt field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetReadyNotifiedAt

`func (o *SugerDealRegistrationDraft) SetReadyNotifiedAt(v time.Time)`

SetReadyNotifiedAt sets ReadyNotifiedAt field to given value.

### HasReadyNotifiedAt

`func (o *SugerDealRegistrationDraft) HasReadyNotifiedAt() bool`

HasReadyNotifiedAt returns a boolean if a field has been set.

### GetSenderAuthTier

`func (o *SugerDealRegistrationDraft) GetSenderAuthTier() string`

GetSenderAuthTier returns the SenderAuthTier field if non-nil, zero value otherwise.

### GetSenderAuthTierOk

`func (o *SugerDealRegistrationDraft) GetSenderAuthTierOk() (*string, bool)`

GetSenderAuthTierOk returns a tuple with the SenderAuthTier field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSenderAuthTier

`func (o *SugerDealRegistrationDraft) SetSenderAuthTier(v string)`

SetSenderAuthTier sets SenderAuthTier field to given value.

### HasSenderAuthTier

`func (o *SugerDealRegistrationDraft) HasSenderAuthTier() bool`

HasSenderAuthTier returns a boolean if a field has been set.

### GetSenderEmail

`func (o *SugerDealRegistrationDraft) GetSenderEmail() string`

GetSenderEmail returns the SenderEmail field if non-nil, zero value otherwise.

### GetSenderEmailOk

`func (o *SugerDealRegistrationDraft) GetSenderEmailOk() (*string, bool)`

GetSenderEmailOk returns a tuple with the SenderEmail field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSenderEmail

`func (o *SugerDealRegistrationDraft) SetSenderEmail(v string)`

SetSenderEmail sets SenderEmail field to given value.

### HasSenderEmail

`func (o *SugerDealRegistrationDraft) HasSenderEmail() bool`

HasSenderEmail returns a boolean if a field has been set.

### GetSenderName

`func (o *SugerDealRegistrationDraft) GetSenderName() string`

GetSenderName returns the SenderName field if non-nil, zero value otherwise.

### GetSenderNameOk

`func (o *SugerDealRegistrationDraft) GetSenderNameOk() (*string, bool)`

GetSenderNameOk returns a tuple with the SenderName field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSenderName

`func (o *SugerDealRegistrationDraft) SetSenderName(v string)`

SetSenderName sets SenderName field to given value.

### HasSenderName

`func (o *SugerDealRegistrationDraft) HasSenderName() bool`

HasSenderName returns a boolean if a field has been set.

### GetSlack

`func (o *SugerDealRegistrationDraft) GetSlack() SugerDealRegistrationSlackSource`

GetSlack returns the Slack field if non-nil, zero value otherwise.

### GetSlackOk

`func (o *SugerDealRegistrationDraft) GetSlackOk() (*SugerDealRegistrationSlackSource, bool)`

GetSlackOk returns a tuple with the Slack field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSlack

`func (o *SugerDealRegistrationDraft) SetSlack(v SugerDealRegistrationSlackSource)`

SetSlack sets Slack field to given value.

### HasSlack

`func (o *SugerDealRegistrationDraft) HasSlack() bool`

HasSlack returns a boolean if a field has been set.

### GetSource

`func (o *SugerDealRegistrationDraft) GetSource() string`

GetSource returns the Source field if non-nil, zero value otherwise.

### GetSourceOk

`func (o *SugerDealRegistrationDraft) GetSourceOk() (*string, bool)`

GetSourceOk returns a tuple with the Source field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSource

`func (o *SugerDealRegistrationDraft) SetSource(v string)`

SetSource sets Source field to given value.

### HasSource

`func (o *SugerDealRegistrationDraft) HasSource() bool`

HasSource returns a boolean if a field has been set.

### GetSourceObjects

`func (o *SugerDealRegistrationDraft) GetSourceObjects() []SugerDealRegistrationSourceObject`

GetSourceObjects returns the SourceObjects field if non-nil, zero value otherwise.

### GetSourceObjectsOk

`func (o *SugerDealRegistrationDraft) GetSourceObjectsOk() (*[]SugerDealRegistrationSourceObject, bool)`

GetSourceObjectsOk returns a tuple with the SourceObjects field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSourceObjects

`func (o *SugerDealRegistrationDraft) SetSourceObjects(v []SugerDealRegistrationSourceObject)`

SetSourceObjects sets SourceObjects field to given value.

### HasSourceObjects

`func (o *SugerDealRegistrationDraft) HasSourceObjects() bool`

HasSourceObjects returns a boolean if a field has been set.

### GetSuggestedConfirmationContact

`func (o *SugerDealRegistrationDraft) GetSuggestedConfirmationContact() PartnerChampionContact`

GetSuggestedConfirmationContact returns the SuggestedConfirmationContact field if non-nil, zero value otherwise.

### GetSuggestedConfirmationContactOk

`func (o *SugerDealRegistrationDraft) GetSuggestedConfirmationContactOk() (*PartnerChampionContact, bool)`

GetSuggestedConfirmationContactOk returns a tuple with the SuggestedConfirmationContact field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSuggestedConfirmationContact

`func (o *SugerDealRegistrationDraft) SetSuggestedConfirmationContact(v PartnerChampionContact)`

SetSuggestedConfirmationContact sets SuggestedConfirmationContact field to given value.

### HasSuggestedConfirmationContact

`func (o *SugerDealRegistrationDraft) HasSuggestedConfirmationContact() bool`

HasSuggestedConfirmationContact returns a boolean if a field has been set.

### GetThreadParticipants

`func (o *SugerDealRegistrationDraft) GetThreadParticipants() []string`

GetThreadParticipants returns the ThreadParticipants field if non-nil, zero value otherwise.

### GetThreadParticipantsOk

`func (o *SugerDealRegistrationDraft) GetThreadParticipantsOk() (*[]string, bool)`

GetThreadParticipantsOk returns a tuple with the ThreadParticipants field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetThreadParticipants

`func (o *SugerDealRegistrationDraft) SetThreadParticipants(v []string)`

SetThreadParticipants sets ThreadParticipants field to given value.

### HasThreadParticipants

`func (o *SugerDealRegistrationDraft) HasThreadParticipants() bool`

HasThreadParticipants returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


