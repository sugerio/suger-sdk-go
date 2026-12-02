# ReferralMetaInfo

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**ArchivedAt** | Pointer to **time.Time** | ArchivedAt is the time when the referral was deleted. It is set to indicate that the referral has been archived; otherwise, the referral is considered active. | [optional] 
**AutoAcceptedAt** | Pointer to **time.Time** | AutoAcceptedAt is when Suger&#39;s AWS/Azure auto-accept sent the accept for this inbound referral: ACE took the accept and it was saved (AWS; AWS completes it asynchronously), or the outbound sync carrying it to Microsoft started (Azure). It records that the accept was sent, not that the partner has confirmed it. Written only by the auto-accept path, never from a request body; the first accept wins and nothing clears it on purpose. Nil means the referral was not auto-accepted — with one known gap: other metaInfo writers save the whole struct they read, so one that read the row just before this was written and saves just after drops it. | [optional] 
**AutoConnectedManagedAccount** | Pointer to **bool** | AutoConnectedManagedAccount is true when Suger&#39;s Auto Share auto-picked the Microsoft Managed Account for this referral&#39;s customer (vs CRM-mapped or user-selected). Azure-only. Set at submission time and never cleared. | [optional] 
**AwsInvitePartnerRequests** | Pointer to [**[]SendEngagementInvitationRequest**](SendEngagementInvitationRequest.md) | AwsInvitePartnerRequests stores the list of partners to invite when creating this referral. Each entry is passed to SendEngagementInvitation() after engagement creation completes. This field is never cleared — it serves as a permanent record of invitation intent and allows retry via the standalone SendEngagementInvitation endpoint. Max 9 partners per opportunity (AWS API limit). | [optional] 
**AwsScoreSyncedAt** | Pointer to **time.Time** | AwsScoreSyncedAt is when inbound sync last saw AWS&#39;s quality score change. | [optional] 
**AzureDealRegIsEligible** | Pointer to **bool** | AzureDealRegIsEligible indicates whether the referral is eligible for Azure deal registration. This is pre-computed by a daily cron workflow and cached here. | [optional] 
**CreatedByEmail** | Pointer to **string** | The email address of the user who created the referral. This field is immutable after creation. Especially useful for referrals created from Salesforce/HubSpot integrations where the creator may not have a Suger account yet. | [optional] 
**CreatedByOauthAppName** | Pointer to **string** | The display name of the org OAuth app that created the referral, when one did. This field is immutable after creation. | [optional] 
**CreatedByOauthClientId** | Pointer to **string** | The client ID of the org OAuth app that created the referral, when one did (an API or MCP client). CreatedByEmail is then the person who created that app, who is responsible for what it does. This field is immutable after creation. | [optional] 
**CreatedBySource** | Pointer to [**CreatedBySource**](CreatedBySource.md) | The source system that created the referral (CONSOLE, SALESFORCE, HUBSPOT, API). This field is immutable after creation, auto-detected from the authentication context. | [optional] 
**CreationFailureMessage** | Pointer to **string** |  | [optional] 
**CreationStatus** | Pointer to **string** |  | [optional] 
**CrmContactSyncFailures** | Pointer to [**[]CrmContactSyncFailure**](CrmContactSyncFailure.md) | CrmContactSyncFailures lists the AWS or Azure contacts that the co-sell contact sync could not add to the org&#39;s CRM, one entry per contact and CRM. The contact sync rewrites its CRM&#39;s entries on every run, so a contact that a later run adds drops out. A pointer, so that an empty list is still written (and clears the key through the &#x60;||&#x60; merge); nil means \&quot;no update\&quot;. | [optional] 
**CrmOpportunityId** | Pointer to **string** |  | [optional] 
**CrmPartner** | Pointer to **string** |  | [optional] 
**HubspotDealId** | Pointer to **string** |  | [optional] 
**IsTesting** | Pointer to **bool** | IsTesting is a flag to indicate if the referral is for testing purpose. E.g., customer doing a POC without a real ACE connection. | [optional] 
**LastSyncMessage** | Pointer to **string** |  | [optional] 
**LastSyncStatus** | Pointer to **string** |  | [optional] 
**LastSyncTime** | Pointer to **time.Time** |  | [optional] 
**PartnerOps** | Pointer to [**CosellAgentReferralState**](CosellAgentReferralState.md) | PartnerOps is the Co-sell Agent&#39;s state for this referral: the proposal waiting for a person, the outcome to show, and what was done. Written only through MergeCosellReferralPartnerOps, which patches this key alone. | [optional] 
**PartnerOpsRuns** | Pointer to [**[]CosellAgentRun**](CosellAgentRun.md) | PartnerOpsRuns is the Co-sell Agent&#39;s last CosellAgentRunsKept attempts on this referral, oldest first. Written only through UpdateCosellAgentHistory, together with PartnerOps. | [optional] 
**PreCheckCrossCloudConflict** | Pointer to [**PreCheckCrossCloudConflictInfo**](PreCheckCrossCloudConflictInfo.md) | PreCheckCrossCloudConflict is set when the cross-cloud conflict pre-check skipped a stage transition on this referral because an accepted offer for the same deal already exists in another cloud marketplace. Never cleared automatically — the team reviews and acts on the referral manually. | [optional] 
**PredictedQualityScore** | Pointer to [**StructsPredictedQualityScoreSnapshot**](StructsPredictedQualityScoreSnapshot.md) | PredictedQualityScore is the predicted AWS opportunity quality score snapshot (PE-11127), computed by a daily cron workflow (PE-11716) once AWS has assigned its own score, so the two can be compared. | [optional] 
**SalesforceReferralId** | Pointer to **string** |  | [optional] 
**SyncDisabled** | Pointer to **bool** |  | [optional] 
**UpdateFailureMessage** | Pointer to **string** |  | [optional] 
**UpdateStatus** | Pointer to **string** |  | [optional] 

## Methods

### NewReferralMetaInfo

`func NewReferralMetaInfo() *ReferralMetaInfo`

NewReferralMetaInfo instantiates a new ReferralMetaInfo object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewReferralMetaInfoWithDefaults

`func NewReferralMetaInfoWithDefaults() *ReferralMetaInfo`

NewReferralMetaInfoWithDefaults instantiates a new ReferralMetaInfo object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetArchivedAt

`func (o *ReferralMetaInfo) GetArchivedAt() time.Time`

GetArchivedAt returns the ArchivedAt field if non-nil, zero value otherwise.

### GetArchivedAtOk

`func (o *ReferralMetaInfo) GetArchivedAtOk() (*time.Time, bool)`

GetArchivedAtOk returns a tuple with the ArchivedAt field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetArchivedAt

`func (o *ReferralMetaInfo) SetArchivedAt(v time.Time)`

SetArchivedAt sets ArchivedAt field to given value.

### HasArchivedAt

`func (o *ReferralMetaInfo) HasArchivedAt() bool`

HasArchivedAt returns a boolean if a field has been set.

### GetAutoAcceptedAt

`func (o *ReferralMetaInfo) GetAutoAcceptedAt() time.Time`

GetAutoAcceptedAt returns the AutoAcceptedAt field if non-nil, zero value otherwise.

### GetAutoAcceptedAtOk

`func (o *ReferralMetaInfo) GetAutoAcceptedAtOk() (*time.Time, bool)`

GetAutoAcceptedAtOk returns a tuple with the AutoAcceptedAt field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAutoAcceptedAt

`func (o *ReferralMetaInfo) SetAutoAcceptedAt(v time.Time)`

SetAutoAcceptedAt sets AutoAcceptedAt field to given value.

### HasAutoAcceptedAt

`func (o *ReferralMetaInfo) HasAutoAcceptedAt() bool`

HasAutoAcceptedAt returns a boolean if a field has been set.

### GetAutoConnectedManagedAccount

`func (o *ReferralMetaInfo) GetAutoConnectedManagedAccount() bool`

GetAutoConnectedManagedAccount returns the AutoConnectedManagedAccount field if non-nil, zero value otherwise.

### GetAutoConnectedManagedAccountOk

`func (o *ReferralMetaInfo) GetAutoConnectedManagedAccountOk() (*bool, bool)`

GetAutoConnectedManagedAccountOk returns a tuple with the AutoConnectedManagedAccount field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAutoConnectedManagedAccount

`func (o *ReferralMetaInfo) SetAutoConnectedManagedAccount(v bool)`

SetAutoConnectedManagedAccount sets AutoConnectedManagedAccount field to given value.

### HasAutoConnectedManagedAccount

`func (o *ReferralMetaInfo) HasAutoConnectedManagedAccount() bool`

HasAutoConnectedManagedAccount returns a boolean if a field has been set.

### GetAwsInvitePartnerRequests

`func (o *ReferralMetaInfo) GetAwsInvitePartnerRequests() []SendEngagementInvitationRequest`

GetAwsInvitePartnerRequests returns the AwsInvitePartnerRequests field if non-nil, zero value otherwise.

### GetAwsInvitePartnerRequestsOk

`func (o *ReferralMetaInfo) GetAwsInvitePartnerRequestsOk() (*[]SendEngagementInvitationRequest, bool)`

GetAwsInvitePartnerRequestsOk returns a tuple with the AwsInvitePartnerRequests field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAwsInvitePartnerRequests

`func (o *ReferralMetaInfo) SetAwsInvitePartnerRequests(v []SendEngagementInvitationRequest)`

SetAwsInvitePartnerRequests sets AwsInvitePartnerRequests field to given value.

### HasAwsInvitePartnerRequests

`func (o *ReferralMetaInfo) HasAwsInvitePartnerRequests() bool`

HasAwsInvitePartnerRequests returns a boolean if a field has been set.

### GetAwsScoreSyncedAt

`func (o *ReferralMetaInfo) GetAwsScoreSyncedAt() time.Time`

GetAwsScoreSyncedAt returns the AwsScoreSyncedAt field if non-nil, zero value otherwise.

### GetAwsScoreSyncedAtOk

`func (o *ReferralMetaInfo) GetAwsScoreSyncedAtOk() (*time.Time, bool)`

GetAwsScoreSyncedAtOk returns a tuple with the AwsScoreSyncedAt field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAwsScoreSyncedAt

`func (o *ReferralMetaInfo) SetAwsScoreSyncedAt(v time.Time)`

SetAwsScoreSyncedAt sets AwsScoreSyncedAt field to given value.

### HasAwsScoreSyncedAt

`func (o *ReferralMetaInfo) HasAwsScoreSyncedAt() bool`

HasAwsScoreSyncedAt returns a boolean if a field has been set.

### GetAzureDealRegIsEligible

`func (o *ReferralMetaInfo) GetAzureDealRegIsEligible() bool`

GetAzureDealRegIsEligible returns the AzureDealRegIsEligible field if non-nil, zero value otherwise.

### GetAzureDealRegIsEligibleOk

`func (o *ReferralMetaInfo) GetAzureDealRegIsEligibleOk() (*bool, bool)`

GetAzureDealRegIsEligibleOk returns a tuple with the AzureDealRegIsEligible field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAzureDealRegIsEligible

`func (o *ReferralMetaInfo) SetAzureDealRegIsEligible(v bool)`

SetAzureDealRegIsEligible sets AzureDealRegIsEligible field to given value.

### HasAzureDealRegIsEligible

`func (o *ReferralMetaInfo) HasAzureDealRegIsEligible() bool`

HasAzureDealRegIsEligible returns a boolean if a field has been set.

### GetCreatedByEmail

`func (o *ReferralMetaInfo) GetCreatedByEmail() string`

GetCreatedByEmail returns the CreatedByEmail field if non-nil, zero value otherwise.

### GetCreatedByEmailOk

`func (o *ReferralMetaInfo) GetCreatedByEmailOk() (*string, bool)`

GetCreatedByEmailOk returns a tuple with the CreatedByEmail field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCreatedByEmail

`func (o *ReferralMetaInfo) SetCreatedByEmail(v string)`

SetCreatedByEmail sets CreatedByEmail field to given value.

### HasCreatedByEmail

`func (o *ReferralMetaInfo) HasCreatedByEmail() bool`

HasCreatedByEmail returns a boolean if a field has been set.

### GetCreatedByOauthAppName

`func (o *ReferralMetaInfo) GetCreatedByOauthAppName() string`

GetCreatedByOauthAppName returns the CreatedByOauthAppName field if non-nil, zero value otherwise.

### GetCreatedByOauthAppNameOk

`func (o *ReferralMetaInfo) GetCreatedByOauthAppNameOk() (*string, bool)`

GetCreatedByOauthAppNameOk returns a tuple with the CreatedByOauthAppName field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCreatedByOauthAppName

`func (o *ReferralMetaInfo) SetCreatedByOauthAppName(v string)`

SetCreatedByOauthAppName sets CreatedByOauthAppName field to given value.

### HasCreatedByOauthAppName

`func (o *ReferralMetaInfo) HasCreatedByOauthAppName() bool`

HasCreatedByOauthAppName returns a boolean if a field has been set.

### GetCreatedByOauthClientId

`func (o *ReferralMetaInfo) GetCreatedByOauthClientId() string`

GetCreatedByOauthClientId returns the CreatedByOauthClientId field if non-nil, zero value otherwise.

### GetCreatedByOauthClientIdOk

`func (o *ReferralMetaInfo) GetCreatedByOauthClientIdOk() (*string, bool)`

GetCreatedByOauthClientIdOk returns a tuple with the CreatedByOauthClientId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCreatedByOauthClientId

`func (o *ReferralMetaInfo) SetCreatedByOauthClientId(v string)`

SetCreatedByOauthClientId sets CreatedByOauthClientId field to given value.

### HasCreatedByOauthClientId

`func (o *ReferralMetaInfo) HasCreatedByOauthClientId() bool`

HasCreatedByOauthClientId returns a boolean if a field has been set.

### GetCreatedBySource

`func (o *ReferralMetaInfo) GetCreatedBySource() CreatedBySource`

GetCreatedBySource returns the CreatedBySource field if non-nil, zero value otherwise.

### GetCreatedBySourceOk

`func (o *ReferralMetaInfo) GetCreatedBySourceOk() (*CreatedBySource, bool)`

GetCreatedBySourceOk returns a tuple with the CreatedBySource field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCreatedBySource

`func (o *ReferralMetaInfo) SetCreatedBySource(v CreatedBySource)`

SetCreatedBySource sets CreatedBySource field to given value.

### HasCreatedBySource

`func (o *ReferralMetaInfo) HasCreatedBySource() bool`

HasCreatedBySource returns a boolean if a field has been set.

### GetCreationFailureMessage

`func (o *ReferralMetaInfo) GetCreationFailureMessage() string`

GetCreationFailureMessage returns the CreationFailureMessage field if non-nil, zero value otherwise.

### GetCreationFailureMessageOk

`func (o *ReferralMetaInfo) GetCreationFailureMessageOk() (*string, bool)`

GetCreationFailureMessageOk returns a tuple with the CreationFailureMessage field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCreationFailureMessage

`func (o *ReferralMetaInfo) SetCreationFailureMessage(v string)`

SetCreationFailureMessage sets CreationFailureMessage field to given value.

### HasCreationFailureMessage

`func (o *ReferralMetaInfo) HasCreationFailureMessage() bool`

HasCreationFailureMessage returns a boolean if a field has been set.

### GetCreationStatus

`func (o *ReferralMetaInfo) GetCreationStatus() string`

GetCreationStatus returns the CreationStatus field if non-nil, zero value otherwise.

### GetCreationStatusOk

`func (o *ReferralMetaInfo) GetCreationStatusOk() (*string, bool)`

GetCreationStatusOk returns a tuple with the CreationStatus field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCreationStatus

`func (o *ReferralMetaInfo) SetCreationStatus(v string)`

SetCreationStatus sets CreationStatus field to given value.

### HasCreationStatus

`func (o *ReferralMetaInfo) HasCreationStatus() bool`

HasCreationStatus returns a boolean if a field has been set.

### GetCrmContactSyncFailures

`func (o *ReferralMetaInfo) GetCrmContactSyncFailures() []CrmContactSyncFailure`

GetCrmContactSyncFailures returns the CrmContactSyncFailures field if non-nil, zero value otherwise.

### GetCrmContactSyncFailuresOk

`func (o *ReferralMetaInfo) GetCrmContactSyncFailuresOk() (*[]CrmContactSyncFailure, bool)`

GetCrmContactSyncFailuresOk returns a tuple with the CrmContactSyncFailures field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCrmContactSyncFailures

`func (o *ReferralMetaInfo) SetCrmContactSyncFailures(v []CrmContactSyncFailure)`

SetCrmContactSyncFailures sets CrmContactSyncFailures field to given value.

### HasCrmContactSyncFailures

`func (o *ReferralMetaInfo) HasCrmContactSyncFailures() bool`

HasCrmContactSyncFailures returns a boolean if a field has been set.

### GetCrmOpportunityId

`func (o *ReferralMetaInfo) GetCrmOpportunityId() string`

GetCrmOpportunityId returns the CrmOpportunityId field if non-nil, zero value otherwise.

### GetCrmOpportunityIdOk

`func (o *ReferralMetaInfo) GetCrmOpportunityIdOk() (*string, bool)`

GetCrmOpportunityIdOk returns a tuple with the CrmOpportunityId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCrmOpportunityId

`func (o *ReferralMetaInfo) SetCrmOpportunityId(v string)`

SetCrmOpportunityId sets CrmOpportunityId field to given value.

### HasCrmOpportunityId

`func (o *ReferralMetaInfo) HasCrmOpportunityId() bool`

HasCrmOpportunityId returns a boolean if a field has been set.

### GetCrmPartner

`func (o *ReferralMetaInfo) GetCrmPartner() string`

GetCrmPartner returns the CrmPartner field if non-nil, zero value otherwise.

### GetCrmPartnerOk

`func (o *ReferralMetaInfo) GetCrmPartnerOk() (*string, bool)`

GetCrmPartnerOk returns a tuple with the CrmPartner field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCrmPartner

`func (o *ReferralMetaInfo) SetCrmPartner(v string)`

SetCrmPartner sets CrmPartner field to given value.

### HasCrmPartner

`func (o *ReferralMetaInfo) HasCrmPartner() bool`

HasCrmPartner returns a boolean if a field has been set.

### GetHubspotDealId

`func (o *ReferralMetaInfo) GetHubspotDealId() string`

GetHubspotDealId returns the HubspotDealId field if non-nil, zero value otherwise.

### GetHubspotDealIdOk

`func (o *ReferralMetaInfo) GetHubspotDealIdOk() (*string, bool)`

GetHubspotDealIdOk returns a tuple with the HubspotDealId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetHubspotDealId

`func (o *ReferralMetaInfo) SetHubspotDealId(v string)`

SetHubspotDealId sets HubspotDealId field to given value.

### HasHubspotDealId

`func (o *ReferralMetaInfo) HasHubspotDealId() bool`

HasHubspotDealId returns a boolean if a field has been set.

### GetIsTesting

`func (o *ReferralMetaInfo) GetIsTesting() bool`

GetIsTesting returns the IsTesting field if non-nil, zero value otherwise.

### GetIsTestingOk

`func (o *ReferralMetaInfo) GetIsTestingOk() (*bool, bool)`

GetIsTestingOk returns a tuple with the IsTesting field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetIsTesting

`func (o *ReferralMetaInfo) SetIsTesting(v bool)`

SetIsTesting sets IsTesting field to given value.

### HasIsTesting

`func (o *ReferralMetaInfo) HasIsTesting() bool`

HasIsTesting returns a boolean if a field has been set.

### GetLastSyncMessage

`func (o *ReferralMetaInfo) GetLastSyncMessage() string`

GetLastSyncMessage returns the LastSyncMessage field if non-nil, zero value otherwise.

### GetLastSyncMessageOk

`func (o *ReferralMetaInfo) GetLastSyncMessageOk() (*string, bool)`

GetLastSyncMessageOk returns a tuple with the LastSyncMessage field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLastSyncMessage

`func (o *ReferralMetaInfo) SetLastSyncMessage(v string)`

SetLastSyncMessage sets LastSyncMessage field to given value.

### HasLastSyncMessage

`func (o *ReferralMetaInfo) HasLastSyncMessage() bool`

HasLastSyncMessage returns a boolean if a field has been set.

### GetLastSyncStatus

`func (o *ReferralMetaInfo) GetLastSyncStatus() string`

GetLastSyncStatus returns the LastSyncStatus field if non-nil, zero value otherwise.

### GetLastSyncStatusOk

`func (o *ReferralMetaInfo) GetLastSyncStatusOk() (*string, bool)`

GetLastSyncStatusOk returns a tuple with the LastSyncStatus field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLastSyncStatus

`func (o *ReferralMetaInfo) SetLastSyncStatus(v string)`

SetLastSyncStatus sets LastSyncStatus field to given value.

### HasLastSyncStatus

`func (o *ReferralMetaInfo) HasLastSyncStatus() bool`

HasLastSyncStatus returns a boolean if a field has been set.

### GetLastSyncTime

`func (o *ReferralMetaInfo) GetLastSyncTime() time.Time`

GetLastSyncTime returns the LastSyncTime field if non-nil, zero value otherwise.

### GetLastSyncTimeOk

`func (o *ReferralMetaInfo) GetLastSyncTimeOk() (*time.Time, bool)`

GetLastSyncTimeOk returns a tuple with the LastSyncTime field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLastSyncTime

`func (o *ReferralMetaInfo) SetLastSyncTime(v time.Time)`

SetLastSyncTime sets LastSyncTime field to given value.

### HasLastSyncTime

`func (o *ReferralMetaInfo) HasLastSyncTime() bool`

HasLastSyncTime returns a boolean if a field has been set.

### GetPartnerOps

`func (o *ReferralMetaInfo) GetPartnerOps() CosellAgentReferralState`

GetPartnerOps returns the PartnerOps field if non-nil, zero value otherwise.

### GetPartnerOpsOk

`func (o *ReferralMetaInfo) GetPartnerOpsOk() (*CosellAgentReferralState, bool)`

GetPartnerOpsOk returns a tuple with the PartnerOps field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPartnerOps

`func (o *ReferralMetaInfo) SetPartnerOps(v CosellAgentReferralState)`

SetPartnerOps sets PartnerOps field to given value.

### HasPartnerOps

`func (o *ReferralMetaInfo) HasPartnerOps() bool`

HasPartnerOps returns a boolean if a field has been set.

### GetPartnerOpsRuns

`func (o *ReferralMetaInfo) GetPartnerOpsRuns() []CosellAgentRun`

GetPartnerOpsRuns returns the PartnerOpsRuns field if non-nil, zero value otherwise.

### GetPartnerOpsRunsOk

`func (o *ReferralMetaInfo) GetPartnerOpsRunsOk() (*[]CosellAgentRun, bool)`

GetPartnerOpsRunsOk returns a tuple with the PartnerOpsRuns field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPartnerOpsRuns

`func (o *ReferralMetaInfo) SetPartnerOpsRuns(v []CosellAgentRun)`

SetPartnerOpsRuns sets PartnerOpsRuns field to given value.

### HasPartnerOpsRuns

`func (o *ReferralMetaInfo) HasPartnerOpsRuns() bool`

HasPartnerOpsRuns returns a boolean if a field has been set.

### GetPreCheckCrossCloudConflict

`func (o *ReferralMetaInfo) GetPreCheckCrossCloudConflict() PreCheckCrossCloudConflictInfo`

GetPreCheckCrossCloudConflict returns the PreCheckCrossCloudConflict field if non-nil, zero value otherwise.

### GetPreCheckCrossCloudConflictOk

`func (o *ReferralMetaInfo) GetPreCheckCrossCloudConflictOk() (*PreCheckCrossCloudConflictInfo, bool)`

GetPreCheckCrossCloudConflictOk returns a tuple with the PreCheckCrossCloudConflict field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPreCheckCrossCloudConflict

`func (o *ReferralMetaInfo) SetPreCheckCrossCloudConflict(v PreCheckCrossCloudConflictInfo)`

SetPreCheckCrossCloudConflict sets PreCheckCrossCloudConflict field to given value.

### HasPreCheckCrossCloudConflict

`func (o *ReferralMetaInfo) HasPreCheckCrossCloudConflict() bool`

HasPreCheckCrossCloudConflict returns a boolean if a field has been set.

### GetPredictedQualityScore

`func (o *ReferralMetaInfo) GetPredictedQualityScore() StructsPredictedQualityScoreSnapshot`

GetPredictedQualityScore returns the PredictedQualityScore field if non-nil, zero value otherwise.

### GetPredictedQualityScoreOk

`func (o *ReferralMetaInfo) GetPredictedQualityScoreOk() (*StructsPredictedQualityScoreSnapshot, bool)`

GetPredictedQualityScoreOk returns a tuple with the PredictedQualityScore field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPredictedQualityScore

`func (o *ReferralMetaInfo) SetPredictedQualityScore(v StructsPredictedQualityScoreSnapshot)`

SetPredictedQualityScore sets PredictedQualityScore field to given value.

### HasPredictedQualityScore

`func (o *ReferralMetaInfo) HasPredictedQualityScore() bool`

HasPredictedQualityScore returns a boolean if a field has been set.

### GetSalesforceReferralId

`func (o *ReferralMetaInfo) GetSalesforceReferralId() string`

GetSalesforceReferralId returns the SalesforceReferralId field if non-nil, zero value otherwise.

### GetSalesforceReferralIdOk

`func (o *ReferralMetaInfo) GetSalesforceReferralIdOk() (*string, bool)`

GetSalesforceReferralIdOk returns a tuple with the SalesforceReferralId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSalesforceReferralId

`func (o *ReferralMetaInfo) SetSalesforceReferralId(v string)`

SetSalesforceReferralId sets SalesforceReferralId field to given value.

### HasSalesforceReferralId

`func (o *ReferralMetaInfo) HasSalesforceReferralId() bool`

HasSalesforceReferralId returns a boolean if a field has been set.

### GetSyncDisabled

`func (o *ReferralMetaInfo) GetSyncDisabled() bool`

GetSyncDisabled returns the SyncDisabled field if non-nil, zero value otherwise.

### GetSyncDisabledOk

`func (o *ReferralMetaInfo) GetSyncDisabledOk() (*bool, bool)`

GetSyncDisabledOk returns a tuple with the SyncDisabled field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSyncDisabled

`func (o *ReferralMetaInfo) SetSyncDisabled(v bool)`

SetSyncDisabled sets SyncDisabled field to given value.

### HasSyncDisabled

`func (o *ReferralMetaInfo) HasSyncDisabled() bool`

HasSyncDisabled returns a boolean if a field has been set.

### GetUpdateFailureMessage

`func (o *ReferralMetaInfo) GetUpdateFailureMessage() string`

GetUpdateFailureMessage returns the UpdateFailureMessage field if non-nil, zero value otherwise.

### GetUpdateFailureMessageOk

`func (o *ReferralMetaInfo) GetUpdateFailureMessageOk() (*string, bool)`

GetUpdateFailureMessageOk returns a tuple with the UpdateFailureMessage field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetUpdateFailureMessage

`func (o *ReferralMetaInfo) SetUpdateFailureMessage(v string)`

SetUpdateFailureMessage sets UpdateFailureMessage field to given value.

### HasUpdateFailureMessage

`func (o *ReferralMetaInfo) HasUpdateFailureMessage() bool`

HasUpdateFailureMessage returns a boolean if a field has been set.

### GetUpdateStatus

`func (o *ReferralMetaInfo) GetUpdateStatus() string`

GetUpdateStatus returns the UpdateStatus field if non-nil, zero value otherwise.

### GetUpdateStatusOk

`func (o *ReferralMetaInfo) GetUpdateStatusOk() (*string, bool)`

GetUpdateStatusOk returns a tuple with the UpdateStatus field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetUpdateStatus

`func (o *ReferralMetaInfo) SetUpdateStatus(v string)`

SetUpdateStatus sets UpdateStatus field to given value.

### HasUpdateStatus

`func (o *ReferralMetaInfo) HasUpdateStatus() bool`

HasUpdateStatus returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


