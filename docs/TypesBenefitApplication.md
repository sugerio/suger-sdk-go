# TypesBenefitApplication

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Arn** | Pointer to **string** |  | [optional] 
**AssociatedResources** | Pointer to **[]string** |  | [optional] 
**Attributes** | Pointer to **map[string]string** |  | [optional] 
**BenefitApplicationDetails** | Pointer to **map[string]interface{}** |  | [optional] 
**BenefitId** | Pointer to **string** |  | [optional] 
**Catalog** | Pointer to **string** |  | [optional] 
**CreatedAt** | Pointer to **string** |  | [optional] 
**Description** | Pointer to **string** |  | [optional] 
**FileDetails** | Pointer to [**[]GithubComSugerioMarketplaceServicePkgIntegrationAceTypesFileDetail**](GithubComSugerioMarketplaceServicePkgIntegrationAceTypesFileDetail.md) |  | [optional] 
**FulfillmentTypes** | Pointer to [**[]GithubComSugerioMarketplaceServicePkgIntegrationAceTypesFulfillmentType**](GithubComSugerioMarketplaceServicePkgIntegrationAceTypesFulfillmentType.md) |  | [optional] 
**Id** | Pointer to **string** |  | [optional] 
**Name** | Pointer to **string** |  | [optional] 
**PartnerContacts** | Pointer to [**[]GithubComSugerioMarketplaceServicePkgIntegrationAceTypesContact**](GithubComSugerioMarketplaceServicePkgIntegrationAceTypesContact.md) |  | [optional] 
**Programs** | Pointer to **[]string** |  | [optional] 
**Revision** | Pointer to **string** |  | [optional] 
**Stage** | Pointer to **string** |  | [optional] 
**Status** | Pointer to [**GithubComSugerioMarketplaceServicePkgIntegrationAceTypesBenefitApplicationStatus**](GithubComSugerioMarketplaceServicePkgIntegrationAceTypesBenefitApplicationStatus.md) |  | [optional] 
**StatusReason** | Pointer to **string** |  | [optional] 
**StatusReasonCodes** | Pointer to **[]string** |  | [optional] 
**UpdatedAt** | Pointer to **string** |  | [optional] 

## Methods

### NewTypesBenefitApplication

`func NewTypesBenefitApplication() *TypesBenefitApplication`

NewTypesBenefitApplication instantiates a new TypesBenefitApplication object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewTypesBenefitApplicationWithDefaults

`func NewTypesBenefitApplicationWithDefaults() *TypesBenefitApplication`

NewTypesBenefitApplicationWithDefaults instantiates a new TypesBenefitApplication object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetArn

`func (o *TypesBenefitApplication) GetArn() string`

GetArn returns the Arn field if non-nil, zero value otherwise.

### GetArnOk

`func (o *TypesBenefitApplication) GetArnOk() (*string, bool)`

GetArnOk returns a tuple with the Arn field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetArn

`func (o *TypesBenefitApplication) SetArn(v string)`

SetArn sets Arn field to given value.

### HasArn

`func (o *TypesBenefitApplication) HasArn() bool`

HasArn returns a boolean if a field has been set.

### GetAssociatedResources

`func (o *TypesBenefitApplication) GetAssociatedResources() []string`

GetAssociatedResources returns the AssociatedResources field if non-nil, zero value otherwise.

### GetAssociatedResourcesOk

`func (o *TypesBenefitApplication) GetAssociatedResourcesOk() (*[]string, bool)`

GetAssociatedResourcesOk returns a tuple with the AssociatedResources field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAssociatedResources

`func (o *TypesBenefitApplication) SetAssociatedResources(v []string)`

SetAssociatedResources sets AssociatedResources field to given value.

### HasAssociatedResources

`func (o *TypesBenefitApplication) HasAssociatedResources() bool`

HasAssociatedResources returns a boolean if a field has been set.

### GetAttributes

`func (o *TypesBenefitApplication) GetAttributes() map[string]string`

GetAttributes returns the Attributes field if non-nil, zero value otherwise.

### GetAttributesOk

`func (o *TypesBenefitApplication) GetAttributesOk() (*map[string]string, bool)`

GetAttributesOk returns a tuple with the Attributes field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAttributes

`func (o *TypesBenefitApplication) SetAttributes(v map[string]string)`

SetAttributes sets Attributes field to given value.

### HasAttributes

`func (o *TypesBenefitApplication) HasAttributes() bool`

HasAttributes returns a boolean if a field has been set.

### GetBenefitApplicationDetails

`func (o *TypesBenefitApplication) GetBenefitApplicationDetails() map[string]interface{}`

GetBenefitApplicationDetails returns the BenefitApplicationDetails field if non-nil, zero value otherwise.

### GetBenefitApplicationDetailsOk

`func (o *TypesBenefitApplication) GetBenefitApplicationDetailsOk() (*map[string]interface{}, bool)`

GetBenefitApplicationDetailsOk returns a tuple with the BenefitApplicationDetails field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetBenefitApplicationDetails

`func (o *TypesBenefitApplication) SetBenefitApplicationDetails(v map[string]interface{})`

SetBenefitApplicationDetails sets BenefitApplicationDetails field to given value.

### HasBenefitApplicationDetails

`func (o *TypesBenefitApplication) HasBenefitApplicationDetails() bool`

HasBenefitApplicationDetails returns a boolean if a field has been set.

### GetBenefitId

`func (o *TypesBenefitApplication) GetBenefitId() string`

GetBenefitId returns the BenefitId field if non-nil, zero value otherwise.

### GetBenefitIdOk

`func (o *TypesBenefitApplication) GetBenefitIdOk() (*string, bool)`

GetBenefitIdOk returns a tuple with the BenefitId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetBenefitId

`func (o *TypesBenefitApplication) SetBenefitId(v string)`

SetBenefitId sets BenefitId field to given value.

### HasBenefitId

`func (o *TypesBenefitApplication) HasBenefitId() bool`

HasBenefitId returns a boolean if a field has been set.

### GetCatalog

`func (o *TypesBenefitApplication) GetCatalog() string`

GetCatalog returns the Catalog field if non-nil, zero value otherwise.

### GetCatalogOk

`func (o *TypesBenefitApplication) GetCatalogOk() (*string, bool)`

GetCatalogOk returns a tuple with the Catalog field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCatalog

`func (o *TypesBenefitApplication) SetCatalog(v string)`

SetCatalog sets Catalog field to given value.

### HasCatalog

`func (o *TypesBenefitApplication) HasCatalog() bool`

HasCatalog returns a boolean if a field has been set.

### GetCreatedAt

`func (o *TypesBenefitApplication) GetCreatedAt() string`

GetCreatedAt returns the CreatedAt field if non-nil, zero value otherwise.

### GetCreatedAtOk

`func (o *TypesBenefitApplication) GetCreatedAtOk() (*string, bool)`

GetCreatedAtOk returns a tuple with the CreatedAt field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCreatedAt

`func (o *TypesBenefitApplication) SetCreatedAt(v string)`

SetCreatedAt sets CreatedAt field to given value.

### HasCreatedAt

`func (o *TypesBenefitApplication) HasCreatedAt() bool`

HasCreatedAt returns a boolean if a field has been set.

### GetDescription

`func (o *TypesBenefitApplication) GetDescription() string`

GetDescription returns the Description field if non-nil, zero value otherwise.

### GetDescriptionOk

`func (o *TypesBenefitApplication) GetDescriptionOk() (*string, bool)`

GetDescriptionOk returns a tuple with the Description field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDescription

`func (o *TypesBenefitApplication) SetDescription(v string)`

SetDescription sets Description field to given value.

### HasDescription

`func (o *TypesBenefitApplication) HasDescription() bool`

HasDescription returns a boolean if a field has been set.

### GetFileDetails

`func (o *TypesBenefitApplication) GetFileDetails() []GithubComSugerioMarketplaceServicePkgIntegrationAceTypesFileDetail`

GetFileDetails returns the FileDetails field if non-nil, zero value otherwise.

### GetFileDetailsOk

`func (o *TypesBenefitApplication) GetFileDetailsOk() (*[]GithubComSugerioMarketplaceServicePkgIntegrationAceTypesFileDetail, bool)`

GetFileDetailsOk returns a tuple with the FileDetails field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetFileDetails

`func (o *TypesBenefitApplication) SetFileDetails(v []GithubComSugerioMarketplaceServicePkgIntegrationAceTypesFileDetail)`

SetFileDetails sets FileDetails field to given value.

### HasFileDetails

`func (o *TypesBenefitApplication) HasFileDetails() bool`

HasFileDetails returns a boolean if a field has been set.

### GetFulfillmentTypes

`func (o *TypesBenefitApplication) GetFulfillmentTypes() []GithubComSugerioMarketplaceServicePkgIntegrationAceTypesFulfillmentType`

GetFulfillmentTypes returns the FulfillmentTypes field if non-nil, zero value otherwise.

### GetFulfillmentTypesOk

`func (o *TypesBenefitApplication) GetFulfillmentTypesOk() (*[]GithubComSugerioMarketplaceServicePkgIntegrationAceTypesFulfillmentType, bool)`

GetFulfillmentTypesOk returns a tuple with the FulfillmentTypes field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetFulfillmentTypes

`func (o *TypesBenefitApplication) SetFulfillmentTypes(v []GithubComSugerioMarketplaceServicePkgIntegrationAceTypesFulfillmentType)`

SetFulfillmentTypes sets FulfillmentTypes field to given value.

### HasFulfillmentTypes

`func (o *TypesBenefitApplication) HasFulfillmentTypes() bool`

HasFulfillmentTypes returns a boolean if a field has been set.

### GetId

`func (o *TypesBenefitApplication) GetId() string`

GetId returns the Id field if non-nil, zero value otherwise.

### GetIdOk

`func (o *TypesBenefitApplication) GetIdOk() (*string, bool)`

GetIdOk returns a tuple with the Id field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetId

`func (o *TypesBenefitApplication) SetId(v string)`

SetId sets Id field to given value.

### HasId

`func (o *TypesBenefitApplication) HasId() bool`

HasId returns a boolean if a field has been set.

### GetName

`func (o *TypesBenefitApplication) GetName() string`

GetName returns the Name field if non-nil, zero value otherwise.

### GetNameOk

`func (o *TypesBenefitApplication) GetNameOk() (*string, bool)`

GetNameOk returns a tuple with the Name field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetName

`func (o *TypesBenefitApplication) SetName(v string)`

SetName sets Name field to given value.

### HasName

`func (o *TypesBenefitApplication) HasName() bool`

HasName returns a boolean if a field has been set.

### GetPartnerContacts

`func (o *TypesBenefitApplication) GetPartnerContacts() []GithubComSugerioMarketplaceServicePkgIntegrationAceTypesContact`

GetPartnerContacts returns the PartnerContacts field if non-nil, zero value otherwise.

### GetPartnerContactsOk

`func (o *TypesBenefitApplication) GetPartnerContactsOk() (*[]GithubComSugerioMarketplaceServicePkgIntegrationAceTypesContact, bool)`

GetPartnerContactsOk returns a tuple with the PartnerContacts field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPartnerContacts

`func (o *TypesBenefitApplication) SetPartnerContacts(v []GithubComSugerioMarketplaceServicePkgIntegrationAceTypesContact)`

SetPartnerContacts sets PartnerContacts field to given value.

### HasPartnerContacts

`func (o *TypesBenefitApplication) HasPartnerContacts() bool`

HasPartnerContacts returns a boolean if a field has been set.

### GetPrograms

`func (o *TypesBenefitApplication) GetPrograms() []string`

GetPrograms returns the Programs field if non-nil, zero value otherwise.

### GetProgramsOk

`func (o *TypesBenefitApplication) GetProgramsOk() (*[]string, bool)`

GetProgramsOk returns a tuple with the Programs field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPrograms

`func (o *TypesBenefitApplication) SetPrograms(v []string)`

SetPrograms sets Programs field to given value.

### HasPrograms

`func (o *TypesBenefitApplication) HasPrograms() bool`

HasPrograms returns a boolean if a field has been set.

### GetRevision

`func (o *TypesBenefitApplication) GetRevision() string`

GetRevision returns the Revision field if non-nil, zero value otherwise.

### GetRevisionOk

`func (o *TypesBenefitApplication) GetRevisionOk() (*string, bool)`

GetRevisionOk returns a tuple with the Revision field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRevision

`func (o *TypesBenefitApplication) SetRevision(v string)`

SetRevision sets Revision field to given value.

### HasRevision

`func (o *TypesBenefitApplication) HasRevision() bool`

HasRevision returns a boolean if a field has been set.

### GetStage

`func (o *TypesBenefitApplication) GetStage() string`

GetStage returns the Stage field if non-nil, zero value otherwise.

### GetStageOk

`func (o *TypesBenefitApplication) GetStageOk() (*string, bool)`

GetStageOk returns a tuple with the Stage field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetStage

`func (o *TypesBenefitApplication) SetStage(v string)`

SetStage sets Stage field to given value.

### HasStage

`func (o *TypesBenefitApplication) HasStage() bool`

HasStage returns a boolean if a field has been set.

### GetStatus

`func (o *TypesBenefitApplication) GetStatus() GithubComSugerioMarketplaceServicePkgIntegrationAceTypesBenefitApplicationStatus`

GetStatus returns the Status field if non-nil, zero value otherwise.

### GetStatusOk

`func (o *TypesBenefitApplication) GetStatusOk() (*GithubComSugerioMarketplaceServicePkgIntegrationAceTypesBenefitApplicationStatus, bool)`

GetStatusOk returns a tuple with the Status field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetStatus

`func (o *TypesBenefitApplication) SetStatus(v GithubComSugerioMarketplaceServicePkgIntegrationAceTypesBenefitApplicationStatus)`

SetStatus sets Status field to given value.

### HasStatus

`func (o *TypesBenefitApplication) HasStatus() bool`

HasStatus returns a boolean if a field has been set.

### GetStatusReason

`func (o *TypesBenefitApplication) GetStatusReason() string`

GetStatusReason returns the StatusReason field if non-nil, zero value otherwise.

### GetStatusReasonOk

`func (o *TypesBenefitApplication) GetStatusReasonOk() (*string, bool)`

GetStatusReasonOk returns a tuple with the StatusReason field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetStatusReason

`func (o *TypesBenefitApplication) SetStatusReason(v string)`

SetStatusReason sets StatusReason field to given value.

### HasStatusReason

`func (o *TypesBenefitApplication) HasStatusReason() bool`

HasStatusReason returns a boolean if a field has been set.

### GetStatusReasonCodes

`func (o *TypesBenefitApplication) GetStatusReasonCodes() []string`

GetStatusReasonCodes returns the StatusReasonCodes field if non-nil, zero value otherwise.

### GetStatusReasonCodesOk

`func (o *TypesBenefitApplication) GetStatusReasonCodesOk() (*[]string, bool)`

GetStatusReasonCodesOk returns a tuple with the StatusReasonCodes field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetStatusReasonCodes

`func (o *TypesBenefitApplication) SetStatusReasonCodes(v []string)`

SetStatusReasonCodes sets StatusReasonCodes field to given value.

### HasStatusReasonCodes

`func (o *TypesBenefitApplication) HasStatusReasonCodes() bool`

HasStatusReasonCodes returns a boolean if a field has been set.

### GetUpdatedAt

`func (o *TypesBenefitApplication) GetUpdatedAt() string`

GetUpdatedAt returns the UpdatedAt field if non-nil, zero value otherwise.

### GetUpdatedAtOk

`func (o *TypesBenefitApplication) GetUpdatedAtOk() (*string, bool)`

GetUpdatedAtOk returns a tuple with the UpdatedAt field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetUpdatedAt

`func (o *TypesBenefitApplication) SetUpdatedAt(v string)`

SetUpdatedAt sets UpdatedAt field to given value.

### HasUpdatedAt

`func (o *TypesBenefitApplication) HasUpdatedAt() bool`

HasUpdatedAt returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


