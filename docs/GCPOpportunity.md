# GCPOpportunity

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**ApprovedDate** | Pointer to **time.Time** |  | [optional] 
**Authority** | Pointer to **string** |  | [optional] 
**Budget** | Pointer to **string** |  | [optional] 
**CampaignCode** | Pointer to **string** |  | [optional] 
**CloseDate** | Pointer to **time.Time** |  | [optional] 
**CloseDatePushCount** | Pointer to **int32** |  | [optional] 
**Confidential** | Pointer to **bool** |  | [optional] 
**ContractExpiryDate** | Pointer to **time.Time** |  | [optional] 
**ContractLengthMonths** | Pointer to **int32** |  | [optional] 
**ContractVehicle** | Pointer to **string** |  | [optional] 
**CustomerAddressAdministrativeArea** | Pointer to **string** |  | [optional] 
**CustomerAddressLanguageCode** | Pointer to **string** |  | [optional] 
**CustomerAddressLines** | Pointer to **[]string** |  | [optional] 
**CustomerAddressLocality** | Pointer to **string** |  | [optional] 
**CustomerAddressOrganization** | Pointer to **string** |  | [optional] 
**CustomerAddressPostalCode** | Pointer to **string** |  | [optional] 
**CustomerAddressRecipients** | Pointer to **[]string** |  | [optional] 
**CustomerAddressRegionCode** | Pointer to **string** |  | [optional] 
**CustomerAddressRevision** | Pointer to **int32** |  | [optional] 
**CustomerAddressSortingCode** | Pointer to **string** |  | [optional] 
**CustomerAddressSublocality** | Pointer to **string** |  | [optional] 
**CustomerContactEmail** | Pointer to **string** |  | [optional] 
**CustomerContactFamilyName** | Pointer to **string** |  | [optional] 
**CustomerContactGivenName** | Pointer to **string** |  | [optional] 
**CustomerContactPhone** | Pointer to **map[string]interface{}** |  | [optional] 
**CustomerContactRequested** | Pointer to **bool** |  | [optional] 
**CustomerContacts** | Pointer to **[]map[string]interface{}** |  | [optional] 
**CustomerDisplayName** | Pointer to **string** |  | [optional] 
**CustomerDomain** | Pointer to **string** |  | [optional] 
**CustomerEmployeeCount** | Pointer to **int32** |  | [optional] 
**CustomerIndustry** | Pointer to **string** |  | [optional] 
**CustomerOrganizationName** | Pointer to **string** |  | [optional] 
**CustomerRegion** | Pointer to **string** |  | [optional] 
**DealNumber** | Pointer to **string** |  | [optional] 
**DealSize** | Pointer to **map[string]string** |  | [optional] 
**DecisionPhase** | Pointer to **string** |  | [optional] 
**DeliveryModel** | Pointer to **string** |  | [optional] 
**Distributor** | Pointer to **string** |  | [optional] 
**EstimatedCloseDate** | Pointer to **time.Time** |  | [optional] 
**ExtensionsCount** | Pointer to **int32** |  | [optional] 
**GcpCreatedDate** | Pointer to **time.Time** |  | [optional] 
**GcpCreatorEmail** | Pointer to **string** |  | [optional] 
**GcpName** | Pointer to **string** |  | [optional] 
**GcpOwner** | Pointer to **string** |  | [optional] 
**GcpOwnerEmail** | Pointer to **string** |  | [optional] 
**GcpProjectNumbers** | Pointer to **[]string** |  | [optional] 
**GcpSource** | Pointer to **string** |  | [optional] 
**GcpStage** | Pointer to **string** |  | [optional] 
**GcpState** | Pointer to **string** |  | [optional] 
**GcpStateDescription** | Pointer to **string** |  | [optional] 
**GcpUpdatedDate** | Pointer to **time.Time** |  | [optional] 
**GcpWatermark** | Pointer to **float32** |  | [optional] 
**Id** | Pointer to **string** |  | [optional] 
**IncentiveEligibility** | Pointer to **bool** |  | [optional] 
**IncentiveType** | Pointer to **string** |  | [optional] 
**IndirectPartnerEntity** | Pointer to **string** |  | [optional] 
**IsvSolutionConnectDeal** | Pointer to **bool** |  | [optional] 
**LegalLanguageAccepted** | Pointer to **bool** |  | [optional] 
**LostMainReason** | Pointer to **string** |  | [optional] 
**LostReason** | Pointer to **string** |  | [optional] 
**LostRejectedReasonDetails** | Pointer to **string** |  | [optional] 
**MsspDeal** | Pointer to **bool** |  | [optional] 
**Need** | Pointer to **string** |  | [optional] 
**OperationType** | Pointer to **string** |  | [optional] 
**OpportunityAmount** | Pointer to **map[string]string** |  | [optional] 
**OpportunityDescription** | Pointer to **string** |  | [optional] 
**OpportunityDisplayName** | Pointer to **string** |  | [optional] 
**OpportunityLines** | Pointer to **[]map[string]interface{}** |  | [optional] 
**OpportunityTeamMembers** | Pointer to **[]map[string]interface{}** |  | [optional] 
**OpportunityType** | Pointer to **string** |  | [optional] 
**PartnerEntity** | Pointer to **string** |  | [optional] 
**PartnerReadyToClose** | Pointer to **string** |  | [optional] 
**PrmSiteDetails** | Pointer to **string** |  | [optional] 
**ProductCategory** | Pointer to **[]string** |  | [optional] 
**ProductFamily** | Pointer to **[]string** |  | [optional] 
**PublicSector** | Pointer to **bool** |  | [optional] 
**RebateExpirationDate** | Pointer to **time.Time** |  | [optional] 
**RebateExtensions** | Pointer to **[]map[string]interface{}** |  | [optional] 
**SubbillingAccountId** | Pointer to **string** |  | [optional] 
**SubmittedDate** | Pointer to **time.Time** |  | [optional] 
**SupportLevel** | Pointer to **string** |  | [optional] 
**Timeline** | Pointer to **string** |  | [optional] 
**WinLossAdditionalContext** | Pointer to **string** |  | [optional] 
**WinLossProducts** | Pointer to **[]string** |  | [optional] 
**WinMainReason** | Pointer to **string** |  | [optional] 
**WonReason** | Pointer to **string** |  | [optional] 

## Methods

### NewGCPOpportunity

`func NewGCPOpportunity() *GCPOpportunity`

NewGCPOpportunity instantiates a new GCPOpportunity object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewGCPOpportunityWithDefaults

`func NewGCPOpportunityWithDefaults() *GCPOpportunity`

NewGCPOpportunityWithDefaults instantiates a new GCPOpportunity object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetApprovedDate

`func (o *GCPOpportunity) GetApprovedDate() time.Time`

GetApprovedDate returns the ApprovedDate field if non-nil, zero value otherwise.

### GetApprovedDateOk

`func (o *GCPOpportunity) GetApprovedDateOk() (*time.Time, bool)`

GetApprovedDateOk returns a tuple with the ApprovedDate field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetApprovedDate

`func (o *GCPOpportunity) SetApprovedDate(v time.Time)`

SetApprovedDate sets ApprovedDate field to given value.

### HasApprovedDate

`func (o *GCPOpportunity) HasApprovedDate() bool`

HasApprovedDate returns a boolean if a field has been set.

### GetAuthority

`func (o *GCPOpportunity) GetAuthority() string`

GetAuthority returns the Authority field if non-nil, zero value otherwise.

### GetAuthorityOk

`func (o *GCPOpportunity) GetAuthorityOk() (*string, bool)`

GetAuthorityOk returns a tuple with the Authority field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAuthority

`func (o *GCPOpportunity) SetAuthority(v string)`

SetAuthority sets Authority field to given value.

### HasAuthority

`func (o *GCPOpportunity) HasAuthority() bool`

HasAuthority returns a boolean if a field has been set.

### GetBudget

`func (o *GCPOpportunity) GetBudget() string`

GetBudget returns the Budget field if non-nil, zero value otherwise.

### GetBudgetOk

`func (o *GCPOpportunity) GetBudgetOk() (*string, bool)`

GetBudgetOk returns a tuple with the Budget field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetBudget

`func (o *GCPOpportunity) SetBudget(v string)`

SetBudget sets Budget field to given value.

### HasBudget

`func (o *GCPOpportunity) HasBudget() bool`

HasBudget returns a boolean if a field has been set.

### GetCampaignCode

`func (o *GCPOpportunity) GetCampaignCode() string`

GetCampaignCode returns the CampaignCode field if non-nil, zero value otherwise.

### GetCampaignCodeOk

`func (o *GCPOpportunity) GetCampaignCodeOk() (*string, bool)`

GetCampaignCodeOk returns a tuple with the CampaignCode field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCampaignCode

`func (o *GCPOpportunity) SetCampaignCode(v string)`

SetCampaignCode sets CampaignCode field to given value.

### HasCampaignCode

`func (o *GCPOpportunity) HasCampaignCode() bool`

HasCampaignCode returns a boolean if a field has been set.

### GetCloseDate

`func (o *GCPOpportunity) GetCloseDate() time.Time`

GetCloseDate returns the CloseDate field if non-nil, zero value otherwise.

### GetCloseDateOk

`func (o *GCPOpportunity) GetCloseDateOk() (*time.Time, bool)`

GetCloseDateOk returns a tuple with the CloseDate field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCloseDate

`func (o *GCPOpportunity) SetCloseDate(v time.Time)`

SetCloseDate sets CloseDate field to given value.

### HasCloseDate

`func (o *GCPOpportunity) HasCloseDate() bool`

HasCloseDate returns a boolean if a field has been set.

### GetCloseDatePushCount

`func (o *GCPOpportunity) GetCloseDatePushCount() int32`

GetCloseDatePushCount returns the CloseDatePushCount field if non-nil, zero value otherwise.

### GetCloseDatePushCountOk

`func (o *GCPOpportunity) GetCloseDatePushCountOk() (*int32, bool)`

GetCloseDatePushCountOk returns a tuple with the CloseDatePushCount field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCloseDatePushCount

`func (o *GCPOpportunity) SetCloseDatePushCount(v int32)`

SetCloseDatePushCount sets CloseDatePushCount field to given value.

### HasCloseDatePushCount

`func (o *GCPOpportunity) HasCloseDatePushCount() bool`

HasCloseDatePushCount returns a boolean if a field has been set.

### GetConfidential

`func (o *GCPOpportunity) GetConfidential() bool`

GetConfidential returns the Confidential field if non-nil, zero value otherwise.

### GetConfidentialOk

`func (o *GCPOpportunity) GetConfidentialOk() (*bool, bool)`

GetConfidentialOk returns a tuple with the Confidential field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetConfidential

`func (o *GCPOpportunity) SetConfidential(v bool)`

SetConfidential sets Confidential field to given value.

### HasConfidential

`func (o *GCPOpportunity) HasConfidential() bool`

HasConfidential returns a boolean if a field has been set.

### GetContractExpiryDate

`func (o *GCPOpportunity) GetContractExpiryDate() time.Time`

GetContractExpiryDate returns the ContractExpiryDate field if non-nil, zero value otherwise.

### GetContractExpiryDateOk

`func (o *GCPOpportunity) GetContractExpiryDateOk() (*time.Time, bool)`

GetContractExpiryDateOk returns a tuple with the ContractExpiryDate field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetContractExpiryDate

`func (o *GCPOpportunity) SetContractExpiryDate(v time.Time)`

SetContractExpiryDate sets ContractExpiryDate field to given value.

### HasContractExpiryDate

`func (o *GCPOpportunity) HasContractExpiryDate() bool`

HasContractExpiryDate returns a boolean if a field has been set.

### GetContractLengthMonths

`func (o *GCPOpportunity) GetContractLengthMonths() int32`

GetContractLengthMonths returns the ContractLengthMonths field if non-nil, zero value otherwise.

### GetContractLengthMonthsOk

`func (o *GCPOpportunity) GetContractLengthMonthsOk() (*int32, bool)`

GetContractLengthMonthsOk returns a tuple with the ContractLengthMonths field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetContractLengthMonths

`func (o *GCPOpportunity) SetContractLengthMonths(v int32)`

SetContractLengthMonths sets ContractLengthMonths field to given value.

### HasContractLengthMonths

`func (o *GCPOpportunity) HasContractLengthMonths() bool`

HasContractLengthMonths returns a boolean if a field has been set.

### GetContractVehicle

`func (o *GCPOpportunity) GetContractVehicle() string`

GetContractVehicle returns the ContractVehicle field if non-nil, zero value otherwise.

### GetContractVehicleOk

`func (o *GCPOpportunity) GetContractVehicleOk() (*string, bool)`

GetContractVehicleOk returns a tuple with the ContractVehicle field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetContractVehicle

`func (o *GCPOpportunity) SetContractVehicle(v string)`

SetContractVehicle sets ContractVehicle field to given value.

### HasContractVehicle

`func (o *GCPOpportunity) HasContractVehicle() bool`

HasContractVehicle returns a boolean if a field has been set.

### GetCustomerAddressAdministrativeArea

`func (o *GCPOpportunity) GetCustomerAddressAdministrativeArea() string`

GetCustomerAddressAdministrativeArea returns the CustomerAddressAdministrativeArea field if non-nil, zero value otherwise.

### GetCustomerAddressAdministrativeAreaOk

`func (o *GCPOpportunity) GetCustomerAddressAdministrativeAreaOk() (*string, bool)`

GetCustomerAddressAdministrativeAreaOk returns a tuple with the CustomerAddressAdministrativeArea field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCustomerAddressAdministrativeArea

`func (o *GCPOpportunity) SetCustomerAddressAdministrativeArea(v string)`

SetCustomerAddressAdministrativeArea sets CustomerAddressAdministrativeArea field to given value.

### HasCustomerAddressAdministrativeArea

`func (o *GCPOpportunity) HasCustomerAddressAdministrativeArea() bool`

HasCustomerAddressAdministrativeArea returns a boolean if a field has been set.

### GetCustomerAddressLanguageCode

`func (o *GCPOpportunity) GetCustomerAddressLanguageCode() string`

GetCustomerAddressLanguageCode returns the CustomerAddressLanguageCode field if non-nil, zero value otherwise.

### GetCustomerAddressLanguageCodeOk

`func (o *GCPOpportunity) GetCustomerAddressLanguageCodeOk() (*string, bool)`

GetCustomerAddressLanguageCodeOk returns a tuple with the CustomerAddressLanguageCode field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCustomerAddressLanguageCode

`func (o *GCPOpportunity) SetCustomerAddressLanguageCode(v string)`

SetCustomerAddressLanguageCode sets CustomerAddressLanguageCode field to given value.

### HasCustomerAddressLanguageCode

`func (o *GCPOpportunity) HasCustomerAddressLanguageCode() bool`

HasCustomerAddressLanguageCode returns a boolean if a field has been set.

### GetCustomerAddressLines

`func (o *GCPOpportunity) GetCustomerAddressLines() []string`

GetCustomerAddressLines returns the CustomerAddressLines field if non-nil, zero value otherwise.

### GetCustomerAddressLinesOk

`func (o *GCPOpportunity) GetCustomerAddressLinesOk() (*[]string, bool)`

GetCustomerAddressLinesOk returns a tuple with the CustomerAddressLines field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCustomerAddressLines

`func (o *GCPOpportunity) SetCustomerAddressLines(v []string)`

SetCustomerAddressLines sets CustomerAddressLines field to given value.

### HasCustomerAddressLines

`func (o *GCPOpportunity) HasCustomerAddressLines() bool`

HasCustomerAddressLines returns a boolean if a field has been set.

### GetCustomerAddressLocality

`func (o *GCPOpportunity) GetCustomerAddressLocality() string`

GetCustomerAddressLocality returns the CustomerAddressLocality field if non-nil, zero value otherwise.

### GetCustomerAddressLocalityOk

`func (o *GCPOpportunity) GetCustomerAddressLocalityOk() (*string, bool)`

GetCustomerAddressLocalityOk returns a tuple with the CustomerAddressLocality field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCustomerAddressLocality

`func (o *GCPOpportunity) SetCustomerAddressLocality(v string)`

SetCustomerAddressLocality sets CustomerAddressLocality field to given value.

### HasCustomerAddressLocality

`func (o *GCPOpportunity) HasCustomerAddressLocality() bool`

HasCustomerAddressLocality returns a boolean if a field has been set.

### GetCustomerAddressOrganization

`func (o *GCPOpportunity) GetCustomerAddressOrganization() string`

GetCustomerAddressOrganization returns the CustomerAddressOrganization field if non-nil, zero value otherwise.

### GetCustomerAddressOrganizationOk

`func (o *GCPOpportunity) GetCustomerAddressOrganizationOk() (*string, bool)`

GetCustomerAddressOrganizationOk returns a tuple with the CustomerAddressOrganization field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCustomerAddressOrganization

`func (o *GCPOpportunity) SetCustomerAddressOrganization(v string)`

SetCustomerAddressOrganization sets CustomerAddressOrganization field to given value.

### HasCustomerAddressOrganization

`func (o *GCPOpportunity) HasCustomerAddressOrganization() bool`

HasCustomerAddressOrganization returns a boolean if a field has been set.

### GetCustomerAddressPostalCode

`func (o *GCPOpportunity) GetCustomerAddressPostalCode() string`

GetCustomerAddressPostalCode returns the CustomerAddressPostalCode field if non-nil, zero value otherwise.

### GetCustomerAddressPostalCodeOk

`func (o *GCPOpportunity) GetCustomerAddressPostalCodeOk() (*string, bool)`

GetCustomerAddressPostalCodeOk returns a tuple with the CustomerAddressPostalCode field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCustomerAddressPostalCode

`func (o *GCPOpportunity) SetCustomerAddressPostalCode(v string)`

SetCustomerAddressPostalCode sets CustomerAddressPostalCode field to given value.

### HasCustomerAddressPostalCode

`func (o *GCPOpportunity) HasCustomerAddressPostalCode() bool`

HasCustomerAddressPostalCode returns a boolean if a field has been set.

### GetCustomerAddressRecipients

`func (o *GCPOpportunity) GetCustomerAddressRecipients() []string`

GetCustomerAddressRecipients returns the CustomerAddressRecipients field if non-nil, zero value otherwise.

### GetCustomerAddressRecipientsOk

`func (o *GCPOpportunity) GetCustomerAddressRecipientsOk() (*[]string, bool)`

GetCustomerAddressRecipientsOk returns a tuple with the CustomerAddressRecipients field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCustomerAddressRecipients

`func (o *GCPOpportunity) SetCustomerAddressRecipients(v []string)`

SetCustomerAddressRecipients sets CustomerAddressRecipients field to given value.

### HasCustomerAddressRecipients

`func (o *GCPOpportunity) HasCustomerAddressRecipients() bool`

HasCustomerAddressRecipients returns a boolean if a field has been set.

### GetCustomerAddressRegionCode

`func (o *GCPOpportunity) GetCustomerAddressRegionCode() string`

GetCustomerAddressRegionCode returns the CustomerAddressRegionCode field if non-nil, zero value otherwise.

### GetCustomerAddressRegionCodeOk

`func (o *GCPOpportunity) GetCustomerAddressRegionCodeOk() (*string, bool)`

GetCustomerAddressRegionCodeOk returns a tuple with the CustomerAddressRegionCode field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCustomerAddressRegionCode

`func (o *GCPOpportunity) SetCustomerAddressRegionCode(v string)`

SetCustomerAddressRegionCode sets CustomerAddressRegionCode field to given value.

### HasCustomerAddressRegionCode

`func (o *GCPOpportunity) HasCustomerAddressRegionCode() bool`

HasCustomerAddressRegionCode returns a boolean if a field has been set.

### GetCustomerAddressRevision

`func (o *GCPOpportunity) GetCustomerAddressRevision() int32`

GetCustomerAddressRevision returns the CustomerAddressRevision field if non-nil, zero value otherwise.

### GetCustomerAddressRevisionOk

`func (o *GCPOpportunity) GetCustomerAddressRevisionOk() (*int32, bool)`

GetCustomerAddressRevisionOk returns a tuple with the CustomerAddressRevision field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCustomerAddressRevision

`func (o *GCPOpportunity) SetCustomerAddressRevision(v int32)`

SetCustomerAddressRevision sets CustomerAddressRevision field to given value.

### HasCustomerAddressRevision

`func (o *GCPOpportunity) HasCustomerAddressRevision() bool`

HasCustomerAddressRevision returns a boolean if a field has been set.

### GetCustomerAddressSortingCode

`func (o *GCPOpportunity) GetCustomerAddressSortingCode() string`

GetCustomerAddressSortingCode returns the CustomerAddressSortingCode field if non-nil, zero value otherwise.

### GetCustomerAddressSortingCodeOk

`func (o *GCPOpportunity) GetCustomerAddressSortingCodeOk() (*string, bool)`

GetCustomerAddressSortingCodeOk returns a tuple with the CustomerAddressSortingCode field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCustomerAddressSortingCode

`func (o *GCPOpportunity) SetCustomerAddressSortingCode(v string)`

SetCustomerAddressSortingCode sets CustomerAddressSortingCode field to given value.

### HasCustomerAddressSortingCode

`func (o *GCPOpportunity) HasCustomerAddressSortingCode() bool`

HasCustomerAddressSortingCode returns a boolean if a field has been set.

### GetCustomerAddressSublocality

`func (o *GCPOpportunity) GetCustomerAddressSublocality() string`

GetCustomerAddressSublocality returns the CustomerAddressSublocality field if non-nil, zero value otherwise.

### GetCustomerAddressSublocalityOk

`func (o *GCPOpportunity) GetCustomerAddressSublocalityOk() (*string, bool)`

GetCustomerAddressSublocalityOk returns a tuple with the CustomerAddressSublocality field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCustomerAddressSublocality

`func (o *GCPOpportunity) SetCustomerAddressSublocality(v string)`

SetCustomerAddressSublocality sets CustomerAddressSublocality field to given value.

### HasCustomerAddressSublocality

`func (o *GCPOpportunity) HasCustomerAddressSublocality() bool`

HasCustomerAddressSublocality returns a boolean if a field has been set.

### GetCustomerContactEmail

`func (o *GCPOpportunity) GetCustomerContactEmail() string`

GetCustomerContactEmail returns the CustomerContactEmail field if non-nil, zero value otherwise.

### GetCustomerContactEmailOk

`func (o *GCPOpportunity) GetCustomerContactEmailOk() (*string, bool)`

GetCustomerContactEmailOk returns a tuple with the CustomerContactEmail field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCustomerContactEmail

`func (o *GCPOpportunity) SetCustomerContactEmail(v string)`

SetCustomerContactEmail sets CustomerContactEmail field to given value.

### HasCustomerContactEmail

`func (o *GCPOpportunity) HasCustomerContactEmail() bool`

HasCustomerContactEmail returns a boolean if a field has been set.

### GetCustomerContactFamilyName

`func (o *GCPOpportunity) GetCustomerContactFamilyName() string`

GetCustomerContactFamilyName returns the CustomerContactFamilyName field if non-nil, zero value otherwise.

### GetCustomerContactFamilyNameOk

`func (o *GCPOpportunity) GetCustomerContactFamilyNameOk() (*string, bool)`

GetCustomerContactFamilyNameOk returns a tuple with the CustomerContactFamilyName field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCustomerContactFamilyName

`func (o *GCPOpportunity) SetCustomerContactFamilyName(v string)`

SetCustomerContactFamilyName sets CustomerContactFamilyName field to given value.

### HasCustomerContactFamilyName

`func (o *GCPOpportunity) HasCustomerContactFamilyName() bool`

HasCustomerContactFamilyName returns a boolean if a field has been set.

### GetCustomerContactGivenName

`func (o *GCPOpportunity) GetCustomerContactGivenName() string`

GetCustomerContactGivenName returns the CustomerContactGivenName field if non-nil, zero value otherwise.

### GetCustomerContactGivenNameOk

`func (o *GCPOpportunity) GetCustomerContactGivenNameOk() (*string, bool)`

GetCustomerContactGivenNameOk returns a tuple with the CustomerContactGivenName field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCustomerContactGivenName

`func (o *GCPOpportunity) SetCustomerContactGivenName(v string)`

SetCustomerContactGivenName sets CustomerContactGivenName field to given value.

### HasCustomerContactGivenName

`func (o *GCPOpportunity) HasCustomerContactGivenName() bool`

HasCustomerContactGivenName returns a boolean if a field has been set.

### GetCustomerContactPhone

`func (o *GCPOpportunity) GetCustomerContactPhone() map[string]interface{}`

GetCustomerContactPhone returns the CustomerContactPhone field if non-nil, zero value otherwise.

### GetCustomerContactPhoneOk

`func (o *GCPOpportunity) GetCustomerContactPhoneOk() (*map[string]interface{}, bool)`

GetCustomerContactPhoneOk returns a tuple with the CustomerContactPhone field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCustomerContactPhone

`func (o *GCPOpportunity) SetCustomerContactPhone(v map[string]interface{})`

SetCustomerContactPhone sets CustomerContactPhone field to given value.

### HasCustomerContactPhone

`func (o *GCPOpportunity) HasCustomerContactPhone() bool`

HasCustomerContactPhone returns a boolean if a field has been set.

### GetCustomerContactRequested

`func (o *GCPOpportunity) GetCustomerContactRequested() bool`

GetCustomerContactRequested returns the CustomerContactRequested field if non-nil, zero value otherwise.

### GetCustomerContactRequestedOk

`func (o *GCPOpportunity) GetCustomerContactRequestedOk() (*bool, bool)`

GetCustomerContactRequestedOk returns a tuple with the CustomerContactRequested field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCustomerContactRequested

`func (o *GCPOpportunity) SetCustomerContactRequested(v bool)`

SetCustomerContactRequested sets CustomerContactRequested field to given value.

### HasCustomerContactRequested

`func (o *GCPOpportunity) HasCustomerContactRequested() bool`

HasCustomerContactRequested returns a boolean if a field has been set.

### GetCustomerContacts

`func (o *GCPOpportunity) GetCustomerContacts() []map[string]interface{}`

GetCustomerContacts returns the CustomerContacts field if non-nil, zero value otherwise.

### GetCustomerContactsOk

`func (o *GCPOpportunity) GetCustomerContactsOk() (*[]map[string]interface{}, bool)`

GetCustomerContactsOk returns a tuple with the CustomerContacts field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCustomerContacts

`func (o *GCPOpportunity) SetCustomerContacts(v []map[string]interface{})`

SetCustomerContacts sets CustomerContacts field to given value.

### HasCustomerContacts

`func (o *GCPOpportunity) HasCustomerContacts() bool`

HasCustomerContacts returns a boolean if a field has been set.

### GetCustomerDisplayName

`func (o *GCPOpportunity) GetCustomerDisplayName() string`

GetCustomerDisplayName returns the CustomerDisplayName field if non-nil, zero value otherwise.

### GetCustomerDisplayNameOk

`func (o *GCPOpportunity) GetCustomerDisplayNameOk() (*string, bool)`

GetCustomerDisplayNameOk returns a tuple with the CustomerDisplayName field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCustomerDisplayName

`func (o *GCPOpportunity) SetCustomerDisplayName(v string)`

SetCustomerDisplayName sets CustomerDisplayName field to given value.

### HasCustomerDisplayName

`func (o *GCPOpportunity) HasCustomerDisplayName() bool`

HasCustomerDisplayName returns a boolean if a field has been set.

### GetCustomerDomain

`func (o *GCPOpportunity) GetCustomerDomain() string`

GetCustomerDomain returns the CustomerDomain field if non-nil, zero value otherwise.

### GetCustomerDomainOk

`func (o *GCPOpportunity) GetCustomerDomainOk() (*string, bool)`

GetCustomerDomainOk returns a tuple with the CustomerDomain field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCustomerDomain

`func (o *GCPOpportunity) SetCustomerDomain(v string)`

SetCustomerDomain sets CustomerDomain field to given value.

### HasCustomerDomain

`func (o *GCPOpportunity) HasCustomerDomain() bool`

HasCustomerDomain returns a boolean if a field has been set.

### GetCustomerEmployeeCount

`func (o *GCPOpportunity) GetCustomerEmployeeCount() int32`

GetCustomerEmployeeCount returns the CustomerEmployeeCount field if non-nil, zero value otherwise.

### GetCustomerEmployeeCountOk

`func (o *GCPOpportunity) GetCustomerEmployeeCountOk() (*int32, bool)`

GetCustomerEmployeeCountOk returns a tuple with the CustomerEmployeeCount field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCustomerEmployeeCount

`func (o *GCPOpportunity) SetCustomerEmployeeCount(v int32)`

SetCustomerEmployeeCount sets CustomerEmployeeCount field to given value.

### HasCustomerEmployeeCount

`func (o *GCPOpportunity) HasCustomerEmployeeCount() bool`

HasCustomerEmployeeCount returns a boolean if a field has been set.

### GetCustomerIndustry

`func (o *GCPOpportunity) GetCustomerIndustry() string`

GetCustomerIndustry returns the CustomerIndustry field if non-nil, zero value otherwise.

### GetCustomerIndustryOk

`func (o *GCPOpportunity) GetCustomerIndustryOk() (*string, bool)`

GetCustomerIndustryOk returns a tuple with the CustomerIndustry field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCustomerIndustry

`func (o *GCPOpportunity) SetCustomerIndustry(v string)`

SetCustomerIndustry sets CustomerIndustry field to given value.

### HasCustomerIndustry

`func (o *GCPOpportunity) HasCustomerIndustry() bool`

HasCustomerIndustry returns a boolean if a field has been set.

### GetCustomerOrganizationName

`func (o *GCPOpportunity) GetCustomerOrganizationName() string`

GetCustomerOrganizationName returns the CustomerOrganizationName field if non-nil, zero value otherwise.

### GetCustomerOrganizationNameOk

`func (o *GCPOpportunity) GetCustomerOrganizationNameOk() (*string, bool)`

GetCustomerOrganizationNameOk returns a tuple with the CustomerOrganizationName field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCustomerOrganizationName

`func (o *GCPOpportunity) SetCustomerOrganizationName(v string)`

SetCustomerOrganizationName sets CustomerOrganizationName field to given value.

### HasCustomerOrganizationName

`func (o *GCPOpportunity) HasCustomerOrganizationName() bool`

HasCustomerOrganizationName returns a boolean if a field has been set.

### GetCustomerRegion

`func (o *GCPOpportunity) GetCustomerRegion() string`

GetCustomerRegion returns the CustomerRegion field if non-nil, zero value otherwise.

### GetCustomerRegionOk

`func (o *GCPOpportunity) GetCustomerRegionOk() (*string, bool)`

GetCustomerRegionOk returns a tuple with the CustomerRegion field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCustomerRegion

`func (o *GCPOpportunity) SetCustomerRegion(v string)`

SetCustomerRegion sets CustomerRegion field to given value.

### HasCustomerRegion

`func (o *GCPOpportunity) HasCustomerRegion() bool`

HasCustomerRegion returns a boolean if a field has been set.

### GetDealNumber

`func (o *GCPOpportunity) GetDealNumber() string`

GetDealNumber returns the DealNumber field if non-nil, zero value otherwise.

### GetDealNumberOk

`func (o *GCPOpportunity) GetDealNumberOk() (*string, bool)`

GetDealNumberOk returns a tuple with the DealNumber field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDealNumber

`func (o *GCPOpportunity) SetDealNumber(v string)`

SetDealNumber sets DealNumber field to given value.

### HasDealNumber

`func (o *GCPOpportunity) HasDealNumber() bool`

HasDealNumber returns a boolean if a field has been set.

### GetDealSize

`func (o *GCPOpportunity) GetDealSize() map[string]string`

GetDealSize returns the DealSize field if non-nil, zero value otherwise.

### GetDealSizeOk

`func (o *GCPOpportunity) GetDealSizeOk() (*map[string]string, bool)`

GetDealSizeOk returns a tuple with the DealSize field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDealSize

`func (o *GCPOpportunity) SetDealSize(v map[string]string)`

SetDealSize sets DealSize field to given value.

### HasDealSize

`func (o *GCPOpportunity) HasDealSize() bool`

HasDealSize returns a boolean if a field has been set.

### GetDecisionPhase

`func (o *GCPOpportunity) GetDecisionPhase() string`

GetDecisionPhase returns the DecisionPhase field if non-nil, zero value otherwise.

### GetDecisionPhaseOk

`func (o *GCPOpportunity) GetDecisionPhaseOk() (*string, bool)`

GetDecisionPhaseOk returns a tuple with the DecisionPhase field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDecisionPhase

`func (o *GCPOpportunity) SetDecisionPhase(v string)`

SetDecisionPhase sets DecisionPhase field to given value.

### HasDecisionPhase

`func (o *GCPOpportunity) HasDecisionPhase() bool`

HasDecisionPhase returns a boolean if a field has been set.

### GetDeliveryModel

`func (o *GCPOpportunity) GetDeliveryModel() string`

GetDeliveryModel returns the DeliveryModel field if non-nil, zero value otherwise.

### GetDeliveryModelOk

`func (o *GCPOpportunity) GetDeliveryModelOk() (*string, bool)`

GetDeliveryModelOk returns a tuple with the DeliveryModel field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDeliveryModel

`func (o *GCPOpportunity) SetDeliveryModel(v string)`

SetDeliveryModel sets DeliveryModel field to given value.

### HasDeliveryModel

`func (o *GCPOpportunity) HasDeliveryModel() bool`

HasDeliveryModel returns a boolean if a field has been set.

### GetDistributor

`func (o *GCPOpportunity) GetDistributor() string`

GetDistributor returns the Distributor field if non-nil, zero value otherwise.

### GetDistributorOk

`func (o *GCPOpportunity) GetDistributorOk() (*string, bool)`

GetDistributorOk returns a tuple with the Distributor field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDistributor

`func (o *GCPOpportunity) SetDistributor(v string)`

SetDistributor sets Distributor field to given value.

### HasDistributor

`func (o *GCPOpportunity) HasDistributor() bool`

HasDistributor returns a boolean if a field has been set.

### GetEstimatedCloseDate

`func (o *GCPOpportunity) GetEstimatedCloseDate() time.Time`

GetEstimatedCloseDate returns the EstimatedCloseDate field if non-nil, zero value otherwise.

### GetEstimatedCloseDateOk

`func (o *GCPOpportunity) GetEstimatedCloseDateOk() (*time.Time, bool)`

GetEstimatedCloseDateOk returns a tuple with the EstimatedCloseDate field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetEstimatedCloseDate

`func (o *GCPOpportunity) SetEstimatedCloseDate(v time.Time)`

SetEstimatedCloseDate sets EstimatedCloseDate field to given value.

### HasEstimatedCloseDate

`func (o *GCPOpportunity) HasEstimatedCloseDate() bool`

HasEstimatedCloseDate returns a boolean if a field has been set.

### GetExtensionsCount

`func (o *GCPOpportunity) GetExtensionsCount() int32`

GetExtensionsCount returns the ExtensionsCount field if non-nil, zero value otherwise.

### GetExtensionsCountOk

`func (o *GCPOpportunity) GetExtensionsCountOk() (*int32, bool)`

GetExtensionsCountOk returns a tuple with the ExtensionsCount field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetExtensionsCount

`func (o *GCPOpportunity) SetExtensionsCount(v int32)`

SetExtensionsCount sets ExtensionsCount field to given value.

### HasExtensionsCount

`func (o *GCPOpportunity) HasExtensionsCount() bool`

HasExtensionsCount returns a boolean if a field has been set.

### GetGcpCreatedDate

`func (o *GCPOpportunity) GetGcpCreatedDate() time.Time`

GetGcpCreatedDate returns the GcpCreatedDate field if non-nil, zero value otherwise.

### GetGcpCreatedDateOk

`func (o *GCPOpportunity) GetGcpCreatedDateOk() (*time.Time, bool)`

GetGcpCreatedDateOk returns a tuple with the GcpCreatedDate field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetGcpCreatedDate

`func (o *GCPOpportunity) SetGcpCreatedDate(v time.Time)`

SetGcpCreatedDate sets GcpCreatedDate field to given value.

### HasGcpCreatedDate

`func (o *GCPOpportunity) HasGcpCreatedDate() bool`

HasGcpCreatedDate returns a boolean if a field has been set.

### GetGcpCreatorEmail

`func (o *GCPOpportunity) GetGcpCreatorEmail() string`

GetGcpCreatorEmail returns the GcpCreatorEmail field if non-nil, zero value otherwise.

### GetGcpCreatorEmailOk

`func (o *GCPOpportunity) GetGcpCreatorEmailOk() (*string, bool)`

GetGcpCreatorEmailOk returns a tuple with the GcpCreatorEmail field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetGcpCreatorEmail

`func (o *GCPOpportunity) SetGcpCreatorEmail(v string)`

SetGcpCreatorEmail sets GcpCreatorEmail field to given value.

### HasGcpCreatorEmail

`func (o *GCPOpportunity) HasGcpCreatorEmail() bool`

HasGcpCreatorEmail returns a boolean if a field has been set.

### GetGcpName

`func (o *GCPOpportunity) GetGcpName() string`

GetGcpName returns the GcpName field if non-nil, zero value otherwise.

### GetGcpNameOk

`func (o *GCPOpportunity) GetGcpNameOk() (*string, bool)`

GetGcpNameOk returns a tuple with the GcpName field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetGcpName

`func (o *GCPOpportunity) SetGcpName(v string)`

SetGcpName sets GcpName field to given value.

### HasGcpName

`func (o *GCPOpportunity) HasGcpName() bool`

HasGcpName returns a boolean if a field has been set.

### GetGcpOwner

`func (o *GCPOpportunity) GetGcpOwner() string`

GetGcpOwner returns the GcpOwner field if non-nil, zero value otherwise.

### GetGcpOwnerOk

`func (o *GCPOpportunity) GetGcpOwnerOk() (*string, bool)`

GetGcpOwnerOk returns a tuple with the GcpOwner field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetGcpOwner

`func (o *GCPOpportunity) SetGcpOwner(v string)`

SetGcpOwner sets GcpOwner field to given value.

### HasGcpOwner

`func (o *GCPOpportunity) HasGcpOwner() bool`

HasGcpOwner returns a boolean if a field has been set.

### GetGcpOwnerEmail

`func (o *GCPOpportunity) GetGcpOwnerEmail() string`

GetGcpOwnerEmail returns the GcpOwnerEmail field if non-nil, zero value otherwise.

### GetGcpOwnerEmailOk

`func (o *GCPOpportunity) GetGcpOwnerEmailOk() (*string, bool)`

GetGcpOwnerEmailOk returns a tuple with the GcpOwnerEmail field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetGcpOwnerEmail

`func (o *GCPOpportunity) SetGcpOwnerEmail(v string)`

SetGcpOwnerEmail sets GcpOwnerEmail field to given value.

### HasGcpOwnerEmail

`func (o *GCPOpportunity) HasGcpOwnerEmail() bool`

HasGcpOwnerEmail returns a boolean if a field has been set.

### GetGcpProjectNumbers

`func (o *GCPOpportunity) GetGcpProjectNumbers() []string`

GetGcpProjectNumbers returns the GcpProjectNumbers field if non-nil, zero value otherwise.

### GetGcpProjectNumbersOk

`func (o *GCPOpportunity) GetGcpProjectNumbersOk() (*[]string, bool)`

GetGcpProjectNumbersOk returns a tuple with the GcpProjectNumbers field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetGcpProjectNumbers

`func (o *GCPOpportunity) SetGcpProjectNumbers(v []string)`

SetGcpProjectNumbers sets GcpProjectNumbers field to given value.

### HasGcpProjectNumbers

`func (o *GCPOpportunity) HasGcpProjectNumbers() bool`

HasGcpProjectNumbers returns a boolean if a field has been set.

### GetGcpSource

`func (o *GCPOpportunity) GetGcpSource() string`

GetGcpSource returns the GcpSource field if non-nil, zero value otherwise.

### GetGcpSourceOk

`func (o *GCPOpportunity) GetGcpSourceOk() (*string, bool)`

GetGcpSourceOk returns a tuple with the GcpSource field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetGcpSource

`func (o *GCPOpportunity) SetGcpSource(v string)`

SetGcpSource sets GcpSource field to given value.

### HasGcpSource

`func (o *GCPOpportunity) HasGcpSource() bool`

HasGcpSource returns a boolean if a field has been set.

### GetGcpStage

`func (o *GCPOpportunity) GetGcpStage() string`

GetGcpStage returns the GcpStage field if non-nil, zero value otherwise.

### GetGcpStageOk

`func (o *GCPOpportunity) GetGcpStageOk() (*string, bool)`

GetGcpStageOk returns a tuple with the GcpStage field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetGcpStage

`func (o *GCPOpportunity) SetGcpStage(v string)`

SetGcpStage sets GcpStage field to given value.

### HasGcpStage

`func (o *GCPOpportunity) HasGcpStage() bool`

HasGcpStage returns a boolean if a field has been set.

### GetGcpState

`func (o *GCPOpportunity) GetGcpState() string`

GetGcpState returns the GcpState field if non-nil, zero value otherwise.

### GetGcpStateOk

`func (o *GCPOpportunity) GetGcpStateOk() (*string, bool)`

GetGcpStateOk returns a tuple with the GcpState field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetGcpState

`func (o *GCPOpportunity) SetGcpState(v string)`

SetGcpState sets GcpState field to given value.

### HasGcpState

`func (o *GCPOpportunity) HasGcpState() bool`

HasGcpState returns a boolean if a field has been set.

### GetGcpStateDescription

`func (o *GCPOpportunity) GetGcpStateDescription() string`

GetGcpStateDescription returns the GcpStateDescription field if non-nil, zero value otherwise.

### GetGcpStateDescriptionOk

`func (o *GCPOpportunity) GetGcpStateDescriptionOk() (*string, bool)`

GetGcpStateDescriptionOk returns a tuple with the GcpStateDescription field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetGcpStateDescription

`func (o *GCPOpportunity) SetGcpStateDescription(v string)`

SetGcpStateDescription sets GcpStateDescription field to given value.

### HasGcpStateDescription

`func (o *GCPOpportunity) HasGcpStateDescription() bool`

HasGcpStateDescription returns a boolean if a field has been set.

### GetGcpUpdatedDate

`func (o *GCPOpportunity) GetGcpUpdatedDate() time.Time`

GetGcpUpdatedDate returns the GcpUpdatedDate field if non-nil, zero value otherwise.

### GetGcpUpdatedDateOk

`func (o *GCPOpportunity) GetGcpUpdatedDateOk() (*time.Time, bool)`

GetGcpUpdatedDateOk returns a tuple with the GcpUpdatedDate field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetGcpUpdatedDate

`func (o *GCPOpportunity) SetGcpUpdatedDate(v time.Time)`

SetGcpUpdatedDate sets GcpUpdatedDate field to given value.

### HasGcpUpdatedDate

`func (o *GCPOpportunity) HasGcpUpdatedDate() bool`

HasGcpUpdatedDate returns a boolean if a field has been set.

### GetGcpWatermark

`func (o *GCPOpportunity) GetGcpWatermark() float32`

GetGcpWatermark returns the GcpWatermark field if non-nil, zero value otherwise.

### GetGcpWatermarkOk

`func (o *GCPOpportunity) GetGcpWatermarkOk() (*float32, bool)`

GetGcpWatermarkOk returns a tuple with the GcpWatermark field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetGcpWatermark

`func (o *GCPOpportunity) SetGcpWatermark(v float32)`

SetGcpWatermark sets GcpWatermark field to given value.

### HasGcpWatermark

`func (o *GCPOpportunity) HasGcpWatermark() bool`

HasGcpWatermark returns a boolean if a field has been set.

### GetId

`func (o *GCPOpportunity) GetId() string`

GetId returns the Id field if non-nil, zero value otherwise.

### GetIdOk

`func (o *GCPOpportunity) GetIdOk() (*string, bool)`

GetIdOk returns a tuple with the Id field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetId

`func (o *GCPOpportunity) SetId(v string)`

SetId sets Id field to given value.

### HasId

`func (o *GCPOpportunity) HasId() bool`

HasId returns a boolean if a field has been set.

### GetIncentiveEligibility

`func (o *GCPOpportunity) GetIncentiveEligibility() bool`

GetIncentiveEligibility returns the IncentiveEligibility field if non-nil, zero value otherwise.

### GetIncentiveEligibilityOk

`func (o *GCPOpportunity) GetIncentiveEligibilityOk() (*bool, bool)`

GetIncentiveEligibilityOk returns a tuple with the IncentiveEligibility field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetIncentiveEligibility

`func (o *GCPOpportunity) SetIncentiveEligibility(v bool)`

SetIncentiveEligibility sets IncentiveEligibility field to given value.

### HasIncentiveEligibility

`func (o *GCPOpportunity) HasIncentiveEligibility() bool`

HasIncentiveEligibility returns a boolean if a field has been set.

### GetIncentiveType

`func (o *GCPOpportunity) GetIncentiveType() string`

GetIncentiveType returns the IncentiveType field if non-nil, zero value otherwise.

### GetIncentiveTypeOk

`func (o *GCPOpportunity) GetIncentiveTypeOk() (*string, bool)`

GetIncentiveTypeOk returns a tuple with the IncentiveType field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetIncentiveType

`func (o *GCPOpportunity) SetIncentiveType(v string)`

SetIncentiveType sets IncentiveType field to given value.

### HasIncentiveType

`func (o *GCPOpportunity) HasIncentiveType() bool`

HasIncentiveType returns a boolean if a field has been set.

### GetIndirectPartnerEntity

`func (o *GCPOpportunity) GetIndirectPartnerEntity() string`

GetIndirectPartnerEntity returns the IndirectPartnerEntity field if non-nil, zero value otherwise.

### GetIndirectPartnerEntityOk

`func (o *GCPOpportunity) GetIndirectPartnerEntityOk() (*string, bool)`

GetIndirectPartnerEntityOk returns a tuple with the IndirectPartnerEntity field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetIndirectPartnerEntity

`func (o *GCPOpportunity) SetIndirectPartnerEntity(v string)`

SetIndirectPartnerEntity sets IndirectPartnerEntity field to given value.

### HasIndirectPartnerEntity

`func (o *GCPOpportunity) HasIndirectPartnerEntity() bool`

HasIndirectPartnerEntity returns a boolean if a field has been set.

### GetIsvSolutionConnectDeal

`func (o *GCPOpportunity) GetIsvSolutionConnectDeal() bool`

GetIsvSolutionConnectDeal returns the IsvSolutionConnectDeal field if non-nil, zero value otherwise.

### GetIsvSolutionConnectDealOk

`func (o *GCPOpportunity) GetIsvSolutionConnectDealOk() (*bool, bool)`

GetIsvSolutionConnectDealOk returns a tuple with the IsvSolutionConnectDeal field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetIsvSolutionConnectDeal

`func (o *GCPOpportunity) SetIsvSolutionConnectDeal(v bool)`

SetIsvSolutionConnectDeal sets IsvSolutionConnectDeal field to given value.

### HasIsvSolutionConnectDeal

`func (o *GCPOpportunity) HasIsvSolutionConnectDeal() bool`

HasIsvSolutionConnectDeal returns a boolean if a field has been set.

### GetLegalLanguageAccepted

`func (o *GCPOpportunity) GetLegalLanguageAccepted() bool`

GetLegalLanguageAccepted returns the LegalLanguageAccepted field if non-nil, zero value otherwise.

### GetLegalLanguageAcceptedOk

`func (o *GCPOpportunity) GetLegalLanguageAcceptedOk() (*bool, bool)`

GetLegalLanguageAcceptedOk returns a tuple with the LegalLanguageAccepted field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLegalLanguageAccepted

`func (o *GCPOpportunity) SetLegalLanguageAccepted(v bool)`

SetLegalLanguageAccepted sets LegalLanguageAccepted field to given value.

### HasLegalLanguageAccepted

`func (o *GCPOpportunity) HasLegalLanguageAccepted() bool`

HasLegalLanguageAccepted returns a boolean if a field has been set.

### GetLostMainReason

`func (o *GCPOpportunity) GetLostMainReason() string`

GetLostMainReason returns the LostMainReason field if non-nil, zero value otherwise.

### GetLostMainReasonOk

`func (o *GCPOpportunity) GetLostMainReasonOk() (*string, bool)`

GetLostMainReasonOk returns a tuple with the LostMainReason field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLostMainReason

`func (o *GCPOpportunity) SetLostMainReason(v string)`

SetLostMainReason sets LostMainReason field to given value.

### HasLostMainReason

`func (o *GCPOpportunity) HasLostMainReason() bool`

HasLostMainReason returns a boolean if a field has been set.

### GetLostReason

`func (o *GCPOpportunity) GetLostReason() string`

GetLostReason returns the LostReason field if non-nil, zero value otherwise.

### GetLostReasonOk

`func (o *GCPOpportunity) GetLostReasonOk() (*string, bool)`

GetLostReasonOk returns a tuple with the LostReason field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLostReason

`func (o *GCPOpportunity) SetLostReason(v string)`

SetLostReason sets LostReason field to given value.

### HasLostReason

`func (o *GCPOpportunity) HasLostReason() bool`

HasLostReason returns a boolean if a field has been set.

### GetLostRejectedReasonDetails

`func (o *GCPOpportunity) GetLostRejectedReasonDetails() string`

GetLostRejectedReasonDetails returns the LostRejectedReasonDetails field if non-nil, zero value otherwise.

### GetLostRejectedReasonDetailsOk

`func (o *GCPOpportunity) GetLostRejectedReasonDetailsOk() (*string, bool)`

GetLostRejectedReasonDetailsOk returns a tuple with the LostRejectedReasonDetails field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLostRejectedReasonDetails

`func (o *GCPOpportunity) SetLostRejectedReasonDetails(v string)`

SetLostRejectedReasonDetails sets LostRejectedReasonDetails field to given value.

### HasLostRejectedReasonDetails

`func (o *GCPOpportunity) HasLostRejectedReasonDetails() bool`

HasLostRejectedReasonDetails returns a boolean if a field has been set.

### GetMsspDeal

`func (o *GCPOpportunity) GetMsspDeal() bool`

GetMsspDeal returns the MsspDeal field if non-nil, zero value otherwise.

### GetMsspDealOk

`func (o *GCPOpportunity) GetMsspDealOk() (*bool, bool)`

GetMsspDealOk returns a tuple with the MsspDeal field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMsspDeal

`func (o *GCPOpportunity) SetMsspDeal(v bool)`

SetMsspDeal sets MsspDeal field to given value.

### HasMsspDeal

`func (o *GCPOpportunity) HasMsspDeal() bool`

HasMsspDeal returns a boolean if a field has been set.

### GetNeed

`func (o *GCPOpportunity) GetNeed() string`

GetNeed returns the Need field if non-nil, zero value otherwise.

### GetNeedOk

`func (o *GCPOpportunity) GetNeedOk() (*string, bool)`

GetNeedOk returns a tuple with the Need field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetNeed

`func (o *GCPOpportunity) SetNeed(v string)`

SetNeed sets Need field to given value.

### HasNeed

`func (o *GCPOpportunity) HasNeed() bool`

HasNeed returns a boolean if a field has been set.

### GetOperationType

`func (o *GCPOpportunity) GetOperationType() string`

GetOperationType returns the OperationType field if non-nil, zero value otherwise.

### GetOperationTypeOk

`func (o *GCPOpportunity) GetOperationTypeOk() (*string, bool)`

GetOperationTypeOk returns a tuple with the OperationType field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetOperationType

`func (o *GCPOpportunity) SetOperationType(v string)`

SetOperationType sets OperationType field to given value.

### HasOperationType

`func (o *GCPOpportunity) HasOperationType() bool`

HasOperationType returns a boolean if a field has been set.

### GetOpportunityAmount

`func (o *GCPOpportunity) GetOpportunityAmount() map[string]string`

GetOpportunityAmount returns the OpportunityAmount field if non-nil, zero value otherwise.

### GetOpportunityAmountOk

`func (o *GCPOpportunity) GetOpportunityAmountOk() (*map[string]string, bool)`

GetOpportunityAmountOk returns a tuple with the OpportunityAmount field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetOpportunityAmount

`func (o *GCPOpportunity) SetOpportunityAmount(v map[string]string)`

SetOpportunityAmount sets OpportunityAmount field to given value.

### HasOpportunityAmount

`func (o *GCPOpportunity) HasOpportunityAmount() bool`

HasOpportunityAmount returns a boolean if a field has been set.

### GetOpportunityDescription

`func (o *GCPOpportunity) GetOpportunityDescription() string`

GetOpportunityDescription returns the OpportunityDescription field if non-nil, zero value otherwise.

### GetOpportunityDescriptionOk

`func (o *GCPOpportunity) GetOpportunityDescriptionOk() (*string, bool)`

GetOpportunityDescriptionOk returns a tuple with the OpportunityDescription field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetOpportunityDescription

`func (o *GCPOpportunity) SetOpportunityDescription(v string)`

SetOpportunityDescription sets OpportunityDescription field to given value.

### HasOpportunityDescription

`func (o *GCPOpportunity) HasOpportunityDescription() bool`

HasOpportunityDescription returns a boolean if a field has been set.

### GetOpportunityDisplayName

`func (o *GCPOpportunity) GetOpportunityDisplayName() string`

GetOpportunityDisplayName returns the OpportunityDisplayName field if non-nil, zero value otherwise.

### GetOpportunityDisplayNameOk

`func (o *GCPOpportunity) GetOpportunityDisplayNameOk() (*string, bool)`

GetOpportunityDisplayNameOk returns a tuple with the OpportunityDisplayName field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetOpportunityDisplayName

`func (o *GCPOpportunity) SetOpportunityDisplayName(v string)`

SetOpportunityDisplayName sets OpportunityDisplayName field to given value.

### HasOpportunityDisplayName

`func (o *GCPOpportunity) HasOpportunityDisplayName() bool`

HasOpportunityDisplayName returns a boolean if a field has been set.

### GetOpportunityLines

`func (o *GCPOpportunity) GetOpportunityLines() []map[string]interface{}`

GetOpportunityLines returns the OpportunityLines field if non-nil, zero value otherwise.

### GetOpportunityLinesOk

`func (o *GCPOpportunity) GetOpportunityLinesOk() (*[]map[string]interface{}, bool)`

GetOpportunityLinesOk returns a tuple with the OpportunityLines field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetOpportunityLines

`func (o *GCPOpportunity) SetOpportunityLines(v []map[string]interface{})`

SetOpportunityLines sets OpportunityLines field to given value.

### HasOpportunityLines

`func (o *GCPOpportunity) HasOpportunityLines() bool`

HasOpportunityLines returns a boolean if a field has been set.

### GetOpportunityTeamMembers

`func (o *GCPOpportunity) GetOpportunityTeamMembers() []map[string]interface{}`

GetOpportunityTeamMembers returns the OpportunityTeamMembers field if non-nil, zero value otherwise.

### GetOpportunityTeamMembersOk

`func (o *GCPOpportunity) GetOpportunityTeamMembersOk() (*[]map[string]interface{}, bool)`

GetOpportunityTeamMembersOk returns a tuple with the OpportunityTeamMembers field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetOpportunityTeamMembers

`func (o *GCPOpportunity) SetOpportunityTeamMembers(v []map[string]interface{})`

SetOpportunityTeamMembers sets OpportunityTeamMembers field to given value.

### HasOpportunityTeamMembers

`func (o *GCPOpportunity) HasOpportunityTeamMembers() bool`

HasOpportunityTeamMembers returns a boolean if a field has been set.

### GetOpportunityType

`func (o *GCPOpportunity) GetOpportunityType() string`

GetOpportunityType returns the OpportunityType field if non-nil, zero value otherwise.

### GetOpportunityTypeOk

`func (o *GCPOpportunity) GetOpportunityTypeOk() (*string, bool)`

GetOpportunityTypeOk returns a tuple with the OpportunityType field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetOpportunityType

`func (o *GCPOpportunity) SetOpportunityType(v string)`

SetOpportunityType sets OpportunityType field to given value.

### HasOpportunityType

`func (o *GCPOpportunity) HasOpportunityType() bool`

HasOpportunityType returns a boolean if a field has been set.

### GetPartnerEntity

`func (o *GCPOpportunity) GetPartnerEntity() string`

GetPartnerEntity returns the PartnerEntity field if non-nil, zero value otherwise.

### GetPartnerEntityOk

`func (o *GCPOpportunity) GetPartnerEntityOk() (*string, bool)`

GetPartnerEntityOk returns a tuple with the PartnerEntity field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPartnerEntity

`func (o *GCPOpportunity) SetPartnerEntity(v string)`

SetPartnerEntity sets PartnerEntity field to given value.

### HasPartnerEntity

`func (o *GCPOpportunity) HasPartnerEntity() bool`

HasPartnerEntity returns a boolean if a field has been set.

### GetPartnerReadyToClose

`func (o *GCPOpportunity) GetPartnerReadyToClose() string`

GetPartnerReadyToClose returns the PartnerReadyToClose field if non-nil, zero value otherwise.

### GetPartnerReadyToCloseOk

`func (o *GCPOpportunity) GetPartnerReadyToCloseOk() (*string, bool)`

GetPartnerReadyToCloseOk returns a tuple with the PartnerReadyToClose field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPartnerReadyToClose

`func (o *GCPOpportunity) SetPartnerReadyToClose(v string)`

SetPartnerReadyToClose sets PartnerReadyToClose field to given value.

### HasPartnerReadyToClose

`func (o *GCPOpportunity) HasPartnerReadyToClose() bool`

HasPartnerReadyToClose returns a boolean if a field has been set.

### GetPrmSiteDetails

`func (o *GCPOpportunity) GetPrmSiteDetails() string`

GetPrmSiteDetails returns the PrmSiteDetails field if non-nil, zero value otherwise.

### GetPrmSiteDetailsOk

`func (o *GCPOpportunity) GetPrmSiteDetailsOk() (*string, bool)`

GetPrmSiteDetailsOk returns a tuple with the PrmSiteDetails field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPrmSiteDetails

`func (o *GCPOpportunity) SetPrmSiteDetails(v string)`

SetPrmSiteDetails sets PrmSiteDetails field to given value.

### HasPrmSiteDetails

`func (o *GCPOpportunity) HasPrmSiteDetails() bool`

HasPrmSiteDetails returns a boolean if a field has been set.

### GetProductCategory

`func (o *GCPOpportunity) GetProductCategory() []string`

GetProductCategory returns the ProductCategory field if non-nil, zero value otherwise.

### GetProductCategoryOk

`func (o *GCPOpportunity) GetProductCategoryOk() (*[]string, bool)`

GetProductCategoryOk returns a tuple with the ProductCategory field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetProductCategory

`func (o *GCPOpportunity) SetProductCategory(v []string)`

SetProductCategory sets ProductCategory field to given value.

### HasProductCategory

`func (o *GCPOpportunity) HasProductCategory() bool`

HasProductCategory returns a boolean if a field has been set.

### GetProductFamily

`func (o *GCPOpportunity) GetProductFamily() []string`

GetProductFamily returns the ProductFamily field if non-nil, zero value otherwise.

### GetProductFamilyOk

`func (o *GCPOpportunity) GetProductFamilyOk() (*[]string, bool)`

GetProductFamilyOk returns a tuple with the ProductFamily field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetProductFamily

`func (o *GCPOpportunity) SetProductFamily(v []string)`

SetProductFamily sets ProductFamily field to given value.

### HasProductFamily

`func (o *GCPOpportunity) HasProductFamily() bool`

HasProductFamily returns a boolean if a field has been set.

### GetPublicSector

`func (o *GCPOpportunity) GetPublicSector() bool`

GetPublicSector returns the PublicSector field if non-nil, zero value otherwise.

### GetPublicSectorOk

`func (o *GCPOpportunity) GetPublicSectorOk() (*bool, bool)`

GetPublicSectorOk returns a tuple with the PublicSector field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPublicSector

`func (o *GCPOpportunity) SetPublicSector(v bool)`

SetPublicSector sets PublicSector field to given value.

### HasPublicSector

`func (o *GCPOpportunity) HasPublicSector() bool`

HasPublicSector returns a boolean if a field has been set.

### GetRebateExpirationDate

`func (o *GCPOpportunity) GetRebateExpirationDate() time.Time`

GetRebateExpirationDate returns the RebateExpirationDate field if non-nil, zero value otherwise.

### GetRebateExpirationDateOk

`func (o *GCPOpportunity) GetRebateExpirationDateOk() (*time.Time, bool)`

GetRebateExpirationDateOk returns a tuple with the RebateExpirationDate field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRebateExpirationDate

`func (o *GCPOpportunity) SetRebateExpirationDate(v time.Time)`

SetRebateExpirationDate sets RebateExpirationDate field to given value.

### HasRebateExpirationDate

`func (o *GCPOpportunity) HasRebateExpirationDate() bool`

HasRebateExpirationDate returns a boolean if a field has been set.

### GetRebateExtensions

`func (o *GCPOpportunity) GetRebateExtensions() []map[string]interface{}`

GetRebateExtensions returns the RebateExtensions field if non-nil, zero value otherwise.

### GetRebateExtensionsOk

`func (o *GCPOpportunity) GetRebateExtensionsOk() (*[]map[string]interface{}, bool)`

GetRebateExtensionsOk returns a tuple with the RebateExtensions field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRebateExtensions

`func (o *GCPOpportunity) SetRebateExtensions(v []map[string]interface{})`

SetRebateExtensions sets RebateExtensions field to given value.

### HasRebateExtensions

`func (o *GCPOpportunity) HasRebateExtensions() bool`

HasRebateExtensions returns a boolean if a field has been set.

### GetSubbillingAccountId

`func (o *GCPOpportunity) GetSubbillingAccountId() string`

GetSubbillingAccountId returns the SubbillingAccountId field if non-nil, zero value otherwise.

### GetSubbillingAccountIdOk

`func (o *GCPOpportunity) GetSubbillingAccountIdOk() (*string, bool)`

GetSubbillingAccountIdOk returns a tuple with the SubbillingAccountId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSubbillingAccountId

`func (o *GCPOpportunity) SetSubbillingAccountId(v string)`

SetSubbillingAccountId sets SubbillingAccountId field to given value.

### HasSubbillingAccountId

`func (o *GCPOpportunity) HasSubbillingAccountId() bool`

HasSubbillingAccountId returns a boolean if a field has been set.

### GetSubmittedDate

`func (o *GCPOpportunity) GetSubmittedDate() time.Time`

GetSubmittedDate returns the SubmittedDate field if non-nil, zero value otherwise.

### GetSubmittedDateOk

`func (o *GCPOpportunity) GetSubmittedDateOk() (*time.Time, bool)`

GetSubmittedDateOk returns a tuple with the SubmittedDate field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSubmittedDate

`func (o *GCPOpportunity) SetSubmittedDate(v time.Time)`

SetSubmittedDate sets SubmittedDate field to given value.

### HasSubmittedDate

`func (o *GCPOpportunity) HasSubmittedDate() bool`

HasSubmittedDate returns a boolean if a field has been set.

### GetSupportLevel

`func (o *GCPOpportunity) GetSupportLevel() string`

GetSupportLevel returns the SupportLevel field if non-nil, zero value otherwise.

### GetSupportLevelOk

`func (o *GCPOpportunity) GetSupportLevelOk() (*string, bool)`

GetSupportLevelOk returns a tuple with the SupportLevel field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSupportLevel

`func (o *GCPOpportunity) SetSupportLevel(v string)`

SetSupportLevel sets SupportLevel field to given value.

### HasSupportLevel

`func (o *GCPOpportunity) HasSupportLevel() bool`

HasSupportLevel returns a boolean if a field has been set.

### GetTimeline

`func (o *GCPOpportunity) GetTimeline() string`

GetTimeline returns the Timeline field if non-nil, zero value otherwise.

### GetTimelineOk

`func (o *GCPOpportunity) GetTimelineOk() (*string, bool)`

GetTimelineOk returns a tuple with the Timeline field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTimeline

`func (o *GCPOpportunity) SetTimeline(v string)`

SetTimeline sets Timeline field to given value.

### HasTimeline

`func (o *GCPOpportunity) HasTimeline() bool`

HasTimeline returns a boolean if a field has been set.

### GetWinLossAdditionalContext

`func (o *GCPOpportunity) GetWinLossAdditionalContext() string`

GetWinLossAdditionalContext returns the WinLossAdditionalContext field if non-nil, zero value otherwise.

### GetWinLossAdditionalContextOk

`func (o *GCPOpportunity) GetWinLossAdditionalContextOk() (*string, bool)`

GetWinLossAdditionalContextOk returns a tuple with the WinLossAdditionalContext field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetWinLossAdditionalContext

`func (o *GCPOpportunity) SetWinLossAdditionalContext(v string)`

SetWinLossAdditionalContext sets WinLossAdditionalContext field to given value.

### HasWinLossAdditionalContext

`func (o *GCPOpportunity) HasWinLossAdditionalContext() bool`

HasWinLossAdditionalContext returns a boolean if a field has been set.

### GetWinLossProducts

`func (o *GCPOpportunity) GetWinLossProducts() []string`

GetWinLossProducts returns the WinLossProducts field if non-nil, zero value otherwise.

### GetWinLossProductsOk

`func (o *GCPOpportunity) GetWinLossProductsOk() (*[]string, bool)`

GetWinLossProductsOk returns a tuple with the WinLossProducts field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetWinLossProducts

`func (o *GCPOpportunity) SetWinLossProducts(v []string)`

SetWinLossProducts sets WinLossProducts field to given value.

### HasWinLossProducts

`func (o *GCPOpportunity) HasWinLossProducts() bool`

HasWinLossProducts returns a boolean if a field has been set.

### GetWinMainReason

`func (o *GCPOpportunity) GetWinMainReason() string`

GetWinMainReason returns the WinMainReason field if non-nil, zero value otherwise.

### GetWinMainReasonOk

`func (o *GCPOpportunity) GetWinMainReasonOk() (*string, bool)`

GetWinMainReasonOk returns a tuple with the WinMainReason field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetWinMainReason

`func (o *GCPOpportunity) SetWinMainReason(v string)`

SetWinMainReason sets WinMainReason field to given value.

### HasWinMainReason

`func (o *GCPOpportunity) HasWinMainReason() bool`

HasWinMainReason returns a boolean if a field has been set.

### GetWonReason

`func (o *GCPOpportunity) GetWonReason() string`

GetWonReason returns the WonReason field if non-nil, zero value otherwise.

### GetWonReasonOk

`func (o *GCPOpportunity) GetWonReasonOk() (*string, bool)`

GetWonReasonOk returns a tuple with the WonReason field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetWonReason

`func (o *GCPOpportunity) SetWonReason(v string)`

SetWonReason sets WonReason field to given value.

### HasWonReason

`func (o *GCPOpportunity) HasWonReason() bool`

HasWonReason returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


