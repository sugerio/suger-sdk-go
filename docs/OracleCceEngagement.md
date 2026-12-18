# OracleCceEngagement

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Audit** | Pointer to [**OracleCceAudit**](OracleCceAudit.md) |  | [optional] 
**CceStatus** | Pointer to [**OracleCceStatus**](OracleCceStatus.md) |  | [optional] 
**CommercialLines** | Pointer to [**[]OracleCceCommercialLine**](OracleCceCommercialLine.md) |  | [optional] 
**Contacts** | Pointer to [**[]OracleCceContact**](OracleCceContact.md) |  | [optional] 
**Customer** | Pointer to [**OracleCceCustomer**](OracleCceCustomer.md) |  | [optional] 
**EngagementCategory** | Pointer to **string** |  | [optional] 
**EngagementId** | Pointer to **string** |  | [optional] 
**EngagementName** | Pointer to **string** |  | [optional] 
**EstimatedCloseDate** | Pointer to **string** |  | [optional] 
**IntegrationProvider** | Pointer to **string** |  | [optional] 
**PartnerProgram** | Pointer to **string** |  | [optional] 
**PartnerStatus** | Pointer to [**OracleCceStatus**](OracleCceStatus.md) |  | [optional] 
**PrimaryPartnerName** | Pointer to **string** |  | [optional] 
**References** | Pointer to [**[]OracleCceReference**](OracleCceReference.md) |  | [optional] 
**Sharing** | Pointer to [**OracleCceSharing**](OracleCceSharing.md) |  | [optional] 

## Methods

### NewOracleCceEngagement

`func NewOracleCceEngagement() *OracleCceEngagement`

NewOracleCceEngagement instantiates a new OracleCceEngagement object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewOracleCceEngagementWithDefaults

`func NewOracleCceEngagementWithDefaults() *OracleCceEngagement`

NewOracleCceEngagementWithDefaults instantiates a new OracleCceEngagement object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetAudit

`func (o *OracleCceEngagement) GetAudit() OracleCceAudit`

GetAudit returns the Audit field if non-nil, zero value otherwise.

### GetAuditOk

`func (o *OracleCceEngagement) GetAuditOk() (*OracleCceAudit, bool)`

GetAuditOk returns a tuple with the Audit field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAudit

`func (o *OracleCceEngagement) SetAudit(v OracleCceAudit)`

SetAudit sets Audit field to given value.

### HasAudit

`func (o *OracleCceEngagement) HasAudit() bool`

HasAudit returns a boolean if a field has been set.

### GetCceStatus

`func (o *OracleCceEngagement) GetCceStatus() OracleCceStatus`

GetCceStatus returns the CceStatus field if non-nil, zero value otherwise.

### GetCceStatusOk

`func (o *OracleCceEngagement) GetCceStatusOk() (*OracleCceStatus, bool)`

GetCceStatusOk returns a tuple with the CceStatus field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCceStatus

`func (o *OracleCceEngagement) SetCceStatus(v OracleCceStatus)`

SetCceStatus sets CceStatus field to given value.

### HasCceStatus

`func (o *OracleCceEngagement) HasCceStatus() bool`

HasCceStatus returns a boolean if a field has been set.

### GetCommercialLines

`func (o *OracleCceEngagement) GetCommercialLines() []OracleCceCommercialLine`

GetCommercialLines returns the CommercialLines field if non-nil, zero value otherwise.

### GetCommercialLinesOk

`func (o *OracleCceEngagement) GetCommercialLinesOk() (*[]OracleCceCommercialLine, bool)`

GetCommercialLinesOk returns a tuple with the CommercialLines field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCommercialLines

`func (o *OracleCceEngagement) SetCommercialLines(v []OracleCceCommercialLine)`

SetCommercialLines sets CommercialLines field to given value.

### HasCommercialLines

`func (o *OracleCceEngagement) HasCommercialLines() bool`

HasCommercialLines returns a boolean if a field has been set.

### GetContacts

`func (o *OracleCceEngagement) GetContacts() []OracleCceContact`

GetContacts returns the Contacts field if non-nil, zero value otherwise.

### GetContactsOk

`func (o *OracleCceEngagement) GetContactsOk() (*[]OracleCceContact, bool)`

GetContactsOk returns a tuple with the Contacts field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetContacts

`func (o *OracleCceEngagement) SetContacts(v []OracleCceContact)`

SetContacts sets Contacts field to given value.

### HasContacts

`func (o *OracleCceEngagement) HasContacts() bool`

HasContacts returns a boolean if a field has been set.

### GetCustomer

`func (o *OracleCceEngagement) GetCustomer() OracleCceCustomer`

GetCustomer returns the Customer field if non-nil, zero value otherwise.

### GetCustomerOk

`func (o *OracleCceEngagement) GetCustomerOk() (*OracleCceCustomer, bool)`

GetCustomerOk returns a tuple with the Customer field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCustomer

`func (o *OracleCceEngagement) SetCustomer(v OracleCceCustomer)`

SetCustomer sets Customer field to given value.

### HasCustomer

`func (o *OracleCceEngagement) HasCustomer() bool`

HasCustomer returns a boolean if a field has been set.

### GetEngagementCategory

`func (o *OracleCceEngagement) GetEngagementCategory() string`

GetEngagementCategory returns the EngagementCategory field if non-nil, zero value otherwise.

### GetEngagementCategoryOk

`func (o *OracleCceEngagement) GetEngagementCategoryOk() (*string, bool)`

GetEngagementCategoryOk returns a tuple with the EngagementCategory field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetEngagementCategory

`func (o *OracleCceEngagement) SetEngagementCategory(v string)`

SetEngagementCategory sets EngagementCategory field to given value.

### HasEngagementCategory

`func (o *OracleCceEngagement) HasEngagementCategory() bool`

HasEngagementCategory returns a boolean if a field has been set.

### GetEngagementId

`func (o *OracleCceEngagement) GetEngagementId() string`

GetEngagementId returns the EngagementId field if non-nil, zero value otherwise.

### GetEngagementIdOk

`func (o *OracleCceEngagement) GetEngagementIdOk() (*string, bool)`

GetEngagementIdOk returns a tuple with the EngagementId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetEngagementId

`func (o *OracleCceEngagement) SetEngagementId(v string)`

SetEngagementId sets EngagementId field to given value.

### HasEngagementId

`func (o *OracleCceEngagement) HasEngagementId() bool`

HasEngagementId returns a boolean if a field has been set.

### GetEngagementName

`func (o *OracleCceEngagement) GetEngagementName() string`

GetEngagementName returns the EngagementName field if non-nil, zero value otherwise.

### GetEngagementNameOk

`func (o *OracleCceEngagement) GetEngagementNameOk() (*string, bool)`

GetEngagementNameOk returns a tuple with the EngagementName field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetEngagementName

`func (o *OracleCceEngagement) SetEngagementName(v string)`

SetEngagementName sets EngagementName field to given value.

### HasEngagementName

`func (o *OracleCceEngagement) HasEngagementName() bool`

HasEngagementName returns a boolean if a field has been set.

### GetEstimatedCloseDate

`func (o *OracleCceEngagement) GetEstimatedCloseDate() string`

GetEstimatedCloseDate returns the EstimatedCloseDate field if non-nil, zero value otherwise.

### GetEstimatedCloseDateOk

`func (o *OracleCceEngagement) GetEstimatedCloseDateOk() (*string, bool)`

GetEstimatedCloseDateOk returns a tuple with the EstimatedCloseDate field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetEstimatedCloseDate

`func (o *OracleCceEngagement) SetEstimatedCloseDate(v string)`

SetEstimatedCloseDate sets EstimatedCloseDate field to given value.

### HasEstimatedCloseDate

`func (o *OracleCceEngagement) HasEstimatedCloseDate() bool`

HasEstimatedCloseDate returns a boolean if a field has been set.

### GetIntegrationProvider

`func (o *OracleCceEngagement) GetIntegrationProvider() string`

GetIntegrationProvider returns the IntegrationProvider field if non-nil, zero value otherwise.

### GetIntegrationProviderOk

`func (o *OracleCceEngagement) GetIntegrationProviderOk() (*string, bool)`

GetIntegrationProviderOk returns a tuple with the IntegrationProvider field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetIntegrationProvider

`func (o *OracleCceEngagement) SetIntegrationProvider(v string)`

SetIntegrationProvider sets IntegrationProvider field to given value.

### HasIntegrationProvider

`func (o *OracleCceEngagement) HasIntegrationProvider() bool`

HasIntegrationProvider returns a boolean if a field has been set.

### GetPartnerProgram

`func (o *OracleCceEngagement) GetPartnerProgram() string`

GetPartnerProgram returns the PartnerProgram field if non-nil, zero value otherwise.

### GetPartnerProgramOk

`func (o *OracleCceEngagement) GetPartnerProgramOk() (*string, bool)`

GetPartnerProgramOk returns a tuple with the PartnerProgram field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPartnerProgram

`func (o *OracleCceEngagement) SetPartnerProgram(v string)`

SetPartnerProgram sets PartnerProgram field to given value.

### HasPartnerProgram

`func (o *OracleCceEngagement) HasPartnerProgram() bool`

HasPartnerProgram returns a boolean if a field has been set.

### GetPartnerStatus

`func (o *OracleCceEngagement) GetPartnerStatus() OracleCceStatus`

GetPartnerStatus returns the PartnerStatus field if non-nil, zero value otherwise.

### GetPartnerStatusOk

`func (o *OracleCceEngagement) GetPartnerStatusOk() (*OracleCceStatus, bool)`

GetPartnerStatusOk returns a tuple with the PartnerStatus field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPartnerStatus

`func (o *OracleCceEngagement) SetPartnerStatus(v OracleCceStatus)`

SetPartnerStatus sets PartnerStatus field to given value.

### HasPartnerStatus

`func (o *OracleCceEngagement) HasPartnerStatus() bool`

HasPartnerStatus returns a boolean if a field has been set.

### GetPrimaryPartnerName

`func (o *OracleCceEngagement) GetPrimaryPartnerName() string`

GetPrimaryPartnerName returns the PrimaryPartnerName field if non-nil, zero value otherwise.

### GetPrimaryPartnerNameOk

`func (o *OracleCceEngagement) GetPrimaryPartnerNameOk() (*string, bool)`

GetPrimaryPartnerNameOk returns a tuple with the PrimaryPartnerName field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPrimaryPartnerName

`func (o *OracleCceEngagement) SetPrimaryPartnerName(v string)`

SetPrimaryPartnerName sets PrimaryPartnerName field to given value.

### HasPrimaryPartnerName

`func (o *OracleCceEngagement) HasPrimaryPartnerName() bool`

HasPrimaryPartnerName returns a boolean if a field has been set.

### GetReferences

`func (o *OracleCceEngagement) GetReferences() []OracleCceReference`

GetReferences returns the References field if non-nil, zero value otherwise.

### GetReferencesOk

`func (o *OracleCceEngagement) GetReferencesOk() (*[]OracleCceReference, bool)`

GetReferencesOk returns a tuple with the References field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetReferences

`func (o *OracleCceEngagement) SetReferences(v []OracleCceReference)`

SetReferences sets References field to given value.

### HasReferences

`func (o *OracleCceEngagement) HasReferences() bool`

HasReferences returns a boolean if a field has been set.

### GetSharing

`func (o *OracleCceEngagement) GetSharing() OracleCceSharing`

GetSharing returns the Sharing field if non-nil, zero value otherwise.

### GetSharingOk

`func (o *OracleCceEngagement) GetSharingOk() (*OracleCceSharing, bool)`

GetSharingOk returns a tuple with the Sharing field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSharing

`func (o *OracleCceEngagement) SetSharing(v OracleCceSharing)`

SetSharing sets Sharing field to given value.

### HasSharing

`func (o *OracleCceEngagement) HasSharing() bool`

HasSharing returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


