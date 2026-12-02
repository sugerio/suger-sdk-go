# AccountInfo

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**CreatedDate** | Pointer to **string** | CreatedDate is the account creation date in Salesforce (YYYY-MM-DD format). | [optional] 
**Domain** | Pointer to **string** | Domain is the account&#39;s domain extracted from the Website field in Salesforce. | [optional] 
**Id** | Pointer to **string** | ID is the Salesforce account ID. | [optional] 
**Industry** | Pointer to **string** | Industry is the account&#39;s industry classification from Salesforce. | [optional] 
**LastReferralTime** | Pointer to **string** | LastReferralTime is the timestamp of the most recent referral this contact participated in for this account. Value is COALESCE(referral.external_creation_time, referral.creation_time) — \&quot;when the referral was shared with the partner platform\&quot;. Populated daily by the partner_contact_metrics Temporal workflow and drives the SFDC Account Mapping freshness badge (PE-9161). For Predicted accounts this value is inherited from the source org&#39;s contact (via domain matching + CRM privacy filter). | [optional] 
**Name** | Pointer to **string** | Name is the account name (fetched from Salesforce). | [optional] 
**Opportunities** | Pointer to [**[]OpportunityInfo**](OpportunityInfo.md) | Opportunities contains the Salesforce opportunities for this account. Fetched via SOQL relationship query during cron workflow. | [optional] 
**PartnerContactCollaborationScore** | Pointer to [**PartnerContactCollaborationScore**](PartnerContactCollaborationScore.md) | PartnerContactCollaborationScore is the nightly Layer 2 collaboration score for this (org, contact, account). Written exclusively by the Layer 2 step inside WorkflowComputePartnerContactMetrics; preserved across nightly Accounts[] rebuilds by MergeAccountsAndUpdateSources. | [optional] 
**Source** | Pointer to **string** | Source indicates how this account was added to the partner contact. \&quot;Predicted\&quot;: Added through domain matching in predicted contacts workflow. \&quot;Referral\&quot;: Added through actual referral activity, or transitioned from Predicted. \&quot;Upload\&quot;: Added by an admin CSV upload. Precedence (never downgrade): Predicted &lt; Upload &lt; Referral. Lifecycle: Predicted → Upload (CSV upload) / → Referral (referral activity). Uses PartnerContactSource* constants. | [optional] 
**Type** | Pointer to **string** | Type is the account type from Salesforce (e.g., \&quot;Customer\&quot;, \&quot;Prospect\&quot;, \&quot;Target\&quot;). | [optional] 
**UploadedAt** | Pointer to **string** | UploadedAt is when this upload mapping was created or last re-uploaded. Set only when Source &#x3D;&#x3D; PartnerContactSourceUpload. | [optional] 
**UploadedBy** | Pointer to **string** | UploadedBy is the user ID that created or last refreshed this account mapping via CSV upload. Set only when Source &#x3D;&#x3D; PartnerContactSourceUpload. | [optional] 

## Methods

### NewAccountInfo

`func NewAccountInfo() *AccountInfo`

NewAccountInfo instantiates a new AccountInfo object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewAccountInfoWithDefaults

`func NewAccountInfoWithDefaults() *AccountInfo`

NewAccountInfoWithDefaults instantiates a new AccountInfo object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetCreatedDate

`func (o *AccountInfo) GetCreatedDate() string`

GetCreatedDate returns the CreatedDate field if non-nil, zero value otherwise.

### GetCreatedDateOk

`func (o *AccountInfo) GetCreatedDateOk() (*string, bool)`

GetCreatedDateOk returns a tuple with the CreatedDate field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCreatedDate

`func (o *AccountInfo) SetCreatedDate(v string)`

SetCreatedDate sets CreatedDate field to given value.

### HasCreatedDate

`func (o *AccountInfo) HasCreatedDate() bool`

HasCreatedDate returns a boolean if a field has been set.

### GetDomain

`func (o *AccountInfo) GetDomain() string`

GetDomain returns the Domain field if non-nil, zero value otherwise.

### GetDomainOk

`func (o *AccountInfo) GetDomainOk() (*string, bool)`

GetDomainOk returns a tuple with the Domain field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDomain

`func (o *AccountInfo) SetDomain(v string)`

SetDomain sets Domain field to given value.

### HasDomain

`func (o *AccountInfo) HasDomain() bool`

HasDomain returns a boolean if a field has been set.

### GetId

`func (o *AccountInfo) GetId() string`

GetId returns the Id field if non-nil, zero value otherwise.

### GetIdOk

`func (o *AccountInfo) GetIdOk() (*string, bool)`

GetIdOk returns a tuple with the Id field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetId

`func (o *AccountInfo) SetId(v string)`

SetId sets Id field to given value.

### HasId

`func (o *AccountInfo) HasId() bool`

HasId returns a boolean if a field has been set.

### GetIndustry

`func (o *AccountInfo) GetIndustry() string`

GetIndustry returns the Industry field if non-nil, zero value otherwise.

### GetIndustryOk

`func (o *AccountInfo) GetIndustryOk() (*string, bool)`

GetIndustryOk returns a tuple with the Industry field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetIndustry

`func (o *AccountInfo) SetIndustry(v string)`

SetIndustry sets Industry field to given value.

### HasIndustry

`func (o *AccountInfo) HasIndustry() bool`

HasIndustry returns a boolean if a field has been set.

### GetLastReferralTime

`func (o *AccountInfo) GetLastReferralTime() string`

GetLastReferralTime returns the LastReferralTime field if non-nil, zero value otherwise.

### GetLastReferralTimeOk

`func (o *AccountInfo) GetLastReferralTimeOk() (*string, bool)`

GetLastReferralTimeOk returns a tuple with the LastReferralTime field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLastReferralTime

`func (o *AccountInfo) SetLastReferralTime(v string)`

SetLastReferralTime sets LastReferralTime field to given value.

### HasLastReferralTime

`func (o *AccountInfo) HasLastReferralTime() bool`

HasLastReferralTime returns a boolean if a field has been set.

### GetName

`func (o *AccountInfo) GetName() string`

GetName returns the Name field if non-nil, zero value otherwise.

### GetNameOk

`func (o *AccountInfo) GetNameOk() (*string, bool)`

GetNameOk returns a tuple with the Name field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetName

`func (o *AccountInfo) SetName(v string)`

SetName sets Name field to given value.

### HasName

`func (o *AccountInfo) HasName() bool`

HasName returns a boolean if a field has been set.

### GetOpportunities

`func (o *AccountInfo) GetOpportunities() []OpportunityInfo`

GetOpportunities returns the Opportunities field if non-nil, zero value otherwise.

### GetOpportunitiesOk

`func (o *AccountInfo) GetOpportunitiesOk() (*[]OpportunityInfo, bool)`

GetOpportunitiesOk returns a tuple with the Opportunities field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetOpportunities

`func (o *AccountInfo) SetOpportunities(v []OpportunityInfo)`

SetOpportunities sets Opportunities field to given value.

### HasOpportunities

`func (o *AccountInfo) HasOpportunities() bool`

HasOpportunities returns a boolean if a field has been set.

### GetPartnerContactCollaborationScore

`func (o *AccountInfo) GetPartnerContactCollaborationScore() PartnerContactCollaborationScore`

GetPartnerContactCollaborationScore returns the PartnerContactCollaborationScore field if non-nil, zero value otherwise.

### GetPartnerContactCollaborationScoreOk

`func (o *AccountInfo) GetPartnerContactCollaborationScoreOk() (*PartnerContactCollaborationScore, bool)`

GetPartnerContactCollaborationScoreOk returns a tuple with the PartnerContactCollaborationScore field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPartnerContactCollaborationScore

`func (o *AccountInfo) SetPartnerContactCollaborationScore(v PartnerContactCollaborationScore)`

SetPartnerContactCollaborationScore sets PartnerContactCollaborationScore field to given value.

### HasPartnerContactCollaborationScore

`func (o *AccountInfo) HasPartnerContactCollaborationScore() bool`

HasPartnerContactCollaborationScore returns a boolean if a field has been set.

### GetSource

`func (o *AccountInfo) GetSource() string`

GetSource returns the Source field if non-nil, zero value otherwise.

### GetSourceOk

`func (o *AccountInfo) GetSourceOk() (*string, bool)`

GetSourceOk returns a tuple with the Source field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSource

`func (o *AccountInfo) SetSource(v string)`

SetSource sets Source field to given value.

### HasSource

`func (o *AccountInfo) HasSource() bool`

HasSource returns a boolean if a field has been set.

### GetType

`func (o *AccountInfo) GetType() string`

GetType returns the Type field if non-nil, zero value otherwise.

### GetTypeOk

`func (o *AccountInfo) GetTypeOk() (*string, bool)`

GetTypeOk returns a tuple with the Type field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetType

`func (o *AccountInfo) SetType(v string)`

SetType sets Type field to given value.

### HasType

`func (o *AccountInfo) HasType() bool`

HasType returns a boolean if a field has been set.

### GetUploadedAt

`func (o *AccountInfo) GetUploadedAt() string`

GetUploadedAt returns the UploadedAt field if non-nil, zero value otherwise.

### GetUploadedAtOk

`func (o *AccountInfo) GetUploadedAtOk() (*string, bool)`

GetUploadedAtOk returns a tuple with the UploadedAt field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetUploadedAt

`func (o *AccountInfo) SetUploadedAt(v string)`

SetUploadedAt sets UploadedAt field to given value.

### HasUploadedAt

`func (o *AccountInfo) HasUploadedAt() bool`

HasUploadedAt returns a boolean if a field has been set.

### GetUploadedBy

`func (o *AccountInfo) GetUploadedBy() string`

GetUploadedBy returns the UploadedBy field if non-nil, zero value otherwise.

### GetUploadedByOk

`func (o *AccountInfo) GetUploadedByOk() (*string, bool)`

GetUploadedByOk returns a tuple with the UploadedBy field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetUploadedBy

`func (o *AccountInfo) SetUploadedBy(v string)`

SetUploadedBy sets UploadedBy field to given value.

### HasUploadedBy

`func (o *AccountInfo) HasUploadedBy() bool`

HasUploadedBy returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


