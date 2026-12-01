# OrmFundingApplication

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**ApprovalInfo** | Pointer to [**ApprovalInfo**](ApprovalInfo.md) | ApprovalInfo holds the value of the \&quot;approval_info\&quot; field. | [optional] 
**CreationTime** | Pointer to **string** | CreationTime holds the value of the \&quot;creation_time\&quot; field. | [optional] 
**ErrorMessages** | Pointer to **[]string** | ErrorMessages holds the value of the \&quot;error_messages\&quot; field. | [optional] 
**ExternalId** | Pointer to **string** | ExternalID holds the value of the \&quot;external_id\&quot; field. | [optional] 
**HubspotDealId** | Pointer to **string** | HubspotDealID holds the value of the \&quot;hubspot_deal_id\&quot; field. | [optional] 
**Id** | Pointer to **string** | ID of the ent. | [optional] 
**Info** | Pointer to [**StructsFundingApplicationInfo**](StructsFundingApplicationInfo.md) | Info holds the value of the \&quot;info\&quot; field. | [optional] 
**LastUpdateTime** | Pointer to **string** | LastUpdateTime holds the value of the \&quot;last_update_time\&quot; field. | [optional] 
**OrganizationId** | Pointer to **string** | OrganizationID holds the value of the \&quot;organization_id\&quot; field. | [optional] 
**Partner** | Pointer to [**FundingapplicationPartner**](FundingapplicationPartner.md) | Partner holds the value of the \&quot;partner\&quot; field. | [optional] 
**SalesforceFundingId** | Pointer to **string** | SalesforceFundingID holds the value of the \&quot;salesforce_funding_id\&quot; field. | [optional] 
**SalesforceOpportunityId** | Pointer to **string** | SalesforceOpportunityID holds the value of the \&quot;salesforce_opportunity_id\&quot; field. | [optional] 
**Status** | Pointer to **string** | Status holds the value of the \&quot;status\&quot; field. | [optional] 

## Methods

### NewOrmFundingApplication

`func NewOrmFundingApplication() *OrmFundingApplication`

NewOrmFundingApplication instantiates a new OrmFundingApplication object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewOrmFundingApplicationWithDefaults

`func NewOrmFundingApplicationWithDefaults() *OrmFundingApplication`

NewOrmFundingApplicationWithDefaults instantiates a new OrmFundingApplication object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetApprovalInfo

`func (o *OrmFundingApplication) GetApprovalInfo() ApprovalInfo`

GetApprovalInfo returns the ApprovalInfo field if non-nil, zero value otherwise.

### GetApprovalInfoOk

`func (o *OrmFundingApplication) GetApprovalInfoOk() (*ApprovalInfo, bool)`

GetApprovalInfoOk returns a tuple with the ApprovalInfo field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetApprovalInfo

`func (o *OrmFundingApplication) SetApprovalInfo(v ApprovalInfo)`

SetApprovalInfo sets ApprovalInfo field to given value.

### HasApprovalInfo

`func (o *OrmFundingApplication) HasApprovalInfo() bool`

HasApprovalInfo returns a boolean if a field has been set.

### GetCreationTime

`func (o *OrmFundingApplication) GetCreationTime() string`

GetCreationTime returns the CreationTime field if non-nil, zero value otherwise.

### GetCreationTimeOk

`func (o *OrmFundingApplication) GetCreationTimeOk() (*string, bool)`

GetCreationTimeOk returns a tuple with the CreationTime field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCreationTime

`func (o *OrmFundingApplication) SetCreationTime(v string)`

SetCreationTime sets CreationTime field to given value.

### HasCreationTime

`func (o *OrmFundingApplication) HasCreationTime() bool`

HasCreationTime returns a boolean if a field has been set.

### GetErrorMessages

`func (o *OrmFundingApplication) GetErrorMessages() []string`

GetErrorMessages returns the ErrorMessages field if non-nil, zero value otherwise.

### GetErrorMessagesOk

`func (o *OrmFundingApplication) GetErrorMessagesOk() (*[]string, bool)`

GetErrorMessagesOk returns a tuple with the ErrorMessages field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetErrorMessages

`func (o *OrmFundingApplication) SetErrorMessages(v []string)`

SetErrorMessages sets ErrorMessages field to given value.

### HasErrorMessages

`func (o *OrmFundingApplication) HasErrorMessages() bool`

HasErrorMessages returns a boolean if a field has been set.

### GetExternalId

`func (o *OrmFundingApplication) GetExternalId() string`

GetExternalId returns the ExternalId field if non-nil, zero value otherwise.

### GetExternalIdOk

`func (o *OrmFundingApplication) GetExternalIdOk() (*string, bool)`

GetExternalIdOk returns a tuple with the ExternalId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetExternalId

`func (o *OrmFundingApplication) SetExternalId(v string)`

SetExternalId sets ExternalId field to given value.

### HasExternalId

`func (o *OrmFundingApplication) HasExternalId() bool`

HasExternalId returns a boolean if a field has been set.

### GetHubspotDealId

`func (o *OrmFundingApplication) GetHubspotDealId() string`

GetHubspotDealId returns the HubspotDealId field if non-nil, zero value otherwise.

### GetHubspotDealIdOk

`func (o *OrmFundingApplication) GetHubspotDealIdOk() (*string, bool)`

GetHubspotDealIdOk returns a tuple with the HubspotDealId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetHubspotDealId

`func (o *OrmFundingApplication) SetHubspotDealId(v string)`

SetHubspotDealId sets HubspotDealId field to given value.

### HasHubspotDealId

`func (o *OrmFundingApplication) HasHubspotDealId() bool`

HasHubspotDealId returns a boolean if a field has been set.

### GetId

`func (o *OrmFundingApplication) GetId() string`

GetId returns the Id field if non-nil, zero value otherwise.

### GetIdOk

`func (o *OrmFundingApplication) GetIdOk() (*string, bool)`

GetIdOk returns a tuple with the Id field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetId

`func (o *OrmFundingApplication) SetId(v string)`

SetId sets Id field to given value.

### HasId

`func (o *OrmFundingApplication) HasId() bool`

HasId returns a boolean if a field has been set.

### GetInfo

`func (o *OrmFundingApplication) GetInfo() StructsFundingApplicationInfo`

GetInfo returns the Info field if non-nil, zero value otherwise.

### GetInfoOk

`func (o *OrmFundingApplication) GetInfoOk() (*StructsFundingApplicationInfo, bool)`

GetInfoOk returns a tuple with the Info field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetInfo

`func (o *OrmFundingApplication) SetInfo(v StructsFundingApplicationInfo)`

SetInfo sets Info field to given value.

### HasInfo

`func (o *OrmFundingApplication) HasInfo() bool`

HasInfo returns a boolean if a field has been set.

### GetLastUpdateTime

`func (o *OrmFundingApplication) GetLastUpdateTime() string`

GetLastUpdateTime returns the LastUpdateTime field if non-nil, zero value otherwise.

### GetLastUpdateTimeOk

`func (o *OrmFundingApplication) GetLastUpdateTimeOk() (*string, bool)`

GetLastUpdateTimeOk returns a tuple with the LastUpdateTime field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLastUpdateTime

`func (o *OrmFundingApplication) SetLastUpdateTime(v string)`

SetLastUpdateTime sets LastUpdateTime field to given value.

### HasLastUpdateTime

`func (o *OrmFundingApplication) HasLastUpdateTime() bool`

HasLastUpdateTime returns a boolean if a field has been set.

### GetOrganizationId

`func (o *OrmFundingApplication) GetOrganizationId() string`

GetOrganizationId returns the OrganizationId field if non-nil, zero value otherwise.

### GetOrganizationIdOk

`func (o *OrmFundingApplication) GetOrganizationIdOk() (*string, bool)`

GetOrganizationIdOk returns a tuple with the OrganizationId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetOrganizationId

`func (o *OrmFundingApplication) SetOrganizationId(v string)`

SetOrganizationId sets OrganizationId field to given value.

### HasOrganizationId

`func (o *OrmFundingApplication) HasOrganizationId() bool`

HasOrganizationId returns a boolean if a field has been set.

### GetPartner

`func (o *OrmFundingApplication) GetPartner() FundingapplicationPartner`

GetPartner returns the Partner field if non-nil, zero value otherwise.

### GetPartnerOk

`func (o *OrmFundingApplication) GetPartnerOk() (*FundingapplicationPartner, bool)`

GetPartnerOk returns a tuple with the Partner field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPartner

`func (o *OrmFundingApplication) SetPartner(v FundingapplicationPartner)`

SetPartner sets Partner field to given value.

### HasPartner

`func (o *OrmFundingApplication) HasPartner() bool`

HasPartner returns a boolean if a field has been set.

### GetSalesforceFundingId

`func (o *OrmFundingApplication) GetSalesforceFundingId() string`

GetSalesforceFundingId returns the SalesforceFundingId field if non-nil, zero value otherwise.

### GetSalesforceFundingIdOk

`func (o *OrmFundingApplication) GetSalesforceFundingIdOk() (*string, bool)`

GetSalesforceFundingIdOk returns a tuple with the SalesforceFundingId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSalesforceFundingId

`func (o *OrmFundingApplication) SetSalesforceFundingId(v string)`

SetSalesforceFundingId sets SalesforceFundingId field to given value.

### HasSalesforceFundingId

`func (o *OrmFundingApplication) HasSalesforceFundingId() bool`

HasSalesforceFundingId returns a boolean if a field has been set.

### GetSalesforceOpportunityId

`func (o *OrmFundingApplication) GetSalesforceOpportunityId() string`

GetSalesforceOpportunityId returns the SalesforceOpportunityId field if non-nil, zero value otherwise.

### GetSalesforceOpportunityIdOk

`func (o *OrmFundingApplication) GetSalesforceOpportunityIdOk() (*string, bool)`

GetSalesforceOpportunityIdOk returns a tuple with the SalesforceOpportunityId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSalesforceOpportunityId

`func (o *OrmFundingApplication) SetSalesforceOpportunityId(v string)`

SetSalesforceOpportunityId sets SalesforceOpportunityId field to given value.

### HasSalesforceOpportunityId

`func (o *OrmFundingApplication) HasSalesforceOpportunityId() bool`

HasSalesforceOpportunityId returns a boolean if a field has been set.

### GetStatus

`func (o *OrmFundingApplication) GetStatus() string`

GetStatus returns the Status field if non-nil, zero value otherwise.

### GetStatusOk

`func (o *OrmFundingApplication) GetStatusOk() (*string, bool)`

GetStatusOk returns a tuple with the Status field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetStatus

`func (o *OrmFundingApplication) SetStatus(v string)`

SetStatus sets Status field to given value.

### HasStatus

`func (o *OrmFundingApplication) HasStatus() bool`

HasStatus returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


