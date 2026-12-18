# IdentityConctactInfo

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**CompanyLocation** | Pointer to **string** |  | [optional] 
**CompanyName** | Pointer to **string** |  | [optional] 
**CosellPartnerMetrics** | Pointer to [**CosellPartnerContactMetrics**](CosellPartnerContactMetrics.md) | CosellPartnerMetrics holds computed metrics for partner contacts (AWS PDMs, Azure PMs, GCP contacts). Only populated for contacts with tags containing \&quot;partner\&quot;. | [optional] 
**Country** | Pointer to **string** | Country is the contact&#39;s direct country. AWS checkout supplies an ISO alpha-3 code. | [optional] 
**EnrichedContactInfo** | Pointer to [**CompanyContact**](CompanyContact.md) | Enriched contact information from enrichment service | [optional] 
**LastModifiedBy** | Pointer to **string** |  | [optional] 
**Partner** | Pointer to [**Partner**](Partner.md) |  | [optional] 
**PhoneNumber** | Pointer to **string** |  | [optional] 
**Role** | Pointer to **string** |  | [optional] 
**SalesforceAccountIds** | Pointer to **[]string** | SalesforceAccountIDs and SalesforceOpportunityIDs are the Salesforce Accounts and Opportunities this contact was added to from that record&#39;s contact panel, which then lists them. Each CRM&#39;s records go under keys of their own. | [optional] 
**SalesforceOpportunityIds** | Pointer to **[]string** |  | [optional] 
**Sources** | Pointer to **[]string** | Sources records how Suger learned of this contact (ContactSource* values). It is an append-only set: writers add a value only when absent through AddContactSource, a targeted jsonb_set on this key, and never replace or remove values. Unrelated to CosellPartnerMetrics.Source, which is a co-sell field. | [optional] 

## Methods

### NewIdentityConctactInfo

`func NewIdentityConctactInfo() *IdentityConctactInfo`

NewIdentityConctactInfo instantiates a new IdentityConctactInfo object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewIdentityConctactInfoWithDefaults

`func NewIdentityConctactInfoWithDefaults() *IdentityConctactInfo`

NewIdentityConctactInfoWithDefaults instantiates a new IdentityConctactInfo object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetCompanyLocation

`func (o *IdentityConctactInfo) GetCompanyLocation() string`

GetCompanyLocation returns the CompanyLocation field if non-nil, zero value otherwise.

### GetCompanyLocationOk

`func (o *IdentityConctactInfo) GetCompanyLocationOk() (*string, bool)`

GetCompanyLocationOk returns a tuple with the CompanyLocation field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCompanyLocation

`func (o *IdentityConctactInfo) SetCompanyLocation(v string)`

SetCompanyLocation sets CompanyLocation field to given value.

### HasCompanyLocation

`func (o *IdentityConctactInfo) HasCompanyLocation() bool`

HasCompanyLocation returns a boolean if a field has been set.

### GetCompanyName

`func (o *IdentityConctactInfo) GetCompanyName() string`

GetCompanyName returns the CompanyName field if non-nil, zero value otherwise.

### GetCompanyNameOk

`func (o *IdentityConctactInfo) GetCompanyNameOk() (*string, bool)`

GetCompanyNameOk returns a tuple with the CompanyName field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCompanyName

`func (o *IdentityConctactInfo) SetCompanyName(v string)`

SetCompanyName sets CompanyName field to given value.

### HasCompanyName

`func (o *IdentityConctactInfo) HasCompanyName() bool`

HasCompanyName returns a boolean if a field has been set.

### GetCosellPartnerMetrics

`func (o *IdentityConctactInfo) GetCosellPartnerMetrics() CosellPartnerContactMetrics`

GetCosellPartnerMetrics returns the CosellPartnerMetrics field if non-nil, zero value otherwise.

### GetCosellPartnerMetricsOk

`func (o *IdentityConctactInfo) GetCosellPartnerMetricsOk() (*CosellPartnerContactMetrics, bool)`

GetCosellPartnerMetricsOk returns a tuple with the CosellPartnerMetrics field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCosellPartnerMetrics

`func (o *IdentityConctactInfo) SetCosellPartnerMetrics(v CosellPartnerContactMetrics)`

SetCosellPartnerMetrics sets CosellPartnerMetrics field to given value.

### HasCosellPartnerMetrics

`func (o *IdentityConctactInfo) HasCosellPartnerMetrics() bool`

HasCosellPartnerMetrics returns a boolean if a field has been set.

### GetCountry

`func (o *IdentityConctactInfo) GetCountry() string`

GetCountry returns the Country field if non-nil, zero value otherwise.

### GetCountryOk

`func (o *IdentityConctactInfo) GetCountryOk() (*string, bool)`

GetCountryOk returns a tuple with the Country field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCountry

`func (o *IdentityConctactInfo) SetCountry(v string)`

SetCountry sets Country field to given value.

### HasCountry

`func (o *IdentityConctactInfo) HasCountry() bool`

HasCountry returns a boolean if a field has been set.

### GetEnrichedContactInfo

`func (o *IdentityConctactInfo) GetEnrichedContactInfo() CompanyContact`

GetEnrichedContactInfo returns the EnrichedContactInfo field if non-nil, zero value otherwise.

### GetEnrichedContactInfoOk

`func (o *IdentityConctactInfo) GetEnrichedContactInfoOk() (*CompanyContact, bool)`

GetEnrichedContactInfoOk returns a tuple with the EnrichedContactInfo field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetEnrichedContactInfo

`func (o *IdentityConctactInfo) SetEnrichedContactInfo(v CompanyContact)`

SetEnrichedContactInfo sets EnrichedContactInfo field to given value.

### HasEnrichedContactInfo

`func (o *IdentityConctactInfo) HasEnrichedContactInfo() bool`

HasEnrichedContactInfo returns a boolean if a field has been set.

### GetLastModifiedBy

`func (o *IdentityConctactInfo) GetLastModifiedBy() string`

GetLastModifiedBy returns the LastModifiedBy field if non-nil, zero value otherwise.

### GetLastModifiedByOk

`func (o *IdentityConctactInfo) GetLastModifiedByOk() (*string, bool)`

GetLastModifiedByOk returns a tuple with the LastModifiedBy field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLastModifiedBy

`func (o *IdentityConctactInfo) SetLastModifiedBy(v string)`

SetLastModifiedBy sets LastModifiedBy field to given value.

### HasLastModifiedBy

`func (o *IdentityConctactInfo) HasLastModifiedBy() bool`

HasLastModifiedBy returns a boolean if a field has been set.

### GetPartner

`func (o *IdentityConctactInfo) GetPartner() Partner`

GetPartner returns the Partner field if non-nil, zero value otherwise.

### GetPartnerOk

`func (o *IdentityConctactInfo) GetPartnerOk() (*Partner, bool)`

GetPartnerOk returns a tuple with the Partner field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPartner

`func (o *IdentityConctactInfo) SetPartner(v Partner)`

SetPartner sets Partner field to given value.

### HasPartner

`func (o *IdentityConctactInfo) HasPartner() bool`

HasPartner returns a boolean if a field has been set.

### GetPhoneNumber

`func (o *IdentityConctactInfo) GetPhoneNumber() string`

GetPhoneNumber returns the PhoneNumber field if non-nil, zero value otherwise.

### GetPhoneNumberOk

`func (o *IdentityConctactInfo) GetPhoneNumberOk() (*string, bool)`

GetPhoneNumberOk returns a tuple with the PhoneNumber field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPhoneNumber

`func (o *IdentityConctactInfo) SetPhoneNumber(v string)`

SetPhoneNumber sets PhoneNumber field to given value.

### HasPhoneNumber

`func (o *IdentityConctactInfo) HasPhoneNumber() bool`

HasPhoneNumber returns a boolean if a field has been set.

### GetRole

`func (o *IdentityConctactInfo) GetRole() string`

GetRole returns the Role field if non-nil, zero value otherwise.

### GetRoleOk

`func (o *IdentityConctactInfo) GetRoleOk() (*string, bool)`

GetRoleOk returns a tuple with the Role field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRole

`func (o *IdentityConctactInfo) SetRole(v string)`

SetRole sets Role field to given value.

### HasRole

`func (o *IdentityConctactInfo) HasRole() bool`

HasRole returns a boolean if a field has been set.

### GetSalesforceAccountIds

`func (o *IdentityConctactInfo) GetSalesforceAccountIds() []string`

GetSalesforceAccountIds returns the SalesforceAccountIds field if non-nil, zero value otherwise.

### GetSalesforceAccountIdsOk

`func (o *IdentityConctactInfo) GetSalesforceAccountIdsOk() (*[]string, bool)`

GetSalesforceAccountIdsOk returns a tuple with the SalesforceAccountIds field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSalesforceAccountIds

`func (o *IdentityConctactInfo) SetSalesforceAccountIds(v []string)`

SetSalesforceAccountIds sets SalesforceAccountIds field to given value.

### HasSalesforceAccountIds

`func (o *IdentityConctactInfo) HasSalesforceAccountIds() bool`

HasSalesforceAccountIds returns a boolean if a field has been set.

### GetSalesforceOpportunityIds

`func (o *IdentityConctactInfo) GetSalesforceOpportunityIds() []string`

GetSalesforceOpportunityIds returns the SalesforceOpportunityIds field if non-nil, zero value otherwise.

### GetSalesforceOpportunityIdsOk

`func (o *IdentityConctactInfo) GetSalesforceOpportunityIdsOk() (*[]string, bool)`

GetSalesforceOpportunityIdsOk returns a tuple with the SalesforceOpportunityIds field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSalesforceOpportunityIds

`func (o *IdentityConctactInfo) SetSalesforceOpportunityIds(v []string)`

SetSalesforceOpportunityIds sets SalesforceOpportunityIds field to given value.

### HasSalesforceOpportunityIds

`func (o *IdentityConctactInfo) HasSalesforceOpportunityIds() bool`

HasSalesforceOpportunityIds returns a boolean if a field has been set.

### GetSources

`func (o *IdentityConctactInfo) GetSources() []string`

GetSources returns the Sources field if non-nil, zero value otherwise.

### GetSourcesOk

`func (o *IdentityConctactInfo) GetSourcesOk() (*[]string, bool)`

GetSourcesOk returns a tuple with the Sources field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSources

`func (o *IdentityConctactInfo) SetSources(v []string)`

SetSources sets Sources field to given value.

### HasSources

`func (o *IdentityConctactInfo) HasSources() bool`

HasSources returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


