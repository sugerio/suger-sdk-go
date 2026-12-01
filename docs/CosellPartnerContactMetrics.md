# CosellPartnerContactMetrics

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**AccountCount** | Pointer to **int32** | AccountCount is the number of unique Salesforce accounts associated with this contact. This is len(Accounts) stored for efficient sorting/filtering. | [optional] 
**Accounts** | Pointer to [**[]AccountInfo**](AccountInfo.md) | Accounts contains Salesforce accounts associated with this contact&#39;s referrals. Account IDs are extracted from referrals, names are fetched from Salesforce. | [optional] 
**ClosedLostCount** | Pointer to **int32** | ClosedLostCount is the number of referrals with status CLOSED_LOST where this contact is assigned. | [optional] 
**ClosedWonAmount** | Pointer to **map[string]float32** | ClosedWonAmount is the sum of deal values for CLOSED_WON referrals, grouped by currency. Format: {\&quot;USD\&quot;: 500000.00, \&quot;EUR\&quot;: 100000.00} | [optional] 
**ClosedWonCount** | Pointer to **int32** | ClosedWonCount is the number of referrals with status CLOSED_WON where this contact is assigned. | [optional] 
**EngagementTimeSeries** | Pointer to [**[]MonthlyEngagement**](MonthlyEngagement.md) | EngagementTimeSeries contains monthly engagement metrics for the last 6 months. Pre-computed during the daily cron workflow for efficient API responses. Sorted chronologically by period (oldest to newest). | [optional] 
**InboundReferralCount** | Pointer to **int32** | InboundReferralCount is the number of inbound referrals (direction &#x3D; INBOUND) where this contact is assigned. | [optional] 
**Industries** | Pointer to **[]string** | Industries contains unique standardized industry classifications for this contact. Values are normalized to AWS ACE industry picklist (28 values). Priority: CRM account industry &gt; referral industry (AWS/GCP only). | [optional] 
**LastActiveTime** | Pointer to **string** | LastActiveTime is the most recent time this contact engaged in a co-sell referral: MAX(COALESCE(referral.external_creation_time, referral.creation_time)) across all of the contact&#39;s synced referrals, regardless of status. This is the contact-level roll-up of AccountInfo.LastReferralTime and drives the \&quot;Last Active\&quot; column on the Cloud Contacts table. nil for contacts with no synced referrals (e.g. Predicted contacts, which have no local referral activity). | [optional] 
**Locations** | Pointer to [**[]LocationWithRegion**](LocationWithRegion.md) | Locations contains customer locations with their mapped sales regions. Extracted from referral customer addresses and mapped to sales territories. | [optional] 
**ManagedDomains** | Pointer to **[]string** | ManagedDomains contains the unique customer domains from referrals where this partner contact is assigned. Extracted from buyer company domains. | [optional] 
**OppOwners** | Pointer to [**[]OppOwner**](OppOwner.md) | OppOwners contains unique opportunity owners from the contact&#39;s associated accounts. Aggregated from opportunities across all accounts for quick display. Deduplicated by email and sorted by name. | [optional] 
**OutboundReferralCount** | Pointer to **int32** | OutboundReferralCount is the number of outbound referrals (direction &#x3D; OUTBOUND) where this contact is assigned. | [optional] 
**Pipeline** | Pointer to **map[string]float32** | Pipeline is the sum of deal values for active (accepted) referrals, grouped by currency. Format: {\&quot;USD\&quot;: 150000.00, \&quot;CAD\&quot;: 25000.00} Includes only referrals that have been accepted by the partner. | [optional] 
**PredictionMetrics** | Pointer to [**CosellPartnerContactMetrics**](CosellPartnerContactMetrics.md) | PredictionMetrics contains global aggregated metrics used to support the prediction. ONLY populated for Predicted contacts to show \&quot;why this contact was suggested\&quot;. CRITICAL PRIVACY REQUIREMENT: Only contains data for domains that exist in target org&#39;s CRM. Data for domains the target org doesn&#39;t have in their CRM is NEVER included. Cleared when source changes to Referral (local metrics are available by then). | [optional] 
**Source** | Pointer to **string** | Source indicates how this partner contact was created and its lifecycle state. \&quot;Referral\&quot;: Contact with actual referral activity (created directly or transitioned from Predicted). \&quot;Predicted\&quot;: Contact suggested based on domain matching from another organization. Lifecycle: Predicted → Referral (when contact gets referral activity). | [optional] 
**SuccessRate** | Pointer to **float32** | SuccessRate is the win rate: (ClosedWonCount / [ClosedWonCount + ClosedLostCount]) × 100 nil if no closed referrals (ClosedWonCount + ClosedLostCount &#x3D;&#x3D; 0) Note: Rejected/Declined/Expired referrals are NOT included (they were never active) | [optional] 

## Methods

### NewCosellPartnerContactMetrics

`func NewCosellPartnerContactMetrics() *CosellPartnerContactMetrics`

NewCosellPartnerContactMetrics instantiates a new CosellPartnerContactMetrics object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewCosellPartnerContactMetricsWithDefaults

`func NewCosellPartnerContactMetricsWithDefaults() *CosellPartnerContactMetrics`

NewCosellPartnerContactMetricsWithDefaults instantiates a new CosellPartnerContactMetrics object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetAccountCount

`func (o *CosellPartnerContactMetrics) GetAccountCount() int32`

GetAccountCount returns the AccountCount field if non-nil, zero value otherwise.

### GetAccountCountOk

`func (o *CosellPartnerContactMetrics) GetAccountCountOk() (*int32, bool)`

GetAccountCountOk returns a tuple with the AccountCount field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAccountCount

`func (o *CosellPartnerContactMetrics) SetAccountCount(v int32)`

SetAccountCount sets AccountCount field to given value.

### HasAccountCount

`func (o *CosellPartnerContactMetrics) HasAccountCount() bool`

HasAccountCount returns a boolean if a field has been set.

### GetAccounts

`func (o *CosellPartnerContactMetrics) GetAccounts() []AccountInfo`

GetAccounts returns the Accounts field if non-nil, zero value otherwise.

### GetAccountsOk

`func (o *CosellPartnerContactMetrics) GetAccountsOk() (*[]AccountInfo, bool)`

GetAccountsOk returns a tuple with the Accounts field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAccounts

`func (o *CosellPartnerContactMetrics) SetAccounts(v []AccountInfo)`

SetAccounts sets Accounts field to given value.

### HasAccounts

`func (o *CosellPartnerContactMetrics) HasAccounts() bool`

HasAccounts returns a boolean if a field has been set.

### GetClosedLostCount

`func (o *CosellPartnerContactMetrics) GetClosedLostCount() int32`

GetClosedLostCount returns the ClosedLostCount field if non-nil, zero value otherwise.

### GetClosedLostCountOk

`func (o *CosellPartnerContactMetrics) GetClosedLostCountOk() (*int32, bool)`

GetClosedLostCountOk returns a tuple with the ClosedLostCount field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetClosedLostCount

`func (o *CosellPartnerContactMetrics) SetClosedLostCount(v int32)`

SetClosedLostCount sets ClosedLostCount field to given value.

### HasClosedLostCount

`func (o *CosellPartnerContactMetrics) HasClosedLostCount() bool`

HasClosedLostCount returns a boolean if a field has been set.

### GetClosedWonAmount

`func (o *CosellPartnerContactMetrics) GetClosedWonAmount() map[string]float32`

GetClosedWonAmount returns the ClosedWonAmount field if non-nil, zero value otherwise.

### GetClosedWonAmountOk

`func (o *CosellPartnerContactMetrics) GetClosedWonAmountOk() (*map[string]float32, bool)`

GetClosedWonAmountOk returns a tuple with the ClosedWonAmount field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetClosedWonAmount

`func (o *CosellPartnerContactMetrics) SetClosedWonAmount(v map[string]float32)`

SetClosedWonAmount sets ClosedWonAmount field to given value.

### HasClosedWonAmount

`func (o *CosellPartnerContactMetrics) HasClosedWonAmount() bool`

HasClosedWonAmount returns a boolean if a field has been set.

### GetClosedWonCount

`func (o *CosellPartnerContactMetrics) GetClosedWonCount() int32`

GetClosedWonCount returns the ClosedWonCount field if non-nil, zero value otherwise.

### GetClosedWonCountOk

`func (o *CosellPartnerContactMetrics) GetClosedWonCountOk() (*int32, bool)`

GetClosedWonCountOk returns a tuple with the ClosedWonCount field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetClosedWonCount

`func (o *CosellPartnerContactMetrics) SetClosedWonCount(v int32)`

SetClosedWonCount sets ClosedWonCount field to given value.

### HasClosedWonCount

`func (o *CosellPartnerContactMetrics) HasClosedWonCount() bool`

HasClosedWonCount returns a boolean if a field has been set.

### GetEngagementTimeSeries

`func (o *CosellPartnerContactMetrics) GetEngagementTimeSeries() []MonthlyEngagement`

GetEngagementTimeSeries returns the EngagementTimeSeries field if non-nil, zero value otherwise.

### GetEngagementTimeSeriesOk

`func (o *CosellPartnerContactMetrics) GetEngagementTimeSeriesOk() (*[]MonthlyEngagement, bool)`

GetEngagementTimeSeriesOk returns a tuple with the EngagementTimeSeries field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetEngagementTimeSeries

`func (o *CosellPartnerContactMetrics) SetEngagementTimeSeries(v []MonthlyEngagement)`

SetEngagementTimeSeries sets EngagementTimeSeries field to given value.

### HasEngagementTimeSeries

`func (o *CosellPartnerContactMetrics) HasEngagementTimeSeries() bool`

HasEngagementTimeSeries returns a boolean if a field has been set.

### GetInboundReferralCount

`func (o *CosellPartnerContactMetrics) GetInboundReferralCount() int32`

GetInboundReferralCount returns the InboundReferralCount field if non-nil, zero value otherwise.

### GetInboundReferralCountOk

`func (o *CosellPartnerContactMetrics) GetInboundReferralCountOk() (*int32, bool)`

GetInboundReferralCountOk returns a tuple with the InboundReferralCount field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetInboundReferralCount

`func (o *CosellPartnerContactMetrics) SetInboundReferralCount(v int32)`

SetInboundReferralCount sets InboundReferralCount field to given value.

### HasInboundReferralCount

`func (o *CosellPartnerContactMetrics) HasInboundReferralCount() bool`

HasInboundReferralCount returns a boolean if a field has been set.

### GetIndustries

`func (o *CosellPartnerContactMetrics) GetIndustries() []string`

GetIndustries returns the Industries field if non-nil, zero value otherwise.

### GetIndustriesOk

`func (o *CosellPartnerContactMetrics) GetIndustriesOk() (*[]string, bool)`

GetIndustriesOk returns a tuple with the Industries field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetIndustries

`func (o *CosellPartnerContactMetrics) SetIndustries(v []string)`

SetIndustries sets Industries field to given value.

### HasIndustries

`func (o *CosellPartnerContactMetrics) HasIndustries() bool`

HasIndustries returns a boolean if a field has been set.

### GetLastActiveTime

`func (o *CosellPartnerContactMetrics) GetLastActiveTime() string`

GetLastActiveTime returns the LastActiveTime field if non-nil, zero value otherwise.

### GetLastActiveTimeOk

`func (o *CosellPartnerContactMetrics) GetLastActiveTimeOk() (*string, bool)`

GetLastActiveTimeOk returns a tuple with the LastActiveTime field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLastActiveTime

`func (o *CosellPartnerContactMetrics) SetLastActiveTime(v string)`

SetLastActiveTime sets LastActiveTime field to given value.

### HasLastActiveTime

`func (o *CosellPartnerContactMetrics) HasLastActiveTime() bool`

HasLastActiveTime returns a boolean if a field has been set.

### GetLocations

`func (o *CosellPartnerContactMetrics) GetLocations() []LocationWithRegion`

GetLocations returns the Locations field if non-nil, zero value otherwise.

### GetLocationsOk

`func (o *CosellPartnerContactMetrics) GetLocationsOk() (*[]LocationWithRegion, bool)`

GetLocationsOk returns a tuple with the Locations field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLocations

`func (o *CosellPartnerContactMetrics) SetLocations(v []LocationWithRegion)`

SetLocations sets Locations field to given value.

### HasLocations

`func (o *CosellPartnerContactMetrics) HasLocations() bool`

HasLocations returns a boolean if a field has been set.

### GetManagedDomains

`func (o *CosellPartnerContactMetrics) GetManagedDomains() []string`

GetManagedDomains returns the ManagedDomains field if non-nil, zero value otherwise.

### GetManagedDomainsOk

`func (o *CosellPartnerContactMetrics) GetManagedDomainsOk() (*[]string, bool)`

GetManagedDomainsOk returns a tuple with the ManagedDomains field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetManagedDomains

`func (o *CosellPartnerContactMetrics) SetManagedDomains(v []string)`

SetManagedDomains sets ManagedDomains field to given value.

### HasManagedDomains

`func (o *CosellPartnerContactMetrics) HasManagedDomains() bool`

HasManagedDomains returns a boolean if a field has been set.

### GetOppOwners

`func (o *CosellPartnerContactMetrics) GetOppOwners() []OppOwner`

GetOppOwners returns the OppOwners field if non-nil, zero value otherwise.

### GetOppOwnersOk

`func (o *CosellPartnerContactMetrics) GetOppOwnersOk() (*[]OppOwner, bool)`

GetOppOwnersOk returns a tuple with the OppOwners field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetOppOwners

`func (o *CosellPartnerContactMetrics) SetOppOwners(v []OppOwner)`

SetOppOwners sets OppOwners field to given value.

### HasOppOwners

`func (o *CosellPartnerContactMetrics) HasOppOwners() bool`

HasOppOwners returns a boolean if a field has been set.

### GetOutboundReferralCount

`func (o *CosellPartnerContactMetrics) GetOutboundReferralCount() int32`

GetOutboundReferralCount returns the OutboundReferralCount field if non-nil, zero value otherwise.

### GetOutboundReferralCountOk

`func (o *CosellPartnerContactMetrics) GetOutboundReferralCountOk() (*int32, bool)`

GetOutboundReferralCountOk returns a tuple with the OutboundReferralCount field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetOutboundReferralCount

`func (o *CosellPartnerContactMetrics) SetOutboundReferralCount(v int32)`

SetOutboundReferralCount sets OutboundReferralCount field to given value.

### HasOutboundReferralCount

`func (o *CosellPartnerContactMetrics) HasOutboundReferralCount() bool`

HasOutboundReferralCount returns a boolean if a field has been set.

### GetPipeline

`func (o *CosellPartnerContactMetrics) GetPipeline() map[string]float32`

GetPipeline returns the Pipeline field if non-nil, zero value otherwise.

### GetPipelineOk

`func (o *CosellPartnerContactMetrics) GetPipelineOk() (*map[string]float32, bool)`

GetPipelineOk returns a tuple with the Pipeline field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPipeline

`func (o *CosellPartnerContactMetrics) SetPipeline(v map[string]float32)`

SetPipeline sets Pipeline field to given value.

### HasPipeline

`func (o *CosellPartnerContactMetrics) HasPipeline() bool`

HasPipeline returns a boolean if a field has been set.

### GetPredictionMetrics

`func (o *CosellPartnerContactMetrics) GetPredictionMetrics() CosellPartnerContactMetrics`

GetPredictionMetrics returns the PredictionMetrics field if non-nil, zero value otherwise.

### GetPredictionMetricsOk

`func (o *CosellPartnerContactMetrics) GetPredictionMetricsOk() (*CosellPartnerContactMetrics, bool)`

GetPredictionMetricsOk returns a tuple with the PredictionMetrics field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPredictionMetrics

`func (o *CosellPartnerContactMetrics) SetPredictionMetrics(v CosellPartnerContactMetrics)`

SetPredictionMetrics sets PredictionMetrics field to given value.

### HasPredictionMetrics

`func (o *CosellPartnerContactMetrics) HasPredictionMetrics() bool`

HasPredictionMetrics returns a boolean if a field has been set.

### GetSource

`func (o *CosellPartnerContactMetrics) GetSource() string`

GetSource returns the Source field if non-nil, zero value otherwise.

### GetSourceOk

`func (o *CosellPartnerContactMetrics) GetSourceOk() (*string, bool)`

GetSourceOk returns a tuple with the Source field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSource

`func (o *CosellPartnerContactMetrics) SetSource(v string)`

SetSource sets Source field to given value.

### HasSource

`func (o *CosellPartnerContactMetrics) HasSource() bool`

HasSource returns a boolean if a field has been set.

### GetSuccessRate

`func (o *CosellPartnerContactMetrics) GetSuccessRate() float32`

GetSuccessRate returns the SuccessRate field if non-nil, zero value otherwise.

### GetSuccessRateOk

`func (o *CosellPartnerContactMetrics) GetSuccessRateOk() (*float32, bool)`

GetSuccessRateOk returns a tuple with the SuccessRate field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSuccessRate

`func (o *CosellPartnerContactMetrics) SetSuccessRate(v float32)`

SetSuccessRate sets SuccessRate field to given value.

### HasSuccessRate

`func (o *CosellPartnerContactMetrics) HasSuccessRate() bool`

HasSuccessRate returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


