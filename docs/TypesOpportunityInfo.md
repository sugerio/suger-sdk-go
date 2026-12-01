# TypesOpportunityInfo

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Confidential** | Pointer to **bool** | Confidential is a flag to mark if the Opportunity is confidential. Optional | [optional] 
**Description** | Pointer to **string** | optional; Opportunity description | [optional] 
**DisplayName** | Pointer to **string** | DisplayName is the display name for the Opportunity. Optional; Default name is {customerName}-{productCategory} | [optional] 
**GcpWatermark** | Pointer to **float32** | GcpWatermark is a watermark value in the GCP system. Output only. | [optional] 
**IndirectPartnerEntity** | Pointer to **string** | IndirectPartnerEntity is the ID of the Indirect Reseller for 2-tier deals. Optional; Format: partners/{id} | [optional] 
**OpportunityAmount** | Pointer to [**TypesGCPMoney**](TypesGCPMoney.md) | OpportunityAmount is the total estimated value of the Opportunity. Output only. | [optional] 
**PartnerEntity** | Pointer to **string** | PartnerEntity is the ID of the Partner sourcing the deal. Required; format: partners/{id} | [optional] 
**ProductCategory** | Pointer to **[]string** | Product Category for the Opportunity belongs to. For MVP, only 1 Product Category is supported. Cannot be edited after the Opportunity is Approved. Required | [optional] 
**ProductFamily** | Pointer to **[]string** | Product Family the Opportunity belongs to. Derived from the Product Category. For MVP, only 1 Product Family is supported. Output only | [optional] 

## Methods

### NewTypesOpportunityInfo

`func NewTypesOpportunityInfo() *TypesOpportunityInfo`

NewTypesOpportunityInfo instantiates a new TypesOpportunityInfo object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewTypesOpportunityInfoWithDefaults

`func NewTypesOpportunityInfoWithDefaults() *TypesOpportunityInfo`

NewTypesOpportunityInfoWithDefaults instantiates a new TypesOpportunityInfo object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetConfidential

`func (o *TypesOpportunityInfo) GetConfidential() bool`

GetConfidential returns the Confidential field if non-nil, zero value otherwise.

### GetConfidentialOk

`func (o *TypesOpportunityInfo) GetConfidentialOk() (*bool, bool)`

GetConfidentialOk returns a tuple with the Confidential field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetConfidential

`func (o *TypesOpportunityInfo) SetConfidential(v bool)`

SetConfidential sets Confidential field to given value.

### HasConfidential

`func (o *TypesOpportunityInfo) HasConfidential() bool`

HasConfidential returns a boolean if a field has been set.

### GetDescription

`func (o *TypesOpportunityInfo) GetDescription() string`

GetDescription returns the Description field if non-nil, zero value otherwise.

### GetDescriptionOk

`func (o *TypesOpportunityInfo) GetDescriptionOk() (*string, bool)`

GetDescriptionOk returns a tuple with the Description field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDescription

`func (o *TypesOpportunityInfo) SetDescription(v string)`

SetDescription sets Description field to given value.

### HasDescription

`func (o *TypesOpportunityInfo) HasDescription() bool`

HasDescription returns a boolean if a field has been set.

### GetDisplayName

`func (o *TypesOpportunityInfo) GetDisplayName() string`

GetDisplayName returns the DisplayName field if non-nil, zero value otherwise.

### GetDisplayNameOk

`func (o *TypesOpportunityInfo) GetDisplayNameOk() (*string, bool)`

GetDisplayNameOk returns a tuple with the DisplayName field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDisplayName

`func (o *TypesOpportunityInfo) SetDisplayName(v string)`

SetDisplayName sets DisplayName field to given value.

### HasDisplayName

`func (o *TypesOpportunityInfo) HasDisplayName() bool`

HasDisplayName returns a boolean if a field has been set.

### GetGcpWatermark

`func (o *TypesOpportunityInfo) GetGcpWatermark() float32`

GetGcpWatermark returns the GcpWatermark field if non-nil, zero value otherwise.

### GetGcpWatermarkOk

`func (o *TypesOpportunityInfo) GetGcpWatermarkOk() (*float32, bool)`

GetGcpWatermarkOk returns a tuple with the GcpWatermark field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetGcpWatermark

`func (o *TypesOpportunityInfo) SetGcpWatermark(v float32)`

SetGcpWatermark sets GcpWatermark field to given value.

### HasGcpWatermark

`func (o *TypesOpportunityInfo) HasGcpWatermark() bool`

HasGcpWatermark returns a boolean if a field has been set.

### GetIndirectPartnerEntity

`func (o *TypesOpportunityInfo) GetIndirectPartnerEntity() string`

GetIndirectPartnerEntity returns the IndirectPartnerEntity field if non-nil, zero value otherwise.

### GetIndirectPartnerEntityOk

`func (o *TypesOpportunityInfo) GetIndirectPartnerEntityOk() (*string, bool)`

GetIndirectPartnerEntityOk returns a tuple with the IndirectPartnerEntity field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetIndirectPartnerEntity

`func (o *TypesOpportunityInfo) SetIndirectPartnerEntity(v string)`

SetIndirectPartnerEntity sets IndirectPartnerEntity field to given value.

### HasIndirectPartnerEntity

`func (o *TypesOpportunityInfo) HasIndirectPartnerEntity() bool`

HasIndirectPartnerEntity returns a boolean if a field has been set.

### GetOpportunityAmount

`func (o *TypesOpportunityInfo) GetOpportunityAmount() TypesGCPMoney`

GetOpportunityAmount returns the OpportunityAmount field if non-nil, zero value otherwise.

### GetOpportunityAmountOk

`func (o *TypesOpportunityInfo) GetOpportunityAmountOk() (*TypesGCPMoney, bool)`

GetOpportunityAmountOk returns a tuple with the OpportunityAmount field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetOpportunityAmount

`func (o *TypesOpportunityInfo) SetOpportunityAmount(v TypesGCPMoney)`

SetOpportunityAmount sets OpportunityAmount field to given value.

### HasOpportunityAmount

`func (o *TypesOpportunityInfo) HasOpportunityAmount() bool`

HasOpportunityAmount returns a boolean if a field has been set.

### GetPartnerEntity

`func (o *TypesOpportunityInfo) GetPartnerEntity() string`

GetPartnerEntity returns the PartnerEntity field if non-nil, zero value otherwise.

### GetPartnerEntityOk

`func (o *TypesOpportunityInfo) GetPartnerEntityOk() (*string, bool)`

GetPartnerEntityOk returns a tuple with the PartnerEntity field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPartnerEntity

`func (o *TypesOpportunityInfo) SetPartnerEntity(v string)`

SetPartnerEntity sets PartnerEntity field to given value.

### HasPartnerEntity

`func (o *TypesOpportunityInfo) HasPartnerEntity() bool`

HasPartnerEntity returns a boolean if a field has been set.

### GetProductCategory

`func (o *TypesOpportunityInfo) GetProductCategory() []string`

GetProductCategory returns the ProductCategory field if non-nil, zero value otherwise.

### GetProductCategoryOk

`func (o *TypesOpportunityInfo) GetProductCategoryOk() (*[]string, bool)`

GetProductCategoryOk returns a tuple with the ProductCategory field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetProductCategory

`func (o *TypesOpportunityInfo) SetProductCategory(v []string)`

SetProductCategory sets ProductCategory field to given value.

### HasProductCategory

`func (o *TypesOpportunityInfo) HasProductCategory() bool`

HasProductCategory returns a boolean if a field has been set.

### GetProductFamily

`func (o *TypesOpportunityInfo) GetProductFamily() []string`

GetProductFamily returns the ProductFamily field if non-nil, zero value otherwise.

### GetProductFamilyOk

`func (o *TypesOpportunityInfo) GetProductFamilyOk() (*[]string, bool)`

GetProductFamilyOk returns a tuple with the ProductFamily field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetProductFamily

`func (o *TypesOpportunityInfo) SetProductFamily(v []string)`

SetProductFamily sets ProductFamily field to given value.

### HasProductFamily

`func (o *TypesOpportunityInfo) HasProductFamily() bool`

HasProductFamily returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


