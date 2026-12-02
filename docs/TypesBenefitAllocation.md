# TypesBenefitAllocation

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**ApplicableBenefitIds** | Pointer to **[]string** | The IDs of other benefits that this particular benefit allocation is applicable for. | [optional] 
**Arn** | Pointer to **string** |  | [optional] 
**BenefitApplicationId** | Pointer to **string** |  | [optional] 
**BenefitId** | Pointer to **string** |  | [optional] 
**Catalog** | Pointer to **string** |  | [optional] 
**CreatedAt** | Pointer to **string** |  | [optional] 
**Description** | Pointer to **string** |  | [optional] 
**ExpiresAt** | Pointer to **string** |  | [optional] 
**FulfillmentDetail** | Pointer to **map[string]interface{}** |  | [optional] 
**FulfillmentTypes** | Pointer to [**[]GithubComSugerioMarketplaceServicePkgIntegrationAceTypesFulfillmentType**](GithubComSugerioMarketplaceServicePkgIntegrationAceTypesFulfillmentType.md) |  | [optional] 
**Id** | Pointer to **string** |  | [optional] 
**Name** | Pointer to **string** |  | [optional] 
**StartsAt** | Pointer to **string** |  | [optional] 
**Status** | Pointer to [**GithubComSugerioMarketplaceServicePkgIntegrationAceTypesBenefitAllocationStatus**](GithubComSugerioMarketplaceServicePkgIntegrationAceTypesBenefitAllocationStatus.md) |  | [optional] 
**StatusReason** | Pointer to **string** |  | [optional] 
**UpdatedAt** | Pointer to **string** |  | [optional] 

## Methods

### NewTypesBenefitAllocation

`func NewTypesBenefitAllocation() *TypesBenefitAllocation`

NewTypesBenefitAllocation instantiates a new TypesBenefitAllocation object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewTypesBenefitAllocationWithDefaults

`func NewTypesBenefitAllocationWithDefaults() *TypesBenefitAllocation`

NewTypesBenefitAllocationWithDefaults instantiates a new TypesBenefitAllocation object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetApplicableBenefitIds

`func (o *TypesBenefitAllocation) GetApplicableBenefitIds() []string`

GetApplicableBenefitIds returns the ApplicableBenefitIds field if non-nil, zero value otherwise.

### GetApplicableBenefitIdsOk

`func (o *TypesBenefitAllocation) GetApplicableBenefitIdsOk() (*[]string, bool)`

GetApplicableBenefitIdsOk returns a tuple with the ApplicableBenefitIds field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetApplicableBenefitIds

`func (o *TypesBenefitAllocation) SetApplicableBenefitIds(v []string)`

SetApplicableBenefitIds sets ApplicableBenefitIds field to given value.

### HasApplicableBenefitIds

`func (o *TypesBenefitAllocation) HasApplicableBenefitIds() bool`

HasApplicableBenefitIds returns a boolean if a field has been set.

### GetArn

`func (o *TypesBenefitAllocation) GetArn() string`

GetArn returns the Arn field if non-nil, zero value otherwise.

### GetArnOk

`func (o *TypesBenefitAllocation) GetArnOk() (*string, bool)`

GetArnOk returns a tuple with the Arn field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetArn

`func (o *TypesBenefitAllocation) SetArn(v string)`

SetArn sets Arn field to given value.

### HasArn

`func (o *TypesBenefitAllocation) HasArn() bool`

HasArn returns a boolean if a field has been set.

### GetBenefitApplicationId

`func (o *TypesBenefitAllocation) GetBenefitApplicationId() string`

GetBenefitApplicationId returns the BenefitApplicationId field if non-nil, zero value otherwise.

### GetBenefitApplicationIdOk

`func (o *TypesBenefitAllocation) GetBenefitApplicationIdOk() (*string, bool)`

GetBenefitApplicationIdOk returns a tuple with the BenefitApplicationId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetBenefitApplicationId

`func (o *TypesBenefitAllocation) SetBenefitApplicationId(v string)`

SetBenefitApplicationId sets BenefitApplicationId field to given value.

### HasBenefitApplicationId

`func (o *TypesBenefitAllocation) HasBenefitApplicationId() bool`

HasBenefitApplicationId returns a boolean if a field has been set.

### GetBenefitId

`func (o *TypesBenefitAllocation) GetBenefitId() string`

GetBenefitId returns the BenefitId field if non-nil, zero value otherwise.

### GetBenefitIdOk

`func (o *TypesBenefitAllocation) GetBenefitIdOk() (*string, bool)`

GetBenefitIdOk returns a tuple with the BenefitId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetBenefitId

`func (o *TypesBenefitAllocation) SetBenefitId(v string)`

SetBenefitId sets BenefitId field to given value.

### HasBenefitId

`func (o *TypesBenefitAllocation) HasBenefitId() bool`

HasBenefitId returns a boolean if a field has been set.

### GetCatalog

`func (o *TypesBenefitAllocation) GetCatalog() string`

GetCatalog returns the Catalog field if non-nil, zero value otherwise.

### GetCatalogOk

`func (o *TypesBenefitAllocation) GetCatalogOk() (*string, bool)`

GetCatalogOk returns a tuple with the Catalog field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCatalog

`func (o *TypesBenefitAllocation) SetCatalog(v string)`

SetCatalog sets Catalog field to given value.

### HasCatalog

`func (o *TypesBenefitAllocation) HasCatalog() bool`

HasCatalog returns a boolean if a field has been set.

### GetCreatedAt

`func (o *TypesBenefitAllocation) GetCreatedAt() string`

GetCreatedAt returns the CreatedAt field if non-nil, zero value otherwise.

### GetCreatedAtOk

`func (o *TypesBenefitAllocation) GetCreatedAtOk() (*string, bool)`

GetCreatedAtOk returns a tuple with the CreatedAt field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCreatedAt

`func (o *TypesBenefitAllocation) SetCreatedAt(v string)`

SetCreatedAt sets CreatedAt field to given value.

### HasCreatedAt

`func (o *TypesBenefitAllocation) HasCreatedAt() bool`

HasCreatedAt returns a boolean if a field has been set.

### GetDescription

`func (o *TypesBenefitAllocation) GetDescription() string`

GetDescription returns the Description field if non-nil, zero value otherwise.

### GetDescriptionOk

`func (o *TypesBenefitAllocation) GetDescriptionOk() (*string, bool)`

GetDescriptionOk returns a tuple with the Description field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDescription

`func (o *TypesBenefitAllocation) SetDescription(v string)`

SetDescription sets Description field to given value.

### HasDescription

`func (o *TypesBenefitAllocation) HasDescription() bool`

HasDescription returns a boolean if a field has been set.

### GetExpiresAt

`func (o *TypesBenefitAllocation) GetExpiresAt() string`

GetExpiresAt returns the ExpiresAt field if non-nil, zero value otherwise.

### GetExpiresAtOk

`func (o *TypesBenefitAllocation) GetExpiresAtOk() (*string, bool)`

GetExpiresAtOk returns a tuple with the ExpiresAt field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetExpiresAt

`func (o *TypesBenefitAllocation) SetExpiresAt(v string)`

SetExpiresAt sets ExpiresAt field to given value.

### HasExpiresAt

`func (o *TypesBenefitAllocation) HasExpiresAt() bool`

HasExpiresAt returns a boolean if a field has been set.

### GetFulfillmentDetail

`func (o *TypesBenefitAllocation) GetFulfillmentDetail() map[string]interface{}`

GetFulfillmentDetail returns the FulfillmentDetail field if non-nil, zero value otherwise.

### GetFulfillmentDetailOk

`func (o *TypesBenefitAllocation) GetFulfillmentDetailOk() (*map[string]interface{}, bool)`

GetFulfillmentDetailOk returns a tuple with the FulfillmentDetail field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetFulfillmentDetail

`func (o *TypesBenefitAllocation) SetFulfillmentDetail(v map[string]interface{})`

SetFulfillmentDetail sets FulfillmentDetail field to given value.

### HasFulfillmentDetail

`func (o *TypesBenefitAllocation) HasFulfillmentDetail() bool`

HasFulfillmentDetail returns a boolean if a field has been set.

### GetFulfillmentTypes

`func (o *TypesBenefitAllocation) GetFulfillmentTypes() []GithubComSugerioMarketplaceServicePkgIntegrationAceTypesFulfillmentType`

GetFulfillmentTypes returns the FulfillmentTypes field if non-nil, zero value otherwise.

### GetFulfillmentTypesOk

`func (o *TypesBenefitAllocation) GetFulfillmentTypesOk() (*[]GithubComSugerioMarketplaceServicePkgIntegrationAceTypesFulfillmentType, bool)`

GetFulfillmentTypesOk returns a tuple with the FulfillmentTypes field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetFulfillmentTypes

`func (o *TypesBenefitAllocation) SetFulfillmentTypes(v []GithubComSugerioMarketplaceServicePkgIntegrationAceTypesFulfillmentType)`

SetFulfillmentTypes sets FulfillmentTypes field to given value.

### HasFulfillmentTypes

`func (o *TypesBenefitAllocation) HasFulfillmentTypes() bool`

HasFulfillmentTypes returns a boolean if a field has been set.

### GetId

`func (o *TypesBenefitAllocation) GetId() string`

GetId returns the Id field if non-nil, zero value otherwise.

### GetIdOk

`func (o *TypesBenefitAllocation) GetIdOk() (*string, bool)`

GetIdOk returns a tuple with the Id field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetId

`func (o *TypesBenefitAllocation) SetId(v string)`

SetId sets Id field to given value.

### HasId

`func (o *TypesBenefitAllocation) HasId() bool`

HasId returns a boolean if a field has been set.

### GetName

`func (o *TypesBenefitAllocation) GetName() string`

GetName returns the Name field if non-nil, zero value otherwise.

### GetNameOk

`func (o *TypesBenefitAllocation) GetNameOk() (*string, bool)`

GetNameOk returns a tuple with the Name field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetName

`func (o *TypesBenefitAllocation) SetName(v string)`

SetName sets Name field to given value.

### HasName

`func (o *TypesBenefitAllocation) HasName() bool`

HasName returns a boolean if a field has been set.

### GetStartsAt

`func (o *TypesBenefitAllocation) GetStartsAt() string`

GetStartsAt returns the StartsAt field if non-nil, zero value otherwise.

### GetStartsAtOk

`func (o *TypesBenefitAllocation) GetStartsAtOk() (*string, bool)`

GetStartsAtOk returns a tuple with the StartsAt field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetStartsAt

`func (o *TypesBenefitAllocation) SetStartsAt(v string)`

SetStartsAt sets StartsAt field to given value.

### HasStartsAt

`func (o *TypesBenefitAllocation) HasStartsAt() bool`

HasStartsAt returns a boolean if a field has been set.

### GetStatus

`func (o *TypesBenefitAllocation) GetStatus() GithubComSugerioMarketplaceServicePkgIntegrationAceTypesBenefitAllocationStatus`

GetStatus returns the Status field if non-nil, zero value otherwise.

### GetStatusOk

`func (o *TypesBenefitAllocation) GetStatusOk() (*GithubComSugerioMarketplaceServicePkgIntegrationAceTypesBenefitAllocationStatus, bool)`

GetStatusOk returns a tuple with the Status field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetStatus

`func (o *TypesBenefitAllocation) SetStatus(v GithubComSugerioMarketplaceServicePkgIntegrationAceTypesBenefitAllocationStatus)`

SetStatus sets Status field to given value.

### HasStatus

`func (o *TypesBenefitAllocation) HasStatus() bool`

HasStatus returns a boolean if a field has been set.

### GetStatusReason

`func (o *TypesBenefitAllocation) GetStatusReason() string`

GetStatusReason returns the StatusReason field if non-nil, zero value otherwise.

### GetStatusReasonOk

`func (o *TypesBenefitAllocation) GetStatusReasonOk() (*string, bool)`

GetStatusReasonOk returns a tuple with the StatusReason field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetStatusReason

`func (o *TypesBenefitAllocation) SetStatusReason(v string)`

SetStatusReason sets StatusReason field to given value.

### HasStatusReason

`func (o *TypesBenefitAllocation) HasStatusReason() bool`

HasStatusReason returns a boolean if a field has been set.

### GetUpdatedAt

`func (o *TypesBenefitAllocation) GetUpdatedAt() string`

GetUpdatedAt returns the UpdatedAt field if non-nil, zero value otherwise.

### GetUpdatedAtOk

`func (o *TypesBenefitAllocation) GetUpdatedAtOk() (*string, bool)`

GetUpdatedAtOk returns a tuple with the UpdatedAt field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetUpdatedAt

`func (o *TypesBenefitAllocation) SetUpdatedAt(v string)`

SetUpdatedAt sets UpdatedAt field to given value.

### HasUpdatedAt

`func (o *TypesBenefitAllocation) HasUpdatedAt() bool`

HasUpdatedAt returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


