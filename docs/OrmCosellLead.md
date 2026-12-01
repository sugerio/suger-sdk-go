# OrmCosellLead

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**CompanyName** | Pointer to **string** | CompanyName holds the value of the \&quot;company_name\&quot; field. | [optional] 
**ContextId** | Pointer to **string** | ContextID holds the value of the \&quot;context_id\&quot; field. | [optional] 
**ConvertedAt** | Pointer to **string** | ConvertedAt holds the value of the \&quot;converted_at\&quot; field. | [optional] 
**ConvertedOpportunityId** | Pointer to **string** | ConvertedOpportunityID holds the value of the \&quot;converted_opportunity_id\&quot; field. | [optional] 
**ConvertedReferralId** | Pointer to **string** | ConvertedReferralID holds the value of the \&quot;converted_referral_id\&quot; field. | [optional] 
**CreationRetryCount** | Pointer to **int32** | CreationRetryCount holds the value of the \&quot;creation_retry_count\&quot; field. | [optional] 
**CreationTime** | Pointer to **string** | CreationTime holds the value of the \&quot;creation_time\&quot; field. | [optional] 
**Direction** | Pointer to [**CosellleadDirection**](CosellleadDirection.md) | Direction holds the value of the \&quot;direction\&quot; field. | [optional] 
**EnrichmentStatus** | Pointer to **string** | EnrichmentStatus holds the value of the \&quot;enrichment_status\&quot; field. | [optional] 
**EnrichmentTaskId** | Pointer to **string** | EnrichmentTaskID holds the value of the \&quot;enrichment_task_id\&quot; field. | [optional] 
**ErrorMessages** | Pointer to **[]string** | ErrorMessages holds the value of the \&quot;error_messages\&quot; field. | [optional] 
**ExpirationDate** | Pointer to **string** | ExpirationDate holds the value of the \&quot;expiration_date\&quot; field. | [optional] 
**ExternalCreationTime** | Pointer to **string** | ExternalCreationTime holds the value of the \&quot;external_creation_time\&quot; field. | [optional] 
**ExternalId** | Pointer to **string** | ExternalID holds the value of the \&quot;external_id\&quot; field. | [optional] 
**ExternalLastUpdateTime** | Pointer to **string** | ExternalLastUpdateTime holds the value of the \&quot;external_last_update_time\&quot; field. | [optional] 
**HubspotCompanyId** | Pointer to **string** | HubspotCompanyID holds the value of the \&quot;hubspot_company_id\&quot; field. | [optional] 
**HubspotDealId** | Pointer to **string** | HubspotDealID holds the value of the \&quot;hubspot_deal_id\&quot; field. | [optional] 
**Id** | Pointer to **string** | ID of the ent. | [optional] 
**Info** | Pointer to [**StructsLeadInfo**](StructsLeadInfo.md) | Info holds the value of the \&quot;info\&quot; field. | [optional] 
**InvitationId** | Pointer to **string** | InvitationID holds the value of the \&quot;invitation_id\&quot; field. | [optional] 
**InvitationStatus** | Pointer to [**CosellleadInvitationStatus**](CosellleadInvitationStatus.md) | InvitationStatus holds the value of the \&quot;invitation_status\&quot; field. | [optional] 
**LastUpdateTime** | Pointer to **string** | LastUpdateTime holds the value of the \&quot;last_update_time\&quot; field. | [optional] 
**Name** | Pointer to **string** | Name holds the value of the \&quot;name\&quot; field. | [optional] 
**OrganizationId** | Pointer to **string** | OrganizationID holds the value of the \&quot;organization_id\&quot; field. | [optional] 
**Partner** | Pointer to [**CosellleadPartner**](CosellleadPartner.md) | Partner holds the value of the \&quot;partner\&quot; field. | [optional] 
**QualificationStatus** | Pointer to **string** | QualificationStatus holds the value of the \&quot;qualification_status\&quot; field. | [optional] 
**SalesforceAccountId** | Pointer to **string** | SalesforceAccountID holds the value of the \&quot;salesforce_account_id\&quot; field. | [optional] 
**SalesforceContactId** | Pointer to **string** | SalesforceContactID holds the value of the \&quot;salesforce_contact_id\&quot; field. | [optional] 
**SalesforceLeadId** | Pointer to **string** | SalesforceLeadID holds the value of the \&quot;salesforce_lead_id\&quot; field. | [optional] 
**SalesforceOpportunityId** | Pointer to **string** | SalesforceOpportunityID holds the value of the \&quot;salesforce_opportunity_id\&quot; field. | [optional] 
**SalesforceSugerLeadId** | Pointer to **string** | SalesforceSugerLeadID holds the value of the \&quot;salesforce_suger_lead_id\&quot; field. | [optional] 
**Status** | Pointer to **string** | Status holds the value of the \&quot;status\&quot; field. | [optional] 

## Methods

### NewOrmCosellLead

`func NewOrmCosellLead() *OrmCosellLead`

NewOrmCosellLead instantiates a new OrmCosellLead object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewOrmCosellLeadWithDefaults

`func NewOrmCosellLeadWithDefaults() *OrmCosellLead`

NewOrmCosellLeadWithDefaults instantiates a new OrmCosellLead object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetCompanyName

`func (o *OrmCosellLead) GetCompanyName() string`

GetCompanyName returns the CompanyName field if non-nil, zero value otherwise.

### GetCompanyNameOk

`func (o *OrmCosellLead) GetCompanyNameOk() (*string, bool)`

GetCompanyNameOk returns a tuple with the CompanyName field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCompanyName

`func (o *OrmCosellLead) SetCompanyName(v string)`

SetCompanyName sets CompanyName field to given value.

### HasCompanyName

`func (o *OrmCosellLead) HasCompanyName() bool`

HasCompanyName returns a boolean if a field has been set.

### GetContextId

`func (o *OrmCosellLead) GetContextId() string`

GetContextId returns the ContextId field if non-nil, zero value otherwise.

### GetContextIdOk

`func (o *OrmCosellLead) GetContextIdOk() (*string, bool)`

GetContextIdOk returns a tuple with the ContextId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetContextId

`func (o *OrmCosellLead) SetContextId(v string)`

SetContextId sets ContextId field to given value.

### HasContextId

`func (o *OrmCosellLead) HasContextId() bool`

HasContextId returns a boolean if a field has been set.

### GetConvertedAt

`func (o *OrmCosellLead) GetConvertedAt() string`

GetConvertedAt returns the ConvertedAt field if non-nil, zero value otherwise.

### GetConvertedAtOk

`func (o *OrmCosellLead) GetConvertedAtOk() (*string, bool)`

GetConvertedAtOk returns a tuple with the ConvertedAt field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetConvertedAt

`func (o *OrmCosellLead) SetConvertedAt(v string)`

SetConvertedAt sets ConvertedAt field to given value.

### HasConvertedAt

`func (o *OrmCosellLead) HasConvertedAt() bool`

HasConvertedAt returns a boolean if a field has been set.

### GetConvertedOpportunityId

`func (o *OrmCosellLead) GetConvertedOpportunityId() string`

GetConvertedOpportunityId returns the ConvertedOpportunityId field if non-nil, zero value otherwise.

### GetConvertedOpportunityIdOk

`func (o *OrmCosellLead) GetConvertedOpportunityIdOk() (*string, bool)`

GetConvertedOpportunityIdOk returns a tuple with the ConvertedOpportunityId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetConvertedOpportunityId

`func (o *OrmCosellLead) SetConvertedOpportunityId(v string)`

SetConvertedOpportunityId sets ConvertedOpportunityId field to given value.

### HasConvertedOpportunityId

`func (o *OrmCosellLead) HasConvertedOpportunityId() bool`

HasConvertedOpportunityId returns a boolean if a field has been set.

### GetConvertedReferralId

`func (o *OrmCosellLead) GetConvertedReferralId() string`

GetConvertedReferralId returns the ConvertedReferralId field if non-nil, zero value otherwise.

### GetConvertedReferralIdOk

`func (o *OrmCosellLead) GetConvertedReferralIdOk() (*string, bool)`

GetConvertedReferralIdOk returns a tuple with the ConvertedReferralId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetConvertedReferralId

`func (o *OrmCosellLead) SetConvertedReferralId(v string)`

SetConvertedReferralId sets ConvertedReferralId field to given value.

### HasConvertedReferralId

`func (o *OrmCosellLead) HasConvertedReferralId() bool`

HasConvertedReferralId returns a boolean if a field has been set.

### GetCreationRetryCount

`func (o *OrmCosellLead) GetCreationRetryCount() int32`

GetCreationRetryCount returns the CreationRetryCount field if non-nil, zero value otherwise.

### GetCreationRetryCountOk

`func (o *OrmCosellLead) GetCreationRetryCountOk() (*int32, bool)`

GetCreationRetryCountOk returns a tuple with the CreationRetryCount field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCreationRetryCount

`func (o *OrmCosellLead) SetCreationRetryCount(v int32)`

SetCreationRetryCount sets CreationRetryCount field to given value.

### HasCreationRetryCount

`func (o *OrmCosellLead) HasCreationRetryCount() bool`

HasCreationRetryCount returns a boolean if a field has been set.

### GetCreationTime

`func (o *OrmCosellLead) GetCreationTime() string`

GetCreationTime returns the CreationTime field if non-nil, zero value otherwise.

### GetCreationTimeOk

`func (o *OrmCosellLead) GetCreationTimeOk() (*string, bool)`

GetCreationTimeOk returns a tuple with the CreationTime field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCreationTime

`func (o *OrmCosellLead) SetCreationTime(v string)`

SetCreationTime sets CreationTime field to given value.

### HasCreationTime

`func (o *OrmCosellLead) HasCreationTime() bool`

HasCreationTime returns a boolean if a field has been set.

### GetDirection

`func (o *OrmCosellLead) GetDirection() CosellleadDirection`

GetDirection returns the Direction field if non-nil, zero value otherwise.

### GetDirectionOk

`func (o *OrmCosellLead) GetDirectionOk() (*CosellleadDirection, bool)`

GetDirectionOk returns a tuple with the Direction field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDirection

`func (o *OrmCosellLead) SetDirection(v CosellleadDirection)`

SetDirection sets Direction field to given value.

### HasDirection

`func (o *OrmCosellLead) HasDirection() bool`

HasDirection returns a boolean if a field has been set.

### GetEnrichmentStatus

`func (o *OrmCosellLead) GetEnrichmentStatus() string`

GetEnrichmentStatus returns the EnrichmentStatus field if non-nil, zero value otherwise.

### GetEnrichmentStatusOk

`func (o *OrmCosellLead) GetEnrichmentStatusOk() (*string, bool)`

GetEnrichmentStatusOk returns a tuple with the EnrichmentStatus field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetEnrichmentStatus

`func (o *OrmCosellLead) SetEnrichmentStatus(v string)`

SetEnrichmentStatus sets EnrichmentStatus field to given value.

### HasEnrichmentStatus

`func (o *OrmCosellLead) HasEnrichmentStatus() bool`

HasEnrichmentStatus returns a boolean if a field has been set.

### GetEnrichmentTaskId

`func (o *OrmCosellLead) GetEnrichmentTaskId() string`

GetEnrichmentTaskId returns the EnrichmentTaskId field if non-nil, zero value otherwise.

### GetEnrichmentTaskIdOk

`func (o *OrmCosellLead) GetEnrichmentTaskIdOk() (*string, bool)`

GetEnrichmentTaskIdOk returns a tuple with the EnrichmentTaskId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetEnrichmentTaskId

`func (o *OrmCosellLead) SetEnrichmentTaskId(v string)`

SetEnrichmentTaskId sets EnrichmentTaskId field to given value.

### HasEnrichmentTaskId

`func (o *OrmCosellLead) HasEnrichmentTaskId() bool`

HasEnrichmentTaskId returns a boolean if a field has been set.

### GetErrorMessages

`func (o *OrmCosellLead) GetErrorMessages() []string`

GetErrorMessages returns the ErrorMessages field if non-nil, zero value otherwise.

### GetErrorMessagesOk

`func (o *OrmCosellLead) GetErrorMessagesOk() (*[]string, bool)`

GetErrorMessagesOk returns a tuple with the ErrorMessages field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetErrorMessages

`func (o *OrmCosellLead) SetErrorMessages(v []string)`

SetErrorMessages sets ErrorMessages field to given value.

### HasErrorMessages

`func (o *OrmCosellLead) HasErrorMessages() bool`

HasErrorMessages returns a boolean if a field has been set.

### GetExpirationDate

`func (o *OrmCosellLead) GetExpirationDate() string`

GetExpirationDate returns the ExpirationDate field if non-nil, zero value otherwise.

### GetExpirationDateOk

`func (o *OrmCosellLead) GetExpirationDateOk() (*string, bool)`

GetExpirationDateOk returns a tuple with the ExpirationDate field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetExpirationDate

`func (o *OrmCosellLead) SetExpirationDate(v string)`

SetExpirationDate sets ExpirationDate field to given value.

### HasExpirationDate

`func (o *OrmCosellLead) HasExpirationDate() bool`

HasExpirationDate returns a boolean if a field has been set.

### GetExternalCreationTime

`func (o *OrmCosellLead) GetExternalCreationTime() string`

GetExternalCreationTime returns the ExternalCreationTime field if non-nil, zero value otherwise.

### GetExternalCreationTimeOk

`func (o *OrmCosellLead) GetExternalCreationTimeOk() (*string, bool)`

GetExternalCreationTimeOk returns a tuple with the ExternalCreationTime field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetExternalCreationTime

`func (o *OrmCosellLead) SetExternalCreationTime(v string)`

SetExternalCreationTime sets ExternalCreationTime field to given value.

### HasExternalCreationTime

`func (o *OrmCosellLead) HasExternalCreationTime() bool`

HasExternalCreationTime returns a boolean if a field has been set.

### GetExternalId

`func (o *OrmCosellLead) GetExternalId() string`

GetExternalId returns the ExternalId field if non-nil, zero value otherwise.

### GetExternalIdOk

`func (o *OrmCosellLead) GetExternalIdOk() (*string, bool)`

GetExternalIdOk returns a tuple with the ExternalId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetExternalId

`func (o *OrmCosellLead) SetExternalId(v string)`

SetExternalId sets ExternalId field to given value.

### HasExternalId

`func (o *OrmCosellLead) HasExternalId() bool`

HasExternalId returns a boolean if a field has been set.

### GetExternalLastUpdateTime

`func (o *OrmCosellLead) GetExternalLastUpdateTime() string`

GetExternalLastUpdateTime returns the ExternalLastUpdateTime field if non-nil, zero value otherwise.

### GetExternalLastUpdateTimeOk

`func (o *OrmCosellLead) GetExternalLastUpdateTimeOk() (*string, bool)`

GetExternalLastUpdateTimeOk returns a tuple with the ExternalLastUpdateTime field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetExternalLastUpdateTime

`func (o *OrmCosellLead) SetExternalLastUpdateTime(v string)`

SetExternalLastUpdateTime sets ExternalLastUpdateTime field to given value.

### HasExternalLastUpdateTime

`func (o *OrmCosellLead) HasExternalLastUpdateTime() bool`

HasExternalLastUpdateTime returns a boolean if a field has been set.

### GetHubspotCompanyId

`func (o *OrmCosellLead) GetHubspotCompanyId() string`

GetHubspotCompanyId returns the HubspotCompanyId field if non-nil, zero value otherwise.

### GetHubspotCompanyIdOk

`func (o *OrmCosellLead) GetHubspotCompanyIdOk() (*string, bool)`

GetHubspotCompanyIdOk returns a tuple with the HubspotCompanyId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetHubspotCompanyId

`func (o *OrmCosellLead) SetHubspotCompanyId(v string)`

SetHubspotCompanyId sets HubspotCompanyId field to given value.

### HasHubspotCompanyId

`func (o *OrmCosellLead) HasHubspotCompanyId() bool`

HasHubspotCompanyId returns a boolean if a field has been set.

### GetHubspotDealId

`func (o *OrmCosellLead) GetHubspotDealId() string`

GetHubspotDealId returns the HubspotDealId field if non-nil, zero value otherwise.

### GetHubspotDealIdOk

`func (o *OrmCosellLead) GetHubspotDealIdOk() (*string, bool)`

GetHubspotDealIdOk returns a tuple with the HubspotDealId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetHubspotDealId

`func (o *OrmCosellLead) SetHubspotDealId(v string)`

SetHubspotDealId sets HubspotDealId field to given value.

### HasHubspotDealId

`func (o *OrmCosellLead) HasHubspotDealId() bool`

HasHubspotDealId returns a boolean if a field has been set.

### GetId

`func (o *OrmCosellLead) GetId() string`

GetId returns the Id field if non-nil, zero value otherwise.

### GetIdOk

`func (o *OrmCosellLead) GetIdOk() (*string, bool)`

GetIdOk returns a tuple with the Id field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetId

`func (o *OrmCosellLead) SetId(v string)`

SetId sets Id field to given value.

### HasId

`func (o *OrmCosellLead) HasId() bool`

HasId returns a boolean if a field has been set.

### GetInfo

`func (o *OrmCosellLead) GetInfo() StructsLeadInfo`

GetInfo returns the Info field if non-nil, zero value otherwise.

### GetInfoOk

`func (o *OrmCosellLead) GetInfoOk() (*StructsLeadInfo, bool)`

GetInfoOk returns a tuple with the Info field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetInfo

`func (o *OrmCosellLead) SetInfo(v StructsLeadInfo)`

SetInfo sets Info field to given value.

### HasInfo

`func (o *OrmCosellLead) HasInfo() bool`

HasInfo returns a boolean if a field has been set.

### GetInvitationId

`func (o *OrmCosellLead) GetInvitationId() string`

GetInvitationId returns the InvitationId field if non-nil, zero value otherwise.

### GetInvitationIdOk

`func (o *OrmCosellLead) GetInvitationIdOk() (*string, bool)`

GetInvitationIdOk returns a tuple with the InvitationId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetInvitationId

`func (o *OrmCosellLead) SetInvitationId(v string)`

SetInvitationId sets InvitationId field to given value.

### HasInvitationId

`func (o *OrmCosellLead) HasInvitationId() bool`

HasInvitationId returns a boolean if a field has been set.

### GetInvitationStatus

`func (o *OrmCosellLead) GetInvitationStatus() CosellleadInvitationStatus`

GetInvitationStatus returns the InvitationStatus field if non-nil, zero value otherwise.

### GetInvitationStatusOk

`func (o *OrmCosellLead) GetInvitationStatusOk() (*CosellleadInvitationStatus, bool)`

GetInvitationStatusOk returns a tuple with the InvitationStatus field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetInvitationStatus

`func (o *OrmCosellLead) SetInvitationStatus(v CosellleadInvitationStatus)`

SetInvitationStatus sets InvitationStatus field to given value.

### HasInvitationStatus

`func (o *OrmCosellLead) HasInvitationStatus() bool`

HasInvitationStatus returns a boolean if a field has been set.

### GetLastUpdateTime

`func (o *OrmCosellLead) GetLastUpdateTime() string`

GetLastUpdateTime returns the LastUpdateTime field if non-nil, zero value otherwise.

### GetLastUpdateTimeOk

`func (o *OrmCosellLead) GetLastUpdateTimeOk() (*string, bool)`

GetLastUpdateTimeOk returns a tuple with the LastUpdateTime field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLastUpdateTime

`func (o *OrmCosellLead) SetLastUpdateTime(v string)`

SetLastUpdateTime sets LastUpdateTime field to given value.

### HasLastUpdateTime

`func (o *OrmCosellLead) HasLastUpdateTime() bool`

HasLastUpdateTime returns a boolean if a field has been set.

### GetName

`func (o *OrmCosellLead) GetName() string`

GetName returns the Name field if non-nil, zero value otherwise.

### GetNameOk

`func (o *OrmCosellLead) GetNameOk() (*string, bool)`

GetNameOk returns a tuple with the Name field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetName

`func (o *OrmCosellLead) SetName(v string)`

SetName sets Name field to given value.

### HasName

`func (o *OrmCosellLead) HasName() bool`

HasName returns a boolean if a field has been set.

### GetOrganizationId

`func (o *OrmCosellLead) GetOrganizationId() string`

GetOrganizationId returns the OrganizationId field if non-nil, zero value otherwise.

### GetOrganizationIdOk

`func (o *OrmCosellLead) GetOrganizationIdOk() (*string, bool)`

GetOrganizationIdOk returns a tuple with the OrganizationId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetOrganizationId

`func (o *OrmCosellLead) SetOrganizationId(v string)`

SetOrganizationId sets OrganizationId field to given value.

### HasOrganizationId

`func (o *OrmCosellLead) HasOrganizationId() bool`

HasOrganizationId returns a boolean if a field has been set.

### GetPartner

`func (o *OrmCosellLead) GetPartner() CosellleadPartner`

GetPartner returns the Partner field if non-nil, zero value otherwise.

### GetPartnerOk

`func (o *OrmCosellLead) GetPartnerOk() (*CosellleadPartner, bool)`

GetPartnerOk returns a tuple with the Partner field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPartner

`func (o *OrmCosellLead) SetPartner(v CosellleadPartner)`

SetPartner sets Partner field to given value.

### HasPartner

`func (o *OrmCosellLead) HasPartner() bool`

HasPartner returns a boolean if a field has been set.

### GetQualificationStatus

`func (o *OrmCosellLead) GetQualificationStatus() string`

GetQualificationStatus returns the QualificationStatus field if non-nil, zero value otherwise.

### GetQualificationStatusOk

`func (o *OrmCosellLead) GetQualificationStatusOk() (*string, bool)`

GetQualificationStatusOk returns a tuple with the QualificationStatus field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetQualificationStatus

`func (o *OrmCosellLead) SetQualificationStatus(v string)`

SetQualificationStatus sets QualificationStatus field to given value.

### HasQualificationStatus

`func (o *OrmCosellLead) HasQualificationStatus() bool`

HasQualificationStatus returns a boolean if a field has been set.

### GetSalesforceAccountId

`func (o *OrmCosellLead) GetSalesforceAccountId() string`

GetSalesforceAccountId returns the SalesforceAccountId field if non-nil, zero value otherwise.

### GetSalesforceAccountIdOk

`func (o *OrmCosellLead) GetSalesforceAccountIdOk() (*string, bool)`

GetSalesforceAccountIdOk returns a tuple with the SalesforceAccountId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSalesforceAccountId

`func (o *OrmCosellLead) SetSalesforceAccountId(v string)`

SetSalesforceAccountId sets SalesforceAccountId field to given value.

### HasSalesforceAccountId

`func (o *OrmCosellLead) HasSalesforceAccountId() bool`

HasSalesforceAccountId returns a boolean if a field has been set.

### GetSalesforceContactId

`func (o *OrmCosellLead) GetSalesforceContactId() string`

GetSalesforceContactId returns the SalesforceContactId field if non-nil, zero value otherwise.

### GetSalesforceContactIdOk

`func (o *OrmCosellLead) GetSalesforceContactIdOk() (*string, bool)`

GetSalesforceContactIdOk returns a tuple with the SalesforceContactId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSalesforceContactId

`func (o *OrmCosellLead) SetSalesforceContactId(v string)`

SetSalesforceContactId sets SalesforceContactId field to given value.

### HasSalesforceContactId

`func (o *OrmCosellLead) HasSalesforceContactId() bool`

HasSalesforceContactId returns a boolean if a field has been set.

### GetSalesforceLeadId

`func (o *OrmCosellLead) GetSalesforceLeadId() string`

GetSalesforceLeadId returns the SalesforceLeadId field if non-nil, zero value otherwise.

### GetSalesforceLeadIdOk

`func (o *OrmCosellLead) GetSalesforceLeadIdOk() (*string, bool)`

GetSalesforceLeadIdOk returns a tuple with the SalesforceLeadId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSalesforceLeadId

`func (o *OrmCosellLead) SetSalesforceLeadId(v string)`

SetSalesforceLeadId sets SalesforceLeadId field to given value.

### HasSalesforceLeadId

`func (o *OrmCosellLead) HasSalesforceLeadId() bool`

HasSalesforceLeadId returns a boolean if a field has been set.

### GetSalesforceOpportunityId

`func (o *OrmCosellLead) GetSalesforceOpportunityId() string`

GetSalesforceOpportunityId returns the SalesforceOpportunityId field if non-nil, zero value otherwise.

### GetSalesforceOpportunityIdOk

`func (o *OrmCosellLead) GetSalesforceOpportunityIdOk() (*string, bool)`

GetSalesforceOpportunityIdOk returns a tuple with the SalesforceOpportunityId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSalesforceOpportunityId

`func (o *OrmCosellLead) SetSalesforceOpportunityId(v string)`

SetSalesforceOpportunityId sets SalesforceOpportunityId field to given value.

### HasSalesforceOpportunityId

`func (o *OrmCosellLead) HasSalesforceOpportunityId() bool`

HasSalesforceOpportunityId returns a boolean if a field has been set.

### GetSalesforceSugerLeadId

`func (o *OrmCosellLead) GetSalesforceSugerLeadId() string`

GetSalesforceSugerLeadId returns the SalesforceSugerLeadId field if non-nil, zero value otherwise.

### GetSalesforceSugerLeadIdOk

`func (o *OrmCosellLead) GetSalesforceSugerLeadIdOk() (*string, bool)`

GetSalesforceSugerLeadIdOk returns a tuple with the SalesforceSugerLeadId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSalesforceSugerLeadId

`func (o *OrmCosellLead) SetSalesforceSugerLeadId(v string)`

SetSalesforceSugerLeadId sets SalesforceSugerLeadId field to given value.

### HasSalesforceSugerLeadId

`func (o *OrmCosellLead) HasSalesforceSugerLeadId() bool`

HasSalesforceSugerLeadId returns a boolean if a field has been set.

### GetStatus

`func (o *OrmCosellLead) GetStatus() string`

GetStatus returns the Status field if non-nil, zero value otherwise.

### GetStatusOk

`func (o *OrmCosellLead) GetStatusOk() (*string, bool)`

GetStatusOk returns a tuple with the Status field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetStatus

`func (o *OrmCosellLead) SetStatus(v string)`

SetStatus sets Status field to given value.

### HasStatus

`func (o *OrmCosellLead) HasStatus() bool`

HasStatus returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


