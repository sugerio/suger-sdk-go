# SugerOpportunity

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**AcceptedDateTime** | Pointer to **time.Time** | AcceptedDateTime is when the partner accepted. | [optional] 
**AttributionChangedAt** | Pointer to **time.Time** | AttributionChangedAt and AttributionChangedBy record the Seller&#39;s latest change of this partner&#39;s role (inline, or a different role picked when accepting a claim) and the name of the person who made it. Server-set. | [optional] 
**AttributionChangedBy** | Pointer to **string** |  | [optional] 
**AttributionClaimedAt** | Pointer to **time.Time** | AttributionClaimedAt is when the partner claimed its AttributionRole by registering the deal itself: its own create (console, Salesforce, HubSpot) or the ISV&#39;s public registration form (PE-13034-2). Stamped server-side on the partner&#39;s copy only. Nil on deals the ISV shared or registered on the partner&#39;s behalf, and on deals created before the claim existed, so those never read as awaiting confirmation. | [optional] 
**AttributionConfirmedAt** | Pointer to **time.Time** | AttributionConfirmedAt is when the Seller accepted a claimed deal, which confirms (or changes) the partner&#39;s role. A claim awaits confirmation while AttributionClaimedAt is set and this is nil. Server-set. | [optional] 
**AttributionRole** | Pointer to [**StructsSugerAttributionRole**](StructsSugerAttributionRole.md) | AttributionRole is this partner copy&#39;s attribution role on the deal — WHY the partner is on it (PE-9737): \&quot;sourced\&quot; / \&quot;influenced\&quot; / \&quot;transacted\&quot;, or any custom non-empty string. Distinct from DealRole. It lives ONLY on each reseller (partner) copy — a Seller copy carries none (attribution describes a partner&#39;s part in the deal; the Seller reads each partner&#39;s role via the engagement view). Multi-partner engagements have one reseller copy per partner, each with its own AttributionRole + terms. | [optional] 
**ClosedErrorNote** | Pointer to **string** | ClosedErrorNote is the sender&#39;s note on that close, required when ClosedErrorReason is OTHER. | [optional] 
**ClosedErrorReason** | Pointer to **string** | ClosedErrorReason is why the sender closed the co-sell as error (status CLOSED_ERROR): one of the AI service&#39;s reason keys, DUPLICATE to OTHER. | [optional] 
**ClosedLostReason** | Pointer to **string** | ClosedLostReason is set when the ISV closes the deal as lost. | [optional] 
**CollaborationContext** | Pointer to [**SugerCollaborationContext**](SugerCollaborationContext.md) | CollaborationContext describes how the partner was invited and what is needed from them. | [optional] 
**CommissionLifecycle** | Pointer to [**CommissionLifecycle**](CommissionLifecycle.md) | CommissionLifecycle tracks the post-Won commission flow (PE-9350).  REFERRER-COPY-OWNED: the lifecycle lives ONLY on each Referrer (reseller) copy and is NEVER propagated to the Seller copy. The Seller reads it back through the engagement view&#39;s Seller gate. Nil until initialized at Won. | [optional] 
**CommissionPreview** | Pointer to [**SugerCommissionPreview**](SugerCommissionPreview.md) | CommissionPreview is the server-computed commission (amount + currency) produced via ComputeCommissionValue. Populated on the read path only — NOT persisted to the DB. The frontend reads this directly instead of mirroring the BE math, so the partner-side view doesn&#39;t need access to DealDetails.DealValueAmount to render the commission cell when the Seller has chosen to hide the deal value. nil for non-Won pre-commit shapes where there is not enough information to produce a number (e.g., TBD model, or Percentage without a deal value). | [optional] 
**CommissionsDisabled** | Pointer to **bool** | Multi-partner attribution (PE-9737): the create API is single-partner (top-level partnerId + attributionRole + revenueShareTerms describe THE partner); additional partners join an existing engagement through the InviteCosellPartners endpoint (SugerCoSellPartnerInput body), each getting its own reseller copy. The per-engagement partner summary for the list table is response-level (ListCosellReferralsResponse.EngagementPartners, keyed by referral id) — never a field on this persisted struct. CommissionsDisabled snapshots, at create time, that the PRM Cosell Commissions feature was NOT in play for this deal — stamped true only when either party lacked the feature (the bilateral both-on check failed). Mirrored identically to both copies and immutable after create, so a later org-config flip never rewrites an in-flight deal. The zero value (false) is the safe default: legacy rows and any un-stamped row read as commissions active. Read via CommissionsActive(); never the raw negative. When true, the commission surface (revenue-share terms, preview, lifecycle) is absent for the deal on both sides (PRM_COSELL_COMMISSIONS). | [optional] 
**Conversations** | Pointer to [**[]SugerCosellConversation**](SugerCosellConversation.md) | Conversations is the in-platform conversation thread surfaced on the co-sell detail page&#39;s Activity tab (PE-9488 Component 5). Each entry is one message from a participant. Email replies are NOT stored here — those are queried separately via the auditing / notification-event APIs. This array is for in-platform conversation only.  READ-ONLY on the write path: clients receive this on GET responses but MUST NOT modify it via PATCH. Direct changes via this field are rejected by the validator (CONVERSATION_DIRECT_EDIT). To add a message, send &#x60;newConversations&#x60; instead — the server stamps actor identity and appends.  SHARED CROSS-COPY: like CommissionLifecycle, both copies of the engagement carry the same Conversations. The engagement-sync workflow propagates additions to the counterpart row so seller and partner always see the same thread. | [optional] 
**CreatedDateTime** | Pointer to **time.Time** | CreatedDateTime is when this referral was created. | [optional] 
**CustomFields** | Pointer to **map[string]map[string]interface{}** | CustomFields holds the values of the ISV&#39;s own deal registration form fields (PE-12485), keyed by the field&#39;s key: a string for text, long text, date (YYYY-MM-DD), select, email, phone and url; a number for number and currency (an amount in the deal&#39;s currency); true or false for boolean (Yes/No); a list of strings for multiselect. Written and validated by the AI service against the ISV&#39;s form; a partner&#39;s copy holds only the fields the ISV lets partners see. Display only: Suger never reads a value to decide anything. | [optional] 
**CustomerInfo** | Pointer to [**SugerCustomerInfo**](SugerCustomerInfo.md) | CustomerInfo contains the customer&#39;s company information. | [optional] 
**DealDetails** | Pointer to [**SugerDealDetails**](SugerDealDetails.md) | DealDetails contains the deal information. | [optional] 
**DealRegistrationDraft** | Pointer to [**SugerDealRegistrationDraft**](SugerDealRegistrationDraft.md) | DealRegistrationDraft is only present on status&#x3D;DRAFT rows created from an inbound partner deal-registration email (PE-11531, dealreg-&lt;orgId&gt;@ &lt;sesDomain&gt;). It carries the email&#39;s provenance for the ISV&#39;s review screen and is CARRIED OVER onto the real referral&#39;s opportunity when the ISV confirms the draft (ConfirmDealRegistrationDraft, cosell/suger/dealreg_draft.go) — only the DRAFT row itself goes away (soft-deleted). This is what satisfies the registration_source&#x3D;email + originating_message_ref provenance requirement on the confirmed deal. | [optional] 
**DealRole** | Pointer to [**StructsSugerDealRole**](StructsSugerDealRole.md) | DealRole is this party&#39;s role on the deal on this copy: \&quot;Seller\&quot; (their org gets the revenue, partner earns commission) or \&quot;Referrer\&quot; (partner gets the revenue, this party earns commission). The two copies of a referral store inverse outer roles — outbound carries the originating party&#39;s role, and inbound carries the counterparty&#39;s. Read this field to decide \&quot;what is my role on this copy\&quot;; never CollaborationContext.DealRole. | [optional] 
**DeclineReason** | Pointer to **string** | DeclineReason is set when the partner declines. | [optional] 
**Direction** | Pointer to **string** | Direction is \&quot;Outbound\&quot; (ISV) or \&quot;Inbound\&quot; (partner). | [optional] 
**EngagementId** | Pointer to **string** | EngagementID is a shared UUID linking the ISV&#39;s and partner&#39;s referral rows. | [optional] 
**ExpirationDateTime** | Pointer to **time.Time** | ExpirationDateTime is when the co-sell expires if not accepted. | [optional] 
**ExternalReferenceId** | Pointer to **string** | ExternalReferenceID is the CRM opportunity ID or any external reference ID. | [optional] 
**MatchedBuyerId** | Pointer to **string** | MatchedBuyerID is the identity.buyer record auto-matched to this co-sell&#39;s end customer by domain (CustomerInfo.Website → buyer info.companyInfo.emailDomain), set on the ISV&#39;s (outbound) copy. Drives the §3 CPPO↔co-sell linking and the \&quot;End Customer ✓ Matched\&quot; surface. Empty when no unambiguous buyer matched (PE-10590 §2). | [optional] 
**NewConversations** | Pointer to [**[]SugerCosellConversation**](SugerCosellConversation.md) | NewConversations is the REQUEST-ONLY append channel for the in- platform conversation thread. Clients submit one or more new messages here on PATCH; the server stamps ID / actor identity / timestamp / source server-side, validates Body is non-empty, appends to Conversations, and clears NewConversations before persisting (the persisted shape never carries this field at the parent level). | [optional] 
**NextSteps** | Pointer to **string** | NextSteps is a per-party, free-form field describing the immediate next actions for this co-sell. Either party can edit their own copy; never synced across copies. | [optional] 
**OnBehalfRegistration** | Pointer to [**SugerOnBehalfRegistration**](SugerOnBehalfRegistration.md) | OnBehalfRegistration is set only on co-sells an ISV registered on a partner&#39;s behalf (PE-11161). Nil on every ordinary co-sell. | [optional] 
**PartnerActionGrants** | Pointer to [**map[string][]SugerPartnerActionToken**](array.md) | PartnerActionGrants records the one-click credentials issued to partners who DO have a console login (PE-12411) — accept, close won, close lost, approve commission change.  Same credential type and the same storage contract as the map above: hashes only, cleared on use, so what remains is an audit record rather than anything that can act. The shape is the whole difference between the two, and it is the semantic difference: a token is ONE credential per action, a grant is one per RECIPIENT per action, because the email that carries a grant is addressed to one person. Sharing a credential across a deal team would record every click under whoever the first address happened to be.  A second field rather than a wider first one: widening would turn a JSON object into an array on every on-behalf row already in the database.  Unlike PartnerActionTokens these authorize action on THIS row, and they do not stand alone: consuming one resolves IssuedToEmail to a Suger user and requires that user to hold an editing role in this row&#39;s organization. The credential says which action, on which row, offered to whom; the membership check says whether that person may perform it.  Server-owned: create drops it from the request body and the update merge never copies it from a patch, so a client value can never be persisted — a stale echo from the console is simply ignored. | [optional] 
**PartnerActionTokens** | Pointer to [**map[string]SugerPartnerActionToken**](SugerPartnerActionToken.md) | PartnerActionTokens records the one-click partner actions BEYOND registration — confirming Close Won and confirming payment receipt.  It holds only the SHA-256 HASH of each credential, never the credential itself: the opaque token exists solely in the email sent to the partner, and is verified by hashing what the partner presents and comparing. The hash is cleared on use, so the entry that remains is an audit record (who it was issued to, when it expired, when it was consumed) rather than anything that can act. Reading this field grants no ability to perform the action. This is also why the public API schema description must not call these \&quot;credentials\&quot; — see SugerPartnerActionToken.  Present only on on-behalf co-sells: an ordinary partner has a console login and gets a deep link instead, so no unauthenticated mutation credential is ever minted for them.  A map rather than more fields on SugerOnBehalfConfirmation because that struct holds exactly ONE TokenHash, which cannot represent three actions outstanding at once. Keying by action is also what makes the credential action-scoped: a Close Won link cannot confirm a payment, because the dispatcher only applies the action whose hash matched.  Server-owned, like OnBehalfRegistration — see rejectOnBehalfRegistrationEdit. | [optional] 
**PartnerIds** | Pointer to **[]string** | PartnerIds lists the Partnership ids, in this copy&#39;s own organization, of every counterparty partner in the engagement. On a seller&#39;s copy that is one id per participating partner, including partners invited after the co-sell was created; on a partner&#39;s copy it is the single partnership with the seller. Server-owned: values supplied by a client are ignored. | [optional] 
**PartnerTeam** | Pointer to [**[]SugerTeamMember**](SugerTeamMember.md) | PartnerTeam is the people at the partner the co-sell was shared to, who received it first (as on SugerCoSellPartnerInput). On a registration on a partner&#39;s behalf the partnership&#39;s partner champion confirms it, so they come first whatever the request lists. Stored only on the partner&#39;s own copy, where it is also seated as Team. Server-owned after create: an update cannot change it. Empty on co-sells shared before the choice existed. | [optional] 
**PublicRegistration** | Pointer to [**SugerPublicRegistration**](SugerPublicRegistration.md) | PublicRegistration marks an ISV inbound co-sell created from the PUBLIC deal-registration form for a partner that has no Suger org yet (PE-11811, Path B). Its presence routes the ISV&#39;s accept through partner-org provisioning + copy pairing — the partner side does not exist until the ISV accepts. Nil on every ordinary co-sell (the on-behalf path uses OnBehalfRegistration instead). Server-owned: set only by the public-registration create path; a client value is rejected (see rejectPublicRegistrationEdit). | [optional] 
**RecipientMode** | Pointer to [**SugerPartnerRecipientMode**](SugerPartnerRecipientMode.md) |  | [optional] 
**RevenueShareTerms** | Pointer to [**SugerRevenueShareTerms**](SugerRevenueShareTerms.md) | RevenueShareTerms defines how revenue is split between the parties. | [optional] 
**ShowDealValue** | Pointer to **bool** | ShowDealValue controls whether THIS copy&#39;s owner sees the full deal value. Per-partner and Seller-set (create/invite ShowDealValueToPartner, or the Seller&#39;s accept-time choice on reseller-initiated deals), it lives on each reseller (partner) copy like AttributionRole — a sharing control, NOT a commission term, so it exists independently of RevenueShareTerms and survives commissions-disabled deals. Never engagement-synced; server-set only (the generic referral PATCH ignores it). Pointer so nil (\&quot;not set\&quot; — default visible) is distinct from an explicit false (\&quot;hidden\&quot;); nil-or-true means visible. The read-path redaction (RedactHiddenDealValue / RedactHiddenDealValueForReferrals) clears the numeric deal-value fields on a Referrer copy when this is false. | [optional] 
**Stage** | Pointer to **string** | Stage is the deal lifecycle stage. The vocabulary is SugerCosellStage — Title Case with spaces (\&quot;Pending\&quot;, \&quot;Active\&quot;, \&quot;In Discovery\&quot;, \&quot;Proposal Sent\&quot;, \&quot;Negotiating\&quot;, \&quot;On Hold\&quot;, \&quot;Won\&quot;, \&quot;Lost\&quot;), NOT lowercase snake_case. Bulk imports can write anything, so readers must treat an unrecognised value as unknown rather than assume the enum. | [optional] 
**Status** | Pointer to **string** | Status is the per-copy sharing state. The vocabulary is SugerReferralStatus — UPPER_CASE (\&quot;DRAFT\&quot;, \&quot;PENDING_ACCEPTANCE\&quot;, \&quot;ACTIVE\&quot;, \&quot;REJECTED\&quot;, \&quot;CLOSED_WON\&quot;, ...), NOT lowercase. Readers should compare against the typed constants. | [optional] 
**Team** | Pointer to [**[]SugerTeamMember**](SugerTeamMember.md) | Team is this copy&#39;s own org team members. Each copy holds only its own members; a party sees counterpart teams via the engagement view (EngagementPartner.Team). | [optional] 
**TotalAccountArr** | Pointer to **float32** | TotalAccountARR is the customer account&#39;s total annual recurring revenue (PE-13050), from this copy&#39;s own org&#39;s CRM through its Suger co-sell field mapping: prefilled when the co-sell is created from the CRM record, editable by the Seller, and refreshed by the CRM sync when the mapping row is kept in sync. Internal to the copy&#39;s org: a partner copy never carries it and the engagement view never shows it. The CRM people (opportunity owner, account owner, CSM, account manager) are Team members with a CRM role. | [optional] 
**Type** | Pointer to **string** | Type is the opportunity type: \&quot;New Business\&quot;, \&quot;Renewal\&quot;, \&quot;Expansion\&quot;, \&quot;Add On\&quot;. | [optional] 
**UpdatedDateTime** | Pointer to **time.Time** | UpdatedDateTime is when this referral was last updated. | [optional] 

## Methods

### NewSugerOpportunity

`func NewSugerOpportunity() *SugerOpportunity`

NewSugerOpportunity instantiates a new SugerOpportunity object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewSugerOpportunityWithDefaults

`func NewSugerOpportunityWithDefaults() *SugerOpportunity`

NewSugerOpportunityWithDefaults instantiates a new SugerOpportunity object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetAcceptedDateTime

`func (o *SugerOpportunity) GetAcceptedDateTime() time.Time`

GetAcceptedDateTime returns the AcceptedDateTime field if non-nil, zero value otherwise.

### GetAcceptedDateTimeOk

`func (o *SugerOpportunity) GetAcceptedDateTimeOk() (*time.Time, bool)`

GetAcceptedDateTimeOk returns a tuple with the AcceptedDateTime field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAcceptedDateTime

`func (o *SugerOpportunity) SetAcceptedDateTime(v time.Time)`

SetAcceptedDateTime sets AcceptedDateTime field to given value.

### HasAcceptedDateTime

`func (o *SugerOpportunity) HasAcceptedDateTime() bool`

HasAcceptedDateTime returns a boolean if a field has been set.

### GetAttributionChangedAt

`func (o *SugerOpportunity) GetAttributionChangedAt() time.Time`

GetAttributionChangedAt returns the AttributionChangedAt field if non-nil, zero value otherwise.

### GetAttributionChangedAtOk

`func (o *SugerOpportunity) GetAttributionChangedAtOk() (*time.Time, bool)`

GetAttributionChangedAtOk returns a tuple with the AttributionChangedAt field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAttributionChangedAt

`func (o *SugerOpportunity) SetAttributionChangedAt(v time.Time)`

SetAttributionChangedAt sets AttributionChangedAt field to given value.

### HasAttributionChangedAt

`func (o *SugerOpportunity) HasAttributionChangedAt() bool`

HasAttributionChangedAt returns a boolean if a field has been set.

### GetAttributionChangedBy

`func (o *SugerOpportunity) GetAttributionChangedBy() string`

GetAttributionChangedBy returns the AttributionChangedBy field if non-nil, zero value otherwise.

### GetAttributionChangedByOk

`func (o *SugerOpportunity) GetAttributionChangedByOk() (*string, bool)`

GetAttributionChangedByOk returns a tuple with the AttributionChangedBy field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAttributionChangedBy

`func (o *SugerOpportunity) SetAttributionChangedBy(v string)`

SetAttributionChangedBy sets AttributionChangedBy field to given value.

### HasAttributionChangedBy

`func (o *SugerOpportunity) HasAttributionChangedBy() bool`

HasAttributionChangedBy returns a boolean if a field has been set.

### GetAttributionClaimedAt

`func (o *SugerOpportunity) GetAttributionClaimedAt() time.Time`

GetAttributionClaimedAt returns the AttributionClaimedAt field if non-nil, zero value otherwise.

### GetAttributionClaimedAtOk

`func (o *SugerOpportunity) GetAttributionClaimedAtOk() (*time.Time, bool)`

GetAttributionClaimedAtOk returns a tuple with the AttributionClaimedAt field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAttributionClaimedAt

`func (o *SugerOpportunity) SetAttributionClaimedAt(v time.Time)`

SetAttributionClaimedAt sets AttributionClaimedAt field to given value.

### HasAttributionClaimedAt

`func (o *SugerOpportunity) HasAttributionClaimedAt() bool`

HasAttributionClaimedAt returns a boolean if a field has been set.

### GetAttributionConfirmedAt

`func (o *SugerOpportunity) GetAttributionConfirmedAt() time.Time`

GetAttributionConfirmedAt returns the AttributionConfirmedAt field if non-nil, zero value otherwise.

### GetAttributionConfirmedAtOk

`func (o *SugerOpportunity) GetAttributionConfirmedAtOk() (*time.Time, bool)`

GetAttributionConfirmedAtOk returns a tuple with the AttributionConfirmedAt field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAttributionConfirmedAt

`func (o *SugerOpportunity) SetAttributionConfirmedAt(v time.Time)`

SetAttributionConfirmedAt sets AttributionConfirmedAt field to given value.

### HasAttributionConfirmedAt

`func (o *SugerOpportunity) HasAttributionConfirmedAt() bool`

HasAttributionConfirmedAt returns a boolean if a field has been set.

### GetAttributionRole

`func (o *SugerOpportunity) GetAttributionRole() StructsSugerAttributionRole`

GetAttributionRole returns the AttributionRole field if non-nil, zero value otherwise.

### GetAttributionRoleOk

`func (o *SugerOpportunity) GetAttributionRoleOk() (*StructsSugerAttributionRole, bool)`

GetAttributionRoleOk returns a tuple with the AttributionRole field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAttributionRole

`func (o *SugerOpportunity) SetAttributionRole(v StructsSugerAttributionRole)`

SetAttributionRole sets AttributionRole field to given value.

### HasAttributionRole

`func (o *SugerOpportunity) HasAttributionRole() bool`

HasAttributionRole returns a boolean if a field has been set.

### GetClosedErrorNote

`func (o *SugerOpportunity) GetClosedErrorNote() string`

GetClosedErrorNote returns the ClosedErrorNote field if non-nil, zero value otherwise.

### GetClosedErrorNoteOk

`func (o *SugerOpportunity) GetClosedErrorNoteOk() (*string, bool)`

GetClosedErrorNoteOk returns a tuple with the ClosedErrorNote field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetClosedErrorNote

`func (o *SugerOpportunity) SetClosedErrorNote(v string)`

SetClosedErrorNote sets ClosedErrorNote field to given value.

### HasClosedErrorNote

`func (o *SugerOpportunity) HasClosedErrorNote() bool`

HasClosedErrorNote returns a boolean if a field has been set.

### GetClosedErrorReason

`func (o *SugerOpportunity) GetClosedErrorReason() string`

GetClosedErrorReason returns the ClosedErrorReason field if non-nil, zero value otherwise.

### GetClosedErrorReasonOk

`func (o *SugerOpportunity) GetClosedErrorReasonOk() (*string, bool)`

GetClosedErrorReasonOk returns a tuple with the ClosedErrorReason field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetClosedErrorReason

`func (o *SugerOpportunity) SetClosedErrorReason(v string)`

SetClosedErrorReason sets ClosedErrorReason field to given value.

### HasClosedErrorReason

`func (o *SugerOpportunity) HasClosedErrorReason() bool`

HasClosedErrorReason returns a boolean if a field has been set.

### GetClosedLostReason

`func (o *SugerOpportunity) GetClosedLostReason() string`

GetClosedLostReason returns the ClosedLostReason field if non-nil, zero value otherwise.

### GetClosedLostReasonOk

`func (o *SugerOpportunity) GetClosedLostReasonOk() (*string, bool)`

GetClosedLostReasonOk returns a tuple with the ClosedLostReason field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetClosedLostReason

`func (o *SugerOpportunity) SetClosedLostReason(v string)`

SetClosedLostReason sets ClosedLostReason field to given value.

### HasClosedLostReason

`func (o *SugerOpportunity) HasClosedLostReason() bool`

HasClosedLostReason returns a boolean if a field has been set.

### GetCollaborationContext

`func (o *SugerOpportunity) GetCollaborationContext() SugerCollaborationContext`

GetCollaborationContext returns the CollaborationContext field if non-nil, zero value otherwise.

### GetCollaborationContextOk

`func (o *SugerOpportunity) GetCollaborationContextOk() (*SugerCollaborationContext, bool)`

GetCollaborationContextOk returns a tuple with the CollaborationContext field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCollaborationContext

`func (o *SugerOpportunity) SetCollaborationContext(v SugerCollaborationContext)`

SetCollaborationContext sets CollaborationContext field to given value.

### HasCollaborationContext

`func (o *SugerOpportunity) HasCollaborationContext() bool`

HasCollaborationContext returns a boolean if a field has been set.

### GetCommissionLifecycle

`func (o *SugerOpportunity) GetCommissionLifecycle() CommissionLifecycle`

GetCommissionLifecycle returns the CommissionLifecycle field if non-nil, zero value otherwise.

### GetCommissionLifecycleOk

`func (o *SugerOpportunity) GetCommissionLifecycleOk() (*CommissionLifecycle, bool)`

GetCommissionLifecycleOk returns a tuple with the CommissionLifecycle field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCommissionLifecycle

`func (o *SugerOpportunity) SetCommissionLifecycle(v CommissionLifecycle)`

SetCommissionLifecycle sets CommissionLifecycle field to given value.

### HasCommissionLifecycle

`func (o *SugerOpportunity) HasCommissionLifecycle() bool`

HasCommissionLifecycle returns a boolean if a field has been set.

### GetCommissionPreview

`func (o *SugerOpportunity) GetCommissionPreview() SugerCommissionPreview`

GetCommissionPreview returns the CommissionPreview field if non-nil, zero value otherwise.

### GetCommissionPreviewOk

`func (o *SugerOpportunity) GetCommissionPreviewOk() (*SugerCommissionPreview, bool)`

GetCommissionPreviewOk returns a tuple with the CommissionPreview field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCommissionPreview

`func (o *SugerOpportunity) SetCommissionPreview(v SugerCommissionPreview)`

SetCommissionPreview sets CommissionPreview field to given value.

### HasCommissionPreview

`func (o *SugerOpportunity) HasCommissionPreview() bool`

HasCommissionPreview returns a boolean if a field has been set.

### GetCommissionsDisabled

`func (o *SugerOpportunity) GetCommissionsDisabled() bool`

GetCommissionsDisabled returns the CommissionsDisabled field if non-nil, zero value otherwise.

### GetCommissionsDisabledOk

`func (o *SugerOpportunity) GetCommissionsDisabledOk() (*bool, bool)`

GetCommissionsDisabledOk returns a tuple with the CommissionsDisabled field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCommissionsDisabled

`func (o *SugerOpportunity) SetCommissionsDisabled(v bool)`

SetCommissionsDisabled sets CommissionsDisabled field to given value.

### HasCommissionsDisabled

`func (o *SugerOpportunity) HasCommissionsDisabled() bool`

HasCommissionsDisabled returns a boolean if a field has been set.

### GetConversations

`func (o *SugerOpportunity) GetConversations() []SugerCosellConversation`

GetConversations returns the Conversations field if non-nil, zero value otherwise.

### GetConversationsOk

`func (o *SugerOpportunity) GetConversationsOk() (*[]SugerCosellConversation, bool)`

GetConversationsOk returns a tuple with the Conversations field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetConversations

`func (o *SugerOpportunity) SetConversations(v []SugerCosellConversation)`

SetConversations sets Conversations field to given value.

### HasConversations

`func (o *SugerOpportunity) HasConversations() bool`

HasConversations returns a boolean if a field has been set.

### GetCreatedDateTime

`func (o *SugerOpportunity) GetCreatedDateTime() time.Time`

GetCreatedDateTime returns the CreatedDateTime field if non-nil, zero value otherwise.

### GetCreatedDateTimeOk

`func (o *SugerOpportunity) GetCreatedDateTimeOk() (*time.Time, bool)`

GetCreatedDateTimeOk returns a tuple with the CreatedDateTime field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCreatedDateTime

`func (o *SugerOpportunity) SetCreatedDateTime(v time.Time)`

SetCreatedDateTime sets CreatedDateTime field to given value.

### HasCreatedDateTime

`func (o *SugerOpportunity) HasCreatedDateTime() bool`

HasCreatedDateTime returns a boolean if a field has been set.

### GetCustomFields

`func (o *SugerOpportunity) GetCustomFields() map[string]map[string]interface{}`

GetCustomFields returns the CustomFields field if non-nil, zero value otherwise.

### GetCustomFieldsOk

`func (o *SugerOpportunity) GetCustomFieldsOk() (*map[string]map[string]interface{}, bool)`

GetCustomFieldsOk returns a tuple with the CustomFields field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCustomFields

`func (o *SugerOpportunity) SetCustomFields(v map[string]map[string]interface{})`

SetCustomFields sets CustomFields field to given value.

### HasCustomFields

`func (o *SugerOpportunity) HasCustomFields() bool`

HasCustomFields returns a boolean if a field has been set.

### GetCustomerInfo

`func (o *SugerOpportunity) GetCustomerInfo() SugerCustomerInfo`

GetCustomerInfo returns the CustomerInfo field if non-nil, zero value otherwise.

### GetCustomerInfoOk

`func (o *SugerOpportunity) GetCustomerInfoOk() (*SugerCustomerInfo, bool)`

GetCustomerInfoOk returns a tuple with the CustomerInfo field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCustomerInfo

`func (o *SugerOpportunity) SetCustomerInfo(v SugerCustomerInfo)`

SetCustomerInfo sets CustomerInfo field to given value.

### HasCustomerInfo

`func (o *SugerOpportunity) HasCustomerInfo() bool`

HasCustomerInfo returns a boolean if a field has been set.

### GetDealDetails

`func (o *SugerOpportunity) GetDealDetails() SugerDealDetails`

GetDealDetails returns the DealDetails field if non-nil, zero value otherwise.

### GetDealDetailsOk

`func (o *SugerOpportunity) GetDealDetailsOk() (*SugerDealDetails, bool)`

GetDealDetailsOk returns a tuple with the DealDetails field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDealDetails

`func (o *SugerOpportunity) SetDealDetails(v SugerDealDetails)`

SetDealDetails sets DealDetails field to given value.

### HasDealDetails

`func (o *SugerOpportunity) HasDealDetails() bool`

HasDealDetails returns a boolean if a field has been set.

### GetDealRegistrationDraft

`func (o *SugerOpportunity) GetDealRegistrationDraft() SugerDealRegistrationDraft`

GetDealRegistrationDraft returns the DealRegistrationDraft field if non-nil, zero value otherwise.

### GetDealRegistrationDraftOk

`func (o *SugerOpportunity) GetDealRegistrationDraftOk() (*SugerDealRegistrationDraft, bool)`

GetDealRegistrationDraftOk returns a tuple with the DealRegistrationDraft field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDealRegistrationDraft

`func (o *SugerOpportunity) SetDealRegistrationDraft(v SugerDealRegistrationDraft)`

SetDealRegistrationDraft sets DealRegistrationDraft field to given value.

### HasDealRegistrationDraft

`func (o *SugerOpportunity) HasDealRegistrationDraft() bool`

HasDealRegistrationDraft returns a boolean if a field has been set.

### GetDealRole

`func (o *SugerOpportunity) GetDealRole() StructsSugerDealRole`

GetDealRole returns the DealRole field if non-nil, zero value otherwise.

### GetDealRoleOk

`func (o *SugerOpportunity) GetDealRoleOk() (*StructsSugerDealRole, bool)`

GetDealRoleOk returns a tuple with the DealRole field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDealRole

`func (o *SugerOpportunity) SetDealRole(v StructsSugerDealRole)`

SetDealRole sets DealRole field to given value.

### HasDealRole

`func (o *SugerOpportunity) HasDealRole() bool`

HasDealRole returns a boolean if a field has been set.

### GetDeclineReason

`func (o *SugerOpportunity) GetDeclineReason() string`

GetDeclineReason returns the DeclineReason field if non-nil, zero value otherwise.

### GetDeclineReasonOk

`func (o *SugerOpportunity) GetDeclineReasonOk() (*string, bool)`

GetDeclineReasonOk returns a tuple with the DeclineReason field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDeclineReason

`func (o *SugerOpportunity) SetDeclineReason(v string)`

SetDeclineReason sets DeclineReason field to given value.

### HasDeclineReason

`func (o *SugerOpportunity) HasDeclineReason() bool`

HasDeclineReason returns a boolean if a field has been set.

### GetDirection

`func (o *SugerOpportunity) GetDirection() string`

GetDirection returns the Direction field if non-nil, zero value otherwise.

### GetDirectionOk

`func (o *SugerOpportunity) GetDirectionOk() (*string, bool)`

GetDirectionOk returns a tuple with the Direction field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDirection

`func (o *SugerOpportunity) SetDirection(v string)`

SetDirection sets Direction field to given value.

### HasDirection

`func (o *SugerOpportunity) HasDirection() bool`

HasDirection returns a boolean if a field has been set.

### GetEngagementId

`func (o *SugerOpportunity) GetEngagementId() string`

GetEngagementId returns the EngagementId field if non-nil, zero value otherwise.

### GetEngagementIdOk

`func (o *SugerOpportunity) GetEngagementIdOk() (*string, bool)`

GetEngagementIdOk returns a tuple with the EngagementId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetEngagementId

`func (o *SugerOpportunity) SetEngagementId(v string)`

SetEngagementId sets EngagementId field to given value.

### HasEngagementId

`func (o *SugerOpportunity) HasEngagementId() bool`

HasEngagementId returns a boolean if a field has been set.

### GetExpirationDateTime

`func (o *SugerOpportunity) GetExpirationDateTime() time.Time`

GetExpirationDateTime returns the ExpirationDateTime field if non-nil, zero value otherwise.

### GetExpirationDateTimeOk

`func (o *SugerOpportunity) GetExpirationDateTimeOk() (*time.Time, bool)`

GetExpirationDateTimeOk returns a tuple with the ExpirationDateTime field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetExpirationDateTime

`func (o *SugerOpportunity) SetExpirationDateTime(v time.Time)`

SetExpirationDateTime sets ExpirationDateTime field to given value.

### HasExpirationDateTime

`func (o *SugerOpportunity) HasExpirationDateTime() bool`

HasExpirationDateTime returns a boolean if a field has been set.

### GetExternalReferenceId

`func (o *SugerOpportunity) GetExternalReferenceId() string`

GetExternalReferenceId returns the ExternalReferenceId field if non-nil, zero value otherwise.

### GetExternalReferenceIdOk

`func (o *SugerOpportunity) GetExternalReferenceIdOk() (*string, bool)`

GetExternalReferenceIdOk returns a tuple with the ExternalReferenceId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetExternalReferenceId

`func (o *SugerOpportunity) SetExternalReferenceId(v string)`

SetExternalReferenceId sets ExternalReferenceId field to given value.

### HasExternalReferenceId

`func (o *SugerOpportunity) HasExternalReferenceId() bool`

HasExternalReferenceId returns a boolean if a field has been set.

### GetMatchedBuyerId

`func (o *SugerOpportunity) GetMatchedBuyerId() string`

GetMatchedBuyerId returns the MatchedBuyerId field if non-nil, zero value otherwise.

### GetMatchedBuyerIdOk

`func (o *SugerOpportunity) GetMatchedBuyerIdOk() (*string, bool)`

GetMatchedBuyerIdOk returns a tuple with the MatchedBuyerId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMatchedBuyerId

`func (o *SugerOpportunity) SetMatchedBuyerId(v string)`

SetMatchedBuyerId sets MatchedBuyerId field to given value.

### HasMatchedBuyerId

`func (o *SugerOpportunity) HasMatchedBuyerId() bool`

HasMatchedBuyerId returns a boolean if a field has been set.

### GetNewConversations

`func (o *SugerOpportunity) GetNewConversations() []SugerCosellConversation`

GetNewConversations returns the NewConversations field if non-nil, zero value otherwise.

### GetNewConversationsOk

`func (o *SugerOpportunity) GetNewConversationsOk() (*[]SugerCosellConversation, bool)`

GetNewConversationsOk returns a tuple with the NewConversations field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetNewConversations

`func (o *SugerOpportunity) SetNewConversations(v []SugerCosellConversation)`

SetNewConversations sets NewConversations field to given value.

### HasNewConversations

`func (o *SugerOpportunity) HasNewConversations() bool`

HasNewConversations returns a boolean if a field has been set.

### GetNextSteps

`func (o *SugerOpportunity) GetNextSteps() string`

GetNextSteps returns the NextSteps field if non-nil, zero value otherwise.

### GetNextStepsOk

`func (o *SugerOpportunity) GetNextStepsOk() (*string, bool)`

GetNextStepsOk returns a tuple with the NextSteps field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetNextSteps

`func (o *SugerOpportunity) SetNextSteps(v string)`

SetNextSteps sets NextSteps field to given value.

### HasNextSteps

`func (o *SugerOpportunity) HasNextSteps() bool`

HasNextSteps returns a boolean if a field has been set.

### GetOnBehalfRegistration

`func (o *SugerOpportunity) GetOnBehalfRegistration() SugerOnBehalfRegistration`

GetOnBehalfRegistration returns the OnBehalfRegistration field if non-nil, zero value otherwise.

### GetOnBehalfRegistrationOk

`func (o *SugerOpportunity) GetOnBehalfRegistrationOk() (*SugerOnBehalfRegistration, bool)`

GetOnBehalfRegistrationOk returns a tuple with the OnBehalfRegistration field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetOnBehalfRegistration

`func (o *SugerOpportunity) SetOnBehalfRegistration(v SugerOnBehalfRegistration)`

SetOnBehalfRegistration sets OnBehalfRegistration field to given value.

### HasOnBehalfRegistration

`func (o *SugerOpportunity) HasOnBehalfRegistration() bool`

HasOnBehalfRegistration returns a boolean if a field has been set.

### GetPartnerActionGrants

`func (o *SugerOpportunity) GetPartnerActionGrants() map[string][]SugerPartnerActionToken`

GetPartnerActionGrants returns the PartnerActionGrants field if non-nil, zero value otherwise.

### GetPartnerActionGrantsOk

`func (o *SugerOpportunity) GetPartnerActionGrantsOk() (*map[string][]SugerPartnerActionToken, bool)`

GetPartnerActionGrantsOk returns a tuple with the PartnerActionGrants field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPartnerActionGrants

`func (o *SugerOpportunity) SetPartnerActionGrants(v map[string][]SugerPartnerActionToken)`

SetPartnerActionGrants sets PartnerActionGrants field to given value.

### HasPartnerActionGrants

`func (o *SugerOpportunity) HasPartnerActionGrants() bool`

HasPartnerActionGrants returns a boolean if a field has been set.

### GetPartnerActionTokens

`func (o *SugerOpportunity) GetPartnerActionTokens() map[string]SugerPartnerActionToken`

GetPartnerActionTokens returns the PartnerActionTokens field if non-nil, zero value otherwise.

### GetPartnerActionTokensOk

`func (o *SugerOpportunity) GetPartnerActionTokensOk() (*map[string]SugerPartnerActionToken, bool)`

GetPartnerActionTokensOk returns a tuple with the PartnerActionTokens field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPartnerActionTokens

`func (o *SugerOpportunity) SetPartnerActionTokens(v map[string]SugerPartnerActionToken)`

SetPartnerActionTokens sets PartnerActionTokens field to given value.

### HasPartnerActionTokens

`func (o *SugerOpportunity) HasPartnerActionTokens() bool`

HasPartnerActionTokens returns a boolean if a field has been set.

### GetPartnerIds

`func (o *SugerOpportunity) GetPartnerIds() []string`

GetPartnerIds returns the PartnerIds field if non-nil, zero value otherwise.

### GetPartnerIdsOk

`func (o *SugerOpportunity) GetPartnerIdsOk() (*[]string, bool)`

GetPartnerIdsOk returns a tuple with the PartnerIds field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPartnerIds

`func (o *SugerOpportunity) SetPartnerIds(v []string)`

SetPartnerIds sets PartnerIds field to given value.

### HasPartnerIds

`func (o *SugerOpportunity) HasPartnerIds() bool`

HasPartnerIds returns a boolean if a field has been set.

### GetPartnerTeam

`func (o *SugerOpportunity) GetPartnerTeam() []SugerTeamMember`

GetPartnerTeam returns the PartnerTeam field if non-nil, zero value otherwise.

### GetPartnerTeamOk

`func (o *SugerOpportunity) GetPartnerTeamOk() (*[]SugerTeamMember, bool)`

GetPartnerTeamOk returns a tuple with the PartnerTeam field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPartnerTeam

`func (o *SugerOpportunity) SetPartnerTeam(v []SugerTeamMember)`

SetPartnerTeam sets PartnerTeam field to given value.

### HasPartnerTeam

`func (o *SugerOpportunity) HasPartnerTeam() bool`

HasPartnerTeam returns a boolean if a field has been set.

### GetPublicRegistration

`func (o *SugerOpportunity) GetPublicRegistration() SugerPublicRegistration`

GetPublicRegistration returns the PublicRegistration field if non-nil, zero value otherwise.

### GetPublicRegistrationOk

`func (o *SugerOpportunity) GetPublicRegistrationOk() (*SugerPublicRegistration, bool)`

GetPublicRegistrationOk returns a tuple with the PublicRegistration field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPublicRegistration

`func (o *SugerOpportunity) SetPublicRegistration(v SugerPublicRegistration)`

SetPublicRegistration sets PublicRegistration field to given value.

### HasPublicRegistration

`func (o *SugerOpportunity) HasPublicRegistration() bool`

HasPublicRegistration returns a boolean if a field has been set.

### GetRecipientMode

`func (o *SugerOpportunity) GetRecipientMode() SugerPartnerRecipientMode`

GetRecipientMode returns the RecipientMode field if non-nil, zero value otherwise.

### GetRecipientModeOk

`func (o *SugerOpportunity) GetRecipientModeOk() (*SugerPartnerRecipientMode, bool)`

GetRecipientModeOk returns a tuple with the RecipientMode field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRecipientMode

`func (o *SugerOpportunity) SetRecipientMode(v SugerPartnerRecipientMode)`

SetRecipientMode sets RecipientMode field to given value.

### HasRecipientMode

`func (o *SugerOpportunity) HasRecipientMode() bool`

HasRecipientMode returns a boolean if a field has been set.

### GetRevenueShareTerms

`func (o *SugerOpportunity) GetRevenueShareTerms() SugerRevenueShareTerms`

GetRevenueShareTerms returns the RevenueShareTerms field if non-nil, zero value otherwise.

### GetRevenueShareTermsOk

`func (o *SugerOpportunity) GetRevenueShareTermsOk() (*SugerRevenueShareTerms, bool)`

GetRevenueShareTermsOk returns a tuple with the RevenueShareTerms field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRevenueShareTerms

`func (o *SugerOpportunity) SetRevenueShareTerms(v SugerRevenueShareTerms)`

SetRevenueShareTerms sets RevenueShareTerms field to given value.

### HasRevenueShareTerms

`func (o *SugerOpportunity) HasRevenueShareTerms() bool`

HasRevenueShareTerms returns a boolean if a field has been set.

### GetShowDealValue

`func (o *SugerOpportunity) GetShowDealValue() bool`

GetShowDealValue returns the ShowDealValue field if non-nil, zero value otherwise.

### GetShowDealValueOk

`func (o *SugerOpportunity) GetShowDealValueOk() (*bool, bool)`

GetShowDealValueOk returns a tuple with the ShowDealValue field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetShowDealValue

`func (o *SugerOpportunity) SetShowDealValue(v bool)`

SetShowDealValue sets ShowDealValue field to given value.

### HasShowDealValue

`func (o *SugerOpportunity) HasShowDealValue() bool`

HasShowDealValue returns a boolean if a field has been set.

### GetStage

`func (o *SugerOpportunity) GetStage() string`

GetStage returns the Stage field if non-nil, zero value otherwise.

### GetStageOk

`func (o *SugerOpportunity) GetStageOk() (*string, bool)`

GetStageOk returns a tuple with the Stage field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetStage

`func (o *SugerOpportunity) SetStage(v string)`

SetStage sets Stage field to given value.

### HasStage

`func (o *SugerOpportunity) HasStage() bool`

HasStage returns a boolean if a field has been set.

### GetStatus

`func (o *SugerOpportunity) GetStatus() string`

GetStatus returns the Status field if non-nil, zero value otherwise.

### GetStatusOk

`func (o *SugerOpportunity) GetStatusOk() (*string, bool)`

GetStatusOk returns a tuple with the Status field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetStatus

`func (o *SugerOpportunity) SetStatus(v string)`

SetStatus sets Status field to given value.

### HasStatus

`func (o *SugerOpportunity) HasStatus() bool`

HasStatus returns a boolean if a field has been set.

### GetTeam

`func (o *SugerOpportunity) GetTeam() []SugerTeamMember`

GetTeam returns the Team field if non-nil, zero value otherwise.

### GetTeamOk

`func (o *SugerOpportunity) GetTeamOk() (*[]SugerTeamMember, bool)`

GetTeamOk returns a tuple with the Team field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTeam

`func (o *SugerOpportunity) SetTeam(v []SugerTeamMember)`

SetTeam sets Team field to given value.

### HasTeam

`func (o *SugerOpportunity) HasTeam() bool`

HasTeam returns a boolean if a field has been set.

### GetTotalAccountArr

`func (o *SugerOpportunity) GetTotalAccountArr() float32`

GetTotalAccountArr returns the TotalAccountArr field if non-nil, zero value otherwise.

### GetTotalAccountArrOk

`func (o *SugerOpportunity) GetTotalAccountArrOk() (*float32, bool)`

GetTotalAccountArrOk returns a tuple with the TotalAccountArr field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTotalAccountArr

`func (o *SugerOpportunity) SetTotalAccountArr(v float32)`

SetTotalAccountArr sets TotalAccountArr field to given value.

### HasTotalAccountArr

`func (o *SugerOpportunity) HasTotalAccountArr() bool`

HasTotalAccountArr returns a boolean if a field has been set.

### GetType

`func (o *SugerOpportunity) GetType() string`

GetType returns the Type field if non-nil, zero value otherwise.

### GetTypeOk

`func (o *SugerOpportunity) GetTypeOk() (*string, bool)`

GetTypeOk returns a tuple with the Type field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetType

`func (o *SugerOpportunity) SetType(v string)`

SetType sets Type field to given value.

### HasType

`func (o *SugerOpportunity) HasType() bool`

HasType returns a boolean if a field has been set.

### GetUpdatedDateTime

`func (o *SugerOpportunity) GetUpdatedDateTime() time.Time`

GetUpdatedDateTime returns the UpdatedDateTime field if non-nil, zero value otherwise.

### GetUpdatedDateTimeOk

`func (o *SugerOpportunity) GetUpdatedDateTimeOk() (*time.Time, bool)`

GetUpdatedDateTimeOk returns a tuple with the UpdatedDateTime field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetUpdatedDateTime

`func (o *SugerOpportunity) SetUpdatedDateTime(v time.Time)`

SetUpdatedDateTime sets UpdatedDateTime field to given value.

### HasUpdatedDateTime

`func (o *SugerOpportunity) HasUpdatedDateTime() bool`

HasUpdatedDateTime returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


