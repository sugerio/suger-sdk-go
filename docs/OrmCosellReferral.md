# OrmCosellReferral

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**ApprovalInfo** | Pointer to [**ApprovalInfo**](ApprovalInfo.md) | ApprovalInfo holds the value of the \&quot;approval_info\&quot; field. | [optional] 
**ContactIDs** | Pointer to **[]string** | ContactIds holds the value of the \&quot;contact_ids\&quot; field. | [optional] 
**CreationRetryCount** | Pointer to **int32** | CreationRetryCount holds the value of the \&quot;creation_retry_count\&quot; field. | [optional] 
**CreationTime** | Pointer to **string** | CreationTime holds the value of the \&quot;creation_time\&quot; field. | [optional] 
**Direction** | Pointer to [**CosellreferralDirection**](CosellreferralDirection.md) | Direction holds the value of the \&quot;direction\&quot; field. | [optional] 
**Dynamics365OpportunityId** | Pointer to **string** | Dynamics365OpportunityID holds the value of the \&quot;dynamics365_opportunity_id\&quot; field. | [optional] 
**ErrorMessages** | Pointer to **[]string** | ErrorMessages holds the value of the \&quot;error_messages\&quot; field. | [optional] 
**ExternalCreationTime** | Pointer to **string** | ExternalCreationTime holds the value of the \&quot;external_creation_time\&quot; field. | [optional] 
**ExternalId** | Pointer to **string** | ExternalID holds the value of the \&quot;external_id\&quot; field. | [optional] 
**ExternalLastUpdateTime** | Pointer to **string** | ExternalLastUpdateTime holds the value of the \&quot;external_last_update_time\&quot; field. | [optional] 
**HubspotDealId** | Pointer to **string** | HubspotDealID holds the value of the \&quot;hubspot_deal_id\&quot; field. | [optional] 
**Id** | Pointer to **string** | ID of the ent. | [optional] 
**Info** | Pointer to [**ReferralInfo**](ReferralInfo.md) | Info holds the value of the \&quot;info\&quot; field. | [optional] 
**LastUpdateTime** | Pointer to **string** | LastUpdateTime holds the value of the \&quot;last_update_time\&quot; field. | [optional] 
**MetaInfo** | Pointer to [**ReferralMetaInfo**](ReferralMetaInfo.md) | MetaInfo is deprecated. | [optional] 
**Name** | Pointer to **string** | Name holds the value of the \&quot;name\&quot; field. | [optional] 
**OrganizationId** | Pointer to **string** | OrganizationID holds the value of the \&quot;organization_id\&quot; field. | [optional] 
**Partner** | Pointer to [**CosellreferralPartner**](CosellreferralPartner.md) | Partner holds the value of the \&quot;partner\&quot; field. | [optional] 
**PartnerId** | Pointer to **string** | PartnerID holds the value of the \&quot;partner_id\&quot; field. | [optional] 
**PartnerStatus** | Pointer to **string** | PartnerStatus holds the value of the \&quot;partner_status\&quot; field. | [optional] 
**SalesforceAccountId** | Pointer to **string** | SalesforceAccountID holds the value of the \&quot;salesforce_account_id\&quot; field. | [optional] 
**SalesforceOpportunityId** | Pointer to **string** | SalesforceOpportunityID holds the value of the \&quot;salesforce_opportunity_id\&quot; field. | [optional] 
**SalesforceReferralId** | Pointer to **string** | SalesforceReferralID holds the value of the \&quot;salesforce_referral_id\&quot; field. | [optional] 
**SourceLeadId** | Pointer to **string** | SourceLeadID holds the value of the \&quot;source_lead_id\&quot; field. | [optional] 
**Stage** | Pointer to **string** | Stage holds the value of the \&quot;stage\&quot; field. | [optional] 
**Status** | Pointer to **string** | Status holds the value of the \&quot;status\&quot; field. | [optional] 

## Methods

### NewOrmCosellReferral

`func NewOrmCosellReferral() *OrmCosellReferral`

NewOrmCosellReferral instantiates a new OrmCosellReferral object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewOrmCosellReferralWithDefaults

`func NewOrmCosellReferralWithDefaults() *OrmCosellReferral`

NewOrmCosellReferralWithDefaults instantiates a new OrmCosellReferral object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetApprovalInfo

`func (o *OrmCosellReferral) GetApprovalInfo() ApprovalInfo`

GetApprovalInfo returns the ApprovalInfo field if non-nil, zero value otherwise.

### GetApprovalInfoOk

`func (o *OrmCosellReferral) GetApprovalInfoOk() (*ApprovalInfo, bool)`

GetApprovalInfoOk returns a tuple with the ApprovalInfo field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetApprovalInfo

`func (o *OrmCosellReferral) SetApprovalInfo(v ApprovalInfo)`

SetApprovalInfo sets ApprovalInfo field to given value.

### HasApprovalInfo

`func (o *OrmCosellReferral) HasApprovalInfo() bool`

HasApprovalInfo returns a boolean if a field has been set.

### GetContactIDs

`func (o *OrmCosellReferral) GetContactIDs() []string`

GetContactIDs returns the ContactIDs field if non-nil, zero value otherwise.

### GetContactIDsOk

`func (o *OrmCosellReferral) GetContactIDsOk() (*[]string, bool)`

GetContactIDsOk returns a tuple with the ContactIDs field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetContactIDs

`func (o *OrmCosellReferral) SetContactIDs(v []string)`

SetContactIDs sets ContactIDs field to given value.

### HasContactIDs

`func (o *OrmCosellReferral) HasContactIDs() bool`

HasContactIDs returns a boolean if a field has been set.

### GetCreationRetryCount

`func (o *OrmCosellReferral) GetCreationRetryCount() int32`

GetCreationRetryCount returns the CreationRetryCount field if non-nil, zero value otherwise.

### GetCreationRetryCountOk

`func (o *OrmCosellReferral) GetCreationRetryCountOk() (*int32, bool)`

GetCreationRetryCountOk returns a tuple with the CreationRetryCount field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCreationRetryCount

`func (o *OrmCosellReferral) SetCreationRetryCount(v int32)`

SetCreationRetryCount sets CreationRetryCount field to given value.

### HasCreationRetryCount

`func (o *OrmCosellReferral) HasCreationRetryCount() bool`

HasCreationRetryCount returns a boolean if a field has been set.

### GetCreationTime

`func (o *OrmCosellReferral) GetCreationTime() string`

GetCreationTime returns the CreationTime field if non-nil, zero value otherwise.

### GetCreationTimeOk

`func (o *OrmCosellReferral) GetCreationTimeOk() (*string, bool)`

GetCreationTimeOk returns a tuple with the CreationTime field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCreationTime

`func (o *OrmCosellReferral) SetCreationTime(v string)`

SetCreationTime sets CreationTime field to given value.

### HasCreationTime

`func (o *OrmCosellReferral) HasCreationTime() bool`

HasCreationTime returns a boolean if a field has been set.

### GetDirection

`func (o *OrmCosellReferral) GetDirection() CosellreferralDirection`

GetDirection returns the Direction field if non-nil, zero value otherwise.

### GetDirectionOk

`func (o *OrmCosellReferral) GetDirectionOk() (*CosellreferralDirection, bool)`

GetDirectionOk returns a tuple with the Direction field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDirection

`func (o *OrmCosellReferral) SetDirection(v CosellreferralDirection)`

SetDirection sets Direction field to given value.

### HasDirection

`func (o *OrmCosellReferral) HasDirection() bool`

HasDirection returns a boolean if a field has been set.

### GetDynamics365OpportunityId

`func (o *OrmCosellReferral) GetDynamics365OpportunityId() string`

GetDynamics365OpportunityId returns the Dynamics365OpportunityId field if non-nil, zero value otherwise.

### GetDynamics365OpportunityIdOk

`func (o *OrmCosellReferral) GetDynamics365OpportunityIdOk() (*string, bool)`

GetDynamics365OpportunityIdOk returns a tuple with the Dynamics365OpportunityId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDynamics365OpportunityId

`func (o *OrmCosellReferral) SetDynamics365OpportunityId(v string)`

SetDynamics365OpportunityId sets Dynamics365OpportunityId field to given value.

### HasDynamics365OpportunityId

`func (o *OrmCosellReferral) HasDynamics365OpportunityId() bool`

HasDynamics365OpportunityId returns a boolean if a field has been set.

### GetErrorMessages

`func (o *OrmCosellReferral) GetErrorMessages() []string`

GetErrorMessages returns the ErrorMessages field if non-nil, zero value otherwise.

### GetErrorMessagesOk

`func (o *OrmCosellReferral) GetErrorMessagesOk() (*[]string, bool)`

GetErrorMessagesOk returns a tuple with the ErrorMessages field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetErrorMessages

`func (o *OrmCosellReferral) SetErrorMessages(v []string)`

SetErrorMessages sets ErrorMessages field to given value.

### HasErrorMessages

`func (o *OrmCosellReferral) HasErrorMessages() bool`

HasErrorMessages returns a boolean if a field has been set.

### GetExternalCreationTime

`func (o *OrmCosellReferral) GetExternalCreationTime() string`

GetExternalCreationTime returns the ExternalCreationTime field if non-nil, zero value otherwise.

### GetExternalCreationTimeOk

`func (o *OrmCosellReferral) GetExternalCreationTimeOk() (*string, bool)`

GetExternalCreationTimeOk returns a tuple with the ExternalCreationTime field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetExternalCreationTime

`func (o *OrmCosellReferral) SetExternalCreationTime(v string)`

SetExternalCreationTime sets ExternalCreationTime field to given value.

### HasExternalCreationTime

`func (o *OrmCosellReferral) HasExternalCreationTime() bool`

HasExternalCreationTime returns a boolean if a field has been set.

### GetExternalId

`func (o *OrmCosellReferral) GetExternalId() string`

GetExternalId returns the ExternalId field if non-nil, zero value otherwise.

### GetExternalIdOk

`func (o *OrmCosellReferral) GetExternalIdOk() (*string, bool)`

GetExternalIdOk returns a tuple with the ExternalId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetExternalId

`func (o *OrmCosellReferral) SetExternalId(v string)`

SetExternalId sets ExternalId field to given value.

### HasExternalId

`func (o *OrmCosellReferral) HasExternalId() bool`

HasExternalId returns a boolean if a field has been set.

### GetExternalLastUpdateTime

`func (o *OrmCosellReferral) GetExternalLastUpdateTime() string`

GetExternalLastUpdateTime returns the ExternalLastUpdateTime field if non-nil, zero value otherwise.

### GetExternalLastUpdateTimeOk

`func (o *OrmCosellReferral) GetExternalLastUpdateTimeOk() (*string, bool)`

GetExternalLastUpdateTimeOk returns a tuple with the ExternalLastUpdateTime field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetExternalLastUpdateTime

`func (o *OrmCosellReferral) SetExternalLastUpdateTime(v string)`

SetExternalLastUpdateTime sets ExternalLastUpdateTime field to given value.

### HasExternalLastUpdateTime

`func (o *OrmCosellReferral) HasExternalLastUpdateTime() bool`

HasExternalLastUpdateTime returns a boolean if a field has been set.

### GetHubspotDealId

`func (o *OrmCosellReferral) GetHubspotDealId() string`

GetHubspotDealId returns the HubspotDealId field if non-nil, zero value otherwise.

### GetHubspotDealIdOk

`func (o *OrmCosellReferral) GetHubspotDealIdOk() (*string, bool)`

GetHubspotDealIdOk returns a tuple with the HubspotDealId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetHubspotDealId

`func (o *OrmCosellReferral) SetHubspotDealId(v string)`

SetHubspotDealId sets HubspotDealId field to given value.

### HasHubspotDealId

`func (o *OrmCosellReferral) HasHubspotDealId() bool`

HasHubspotDealId returns a boolean if a field has been set.

### GetId

`func (o *OrmCosellReferral) GetId() string`

GetId returns the Id field if non-nil, zero value otherwise.

### GetIdOk

`func (o *OrmCosellReferral) GetIdOk() (*string, bool)`

GetIdOk returns a tuple with the Id field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetId

`func (o *OrmCosellReferral) SetId(v string)`

SetId sets Id field to given value.

### HasId

`func (o *OrmCosellReferral) HasId() bool`

HasId returns a boolean if a field has been set.

### GetInfo

`func (o *OrmCosellReferral) GetInfo() ReferralInfo`

GetInfo returns the Info field if non-nil, zero value otherwise.

### GetInfoOk

`func (o *OrmCosellReferral) GetInfoOk() (*ReferralInfo, bool)`

GetInfoOk returns a tuple with the Info field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetInfo

`func (o *OrmCosellReferral) SetInfo(v ReferralInfo)`

SetInfo sets Info field to given value.

### HasInfo

`func (o *OrmCosellReferral) HasInfo() bool`

HasInfo returns a boolean if a field has been set.

### GetLastUpdateTime

`func (o *OrmCosellReferral) GetLastUpdateTime() string`

GetLastUpdateTime returns the LastUpdateTime field if non-nil, zero value otherwise.

### GetLastUpdateTimeOk

`func (o *OrmCosellReferral) GetLastUpdateTimeOk() (*string, bool)`

GetLastUpdateTimeOk returns a tuple with the LastUpdateTime field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLastUpdateTime

`func (o *OrmCosellReferral) SetLastUpdateTime(v string)`

SetLastUpdateTime sets LastUpdateTime field to given value.

### HasLastUpdateTime

`func (o *OrmCosellReferral) HasLastUpdateTime() bool`

HasLastUpdateTime returns a boolean if a field has been set.

### GetMetaInfo

`func (o *OrmCosellReferral) GetMetaInfo() ReferralMetaInfo`

GetMetaInfo returns the MetaInfo field if non-nil, zero value otherwise.

### GetMetaInfoOk

`func (o *OrmCosellReferral) GetMetaInfoOk() (*ReferralMetaInfo, bool)`

GetMetaInfoOk returns a tuple with the MetaInfo field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMetaInfo

`func (o *OrmCosellReferral) SetMetaInfo(v ReferralMetaInfo)`

SetMetaInfo sets MetaInfo field to given value.

### HasMetaInfo

`func (o *OrmCosellReferral) HasMetaInfo() bool`

HasMetaInfo returns a boolean if a field has been set.

### GetName

`func (o *OrmCosellReferral) GetName() string`

GetName returns the Name field if non-nil, zero value otherwise.

### GetNameOk

`func (o *OrmCosellReferral) GetNameOk() (*string, bool)`

GetNameOk returns a tuple with the Name field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetName

`func (o *OrmCosellReferral) SetName(v string)`

SetName sets Name field to given value.

### HasName

`func (o *OrmCosellReferral) HasName() bool`

HasName returns a boolean if a field has been set.

### GetOrganizationId

`func (o *OrmCosellReferral) GetOrganizationId() string`

GetOrganizationId returns the OrganizationId field if non-nil, zero value otherwise.

### GetOrganizationIdOk

`func (o *OrmCosellReferral) GetOrganizationIdOk() (*string, bool)`

GetOrganizationIdOk returns a tuple with the OrganizationId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetOrganizationId

`func (o *OrmCosellReferral) SetOrganizationId(v string)`

SetOrganizationId sets OrganizationId field to given value.

### HasOrganizationId

`func (o *OrmCosellReferral) HasOrganizationId() bool`

HasOrganizationId returns a boolean if a field has been set.

### GetPartner

`func (o *OrmCosellReferral) GetPartner() CosellreferralPartner`

GetPartner returns the Partner field if non-nil, zero value otherwise.

### GetPartnerOk

`func (o *OrmCosellReferral) GetPartnerOk() (*CosellreferralPartner, bool)`

GetPartnerOk returns a tuple with the Partner field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPartner

`func (o *OrmCosellReferral) SetPartner(v CosellreferralPartner)`

SetPartner sets Partner field to given value.

### HasPartner

`func (o *OrmCosellReferral) HasPartner() bool`

HasPartner returns a boolean if a field has been set.

### GetPartnerId

`func (o *OrmCosellReferral) GetPartnerId() string`

GetPartnerId returns the PartnerId field if non-nil, zero value otherwise.

### GetPartnerIdOk

`func (o *OrmCosellReferral) GetPartnerIdOk() (*string, bool)`

GetPartnerIdOk returns a tuple with the PartnerId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPartnerId

`func (o *OrmCosellReferral) SetPartnerId(v string)`

SetPartnerId sets PartnerId field to given value.

### HasPartnerId

`func (o *OrmCosellReferral) HasPartnerId() bool`

HasPartnerId returns a boolean if a field has been set.

### GetPartnerStatus

`func (o *OrmCosellReferral) GetPartnerStatus() string`

GetPartnerStatus returns the PartnerStatus field if non-nil, zero value otherwise.

### GetPartnerStatusOk

`func (o *OrmCosellReferral) GetPartnerStatusOk() (*string, bool)`

GetPartnerStatusOk returns a tuple with the PartnerStatus field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPartnerStatus

`func (o *OrmCosellReferral) SetPartnerStatus(v string)`

SetPartnerStatus sets PartnerStatus field to given value.

### HasPartnerStatus

`func (o *OrmCosellReferral) HasPartnerStatus() bool`

HasPartnerStatus returns a boolean if a field has been set.

### GetSalesforceAccountId

`func (o *OrmCosellReferral) GetSalesforceAccountId() string`

GetSalesforceAccountId returns the SalesforceAccountId field if non-nil, zero value otherwise.

### GetSalesforceAccountIdOk

`func (o *OrmCosellReferral) GetSalesforceAccountIdOk() (*string, bool)`

GetSalesforceAccountIdOk returns a tuple with the SalesforceAccountId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSalesforceAccountId

`func (o *OrmCosellReferral) SetSalesforceAccountId(v string)`

SetSalesforceAccountId sets SalesforceAccountId field to given value.

### HasSalesforceAccountId

`func (o *OrmCosellReferral) HasSalesforceAccountId() bool`

HasSalesforceAccountId returns a boolean if a field has been set.

### GetSalesforceOpportunityId

`func (o *OrmCosellReferral) GetSalesforceOpportunityId() string`

GetSalesforceOpportunityId returns the SalesforceOpportunityId field if non-nil, zero value otherwise.

### GetSalesforceOpportunityIdOk

`func (o *OrmCosellReferral) GetSalesforceOpportunityIdOk() (*string, bool)`

GetSalesforceOpportunityIdOk returns a tuple with the SalesforceOpportunityId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSalesforceOpportunityId

`func (o *OrmCosellReferral) SetSalesforceOpportunityId(v string)`

SetSalesforceOpportunityId sets SalesforceOpportunityId field to given value.

### HasSalesforceOpportunityId

`func (o *OrmCosellReferral) HasSalesforceOpportunityId() bool`

HasSalesforceOpportunityId returns a boolean if a field has been set.

### GetSalesforceReferralId

`func (o *OrmCosellReferral) GetSalesforceReferralId() string`

GetSalesforceReferralId returns the SalesforceReferralId field if non-nil, zero value otherwise.

### GetSalesforceReferralIdOk

`func (o *OrmCosellReferral) GetSalesforceReferralIdOk() (*string, bool)`

GetSalesforceReferralIdOk returns a tuple with the SalesforceReferralId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSalesforceReferralId

`func (o *OrmCosellReferral) SetSalesforceReferralId(v string)`

SetSalesforceReferralId sets SalesforceReferralId field to given value.

### HasSalesforceReferralId

`func (o *OrmCosellReferral) HasSalesforceReferralId() bool`

HasSalesforceReferralId returns a boolean if a field has been set.

### GetSourceLeadId

`func (o *OrmCosellReferral) GetSourceLeadId() string`

GetSourceLeadId returns the SourceLeadId field if non-nil, zero value otherwise.

### GetSourceLeadIdOk

`func (o *OrmCosellReferral) GetSourceLeadIdOk() (*string, bool)`

GetSourceLeadIdOk returns a tuple with the SourceLeadId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSourceLeadId

`func (o *OrmCosellReferral) SetSourceLeadId(v string)`

SetSourceLeadId sets SourceLeadId field to given value.

### HasSourceLeadId

`func (o *OrmCosellReferral) HasSourceLeadId() bool`

HasSourceLeadId returns a boolean if a field has been set.

### GetStage

`func (o *OrmCosellReferral) GetStage() string`

GetStage returns the Stage field if non-nil, zero value otherwise.

### GetStageOk

`func (o *OrmCosellReferral) GetStageOk() (*string, bool)`

GetStageOk returns a tuple with the Stage field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetStage

`func (o *OrmCosellReferral) SetStage(v string)`

SetStage sets Stage field to given value.

### HasStage

`func (o *OrmCosellReferral) HasStage() bool`

HasStage returns a boolean if a field has been set.

### GetStatus

`func (o *OrmCosellReferral) GetStatus() string`

GetStatus returns the Status field if non-nil, zero value otherwise.

### GetStatusOk

`func (o *OrmCosellReferral) GetStatusOk() (*string, bool)`

GetStatusOk returns a tuple with the Status field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetStatus

`func (o *OrmCosellReferral) SetStatus(v string)`

SetStatus sets Status field to given value.

### HasStatus

`func (o *OrmCosellReferral) HasStatus() bool`

HasStatus returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


