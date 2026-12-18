# OracleCceCreateEngagementRequest

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**CommercialLines** | Pointer to [**[]OracleCceCommercialLineInput**](OracleCceCommercialLineInput.md) |  | [optional] 
**Contacts** | Pointer to [**[]OracleCceContactInput**](OracleCceContactInput.md) |  | [optional] 
**Customer** | Pointer to [**OracleCceCustomer**](OracleCceCustomer.md) |  | [optional] 
**EngagementCategory** | Pointer to **string** |  | [optional] 
**EngagementName** | Pointer to **string** |  | [optional] 
**EstimatedCloseDate** | Pointer to **string** | EstimatedCloseDate is a calendar day, YYYY-MM-DD. | [optional] 
**IntegrationProvider** | Pointer to **string** |  | [optional] 
**PartnerProgram** | Pointer to **string** |  | [optional] 
**References** | Pointer to [**[]OracleCceReference**](OracleCceReference.md) |  | [optional] 

## Methods

### NewOracleCceCreateEngagementRequest

`func NewOracleCceCreateEngagementRequest() *OracleCceCreateEngagementRequest`

NewOracleCceCreateEngagementRequest instantiates a new OracleCceCreateEngagementRequest object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewOracleCceCreateEngagementRequestWithDefaults

`func NewOracleCceCreateEngagementRequestWithDefaults() *OracleCceCreateEngagementRequest`

NewOracleCceCreateEngagementRequestWithDefaults instantiates a new OracleCceCreateEngagementRequest object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetCommercialLines

`func (o *OracleCceCreateEngagementRequest) GetCommercialLines() []OracleCceCommercialLineInput`

GetCommercialLines returns the CommercialLines field if non-nil, zero value otherwise.

### GetCommercialLinesOk

`func (o *OracleCceCreateEngagementRequest) GetCommercialLinesOk() (*[]OracleCceCommercialLineInput, bool)`

GetCommercialLinesOk returns a tuple with the CommercialLines field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCommercialLines

`func (o *OracleCceCreateEngagementRequest) SetCommercialLines(v []OracleCceCommercialLineInput)`

SetCommercialLines sets CommercialLines field to given value.

### HasCommercialLines

`func (o *OracleCceCreateEngagementRequest) HasCommercialLines() bool`

HasCommercialLines returns a boolean if a field has been set.

### GetContacts

`func (o *OracleCceCreateEngagementRequest) GetContacts() []OracleCceContactInput`

GetContacts returns the Contacts field if non-nil, zero value otherwise.

### GetContactsOk

`func (o *OracleCceCreateEngagementRequest) GetContactsOk() (*[]OracleCceContactInput, bool)`

GetContactsOk returns a tuple with the Contacts field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetContacts

`func (o *OracleCceCreateEngagementRequest) SetContacts(v []OracleCceContactInput)`

SetContacts sets Contacts field to given value.

### HasContacts

`func (o *OracleCceCreateEngagementRequest) HasContacts() bool`

HasContacts returns a boolean if a field has been set.

### GetCustomer

`func (o *OracleCceCreateEngagementRequest) GetCustomer() OracleCceCustomer`

GetCustomer returns the Customer field if non-nil, zero value otherwise.

### GetCustomerOk

`func (o *OracleCceCreateEngagementRequest) GetCustomerOk() (*OracleCceCustomer, bool)`

GetCustomerOk returns a tuple with the Customer field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCustomer

`func (o *OracleCceCreateEngagementRequest) SetCustomer(v OracleCceCustomer)`

SetCustomer sets Customer field to given value.

### HasCustomer

`func (o *OracleCceCreateEngagementRequest) HasCustomer() bool`

HasCustomer returns a boolean if a field has been set.

### GetEngagementCategory

`func (o *OracleCceCreateEngagementRequest) GetEngagementCategory() string`

GetEngagementCategory returns the EngagementCategory field if non-nil, zero value otherwise.

### GetEngagementCategoryOk

`func (o *OracleCceCreateEngagementRequest) GetEngagementCategoryOk() (*string, bool)`

GetEngagementCategoryOk returns a tuple with the EngagementCategory field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetEngagementCategory

`func (o *OracleCceCreateEngagementRequest) SetEngagementCategory(v string)`

SetEngagementCategory sets EngagementCategory field to given value.

### HasEngagementCategory

`func (o *OracleCceCreateEngagementRequest) HasEngagementCategory() bool`

HasEngagementCategory returns a boolean if a field has been set.

### GetEngagementName

`func (o *OracleCceCreateEngagementRequest) GetEngagementName() string`

GetEngagementName returns the EngagementName field if non-nil, zero value otherwise.

### GetEngagementNameOk

`func (o *OracleCceCreateEngagementRequest) GetEngagementNameOk() (*string, bool)`

GetEngagementNameOk returns a tuple with the EngagementName field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetEngagementName

`func (o *OracleCceCreateEngagementRequest) SetEngagementName(v string)`

SetEngagementName sets EngagementName field to given value.

### HasEngagementName

`func (o *OracleCceCreateEngagementRequest) HasEngagementName() bool`

HasEngagementName returns a boolean if a field has been set.

### GetEstimatedCloseDate

`func (o *OracleCceCreateEngagementRequest) GetEstimatedCloseDate() string`

GetEstimatedCloseDate returns the EstimatedCloseDate field if non-nil, zero value otherwise.

### GetEstimatedCloseDateOk

`func (o *OracleCceCreateEngagementRequest) GetEstimatedCloseDateOk() (*string, bool)`

GetEstimatedCloseDateOk returns a tuple with the EstimatedCloseDate field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetEstimatedCloseDate

`func (o *OracleCceCreateEngagementRequest) SetEstimatedCloseDate(v string)`

SetEstimatedCloseDate sets EstimatedCloseDate field to given value.

### HasEstimatedCloseDate

`func (o *OracleCceCreateEngagementRequest) HasEstimatedCloseDate() bool`

HasEstimatedCloseDate returns a boolean if a field has been set.

### GetIntegrationProvider

`func (o *OracleCceCreateEngagementRequest) GetIntegrationProvider() string`

GetIntegrationProvider returns the IntegrationProvider field if non-nil, zero value otherwise.

### GetIntegrationProviderOk

`func (o *OracleCceCreateEngagementRequest) GetIntegrationProviderOk() (*string, bool)`

GetIntegrationProviderOk returns a tuple with the IntegrationProvider field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetIntegrationProvider

`func (o *OracleCceCreateEngagementRequest) SetIntegrationProvider(v string)`

SetIntegrationProvider sets IntegrationProvider field to given value.

### HasIntegrationProvider

`func (o *OracleCceCreateEngagementRequest) HasIntegrationProvider() bool`

HasIntegrationProvider returns a boolean if a field has been set.

### GetPartnerProgram

`func (o *OracleCceCreateEngagementRequest) GetPartnerProgram() string`

GetPartnerProgram returns the PartnerProgram field if non-nil, zero value otherwise.

### GetPartnerProgramOk

`func (o *OracleCceCreateEngagementRequest) GetPartnerProgramOk() (*string, bool)`

GetPartnerProgramOk returns a tuple with the PartnerProgram field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPartnerProgram

`func (o *OracleCceCreateEngagementRequest) SetPartnerProgram(v string)`

SetPartnerProgram sets PartnerProgram field to given value.

### HasPartnerProgram

`func (o *OracleCceCreateEngagementRequest) HasPartnerProgram() bool`

HasPartnerProgram returns a boolean if a field has been set.

### GetReferences

`func (o *OracleCceCreateEngagementRequest) GetReferences() []OracleCceReference`

GetReferences returns the References field if non-nil, zero value otherwise.

### GetReferencesOk

`func (o *OracleCceCreateEngagementRequest) GetReferencesOk() (*[]OracleCceReference, bool)`

GetReferencesOk returns a tuple with the References field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetReferences

`func (o *OracleCceCreateEngagementRequest) SetReferences(v []OracleCceReference)`

SetReferences sets References field to given value.

### HasReferences

`func (o *OracleCceCreateEngagementRequest) HasReferences() bool`

HasReferences returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


