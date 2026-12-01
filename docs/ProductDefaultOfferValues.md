# ProductDefaultOfferValues

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**AttachStandardContract** | Pointer to **bool** | AttachStandardContract toggles the \&quot;attach standard contract\&quot; behavior on the GCP private-offer form (corresponds to the form&#39;s attachEula/attachEulaType&#x3D;SCMP). | [optional] 
**DealType** | Pointer to [**GcpMarketplaceOfferDealType**](GcpMarketplaceOfferDealType.md) | DealType is the GCP offer deal type. Empty/OFFER_DEAL_TYPE_UNSPECIFIED means \&quot;New\&quot;. | [optional] 
**EulaType** | Pointer to [**EulaType**](EulaType.md) | EulaType selects between SCMP (standard) and CUSTOM EULA for GCP private offers. | [optional] 
**EulaUrl** | Pointer to **string** | EulaUrl is required when EulaType is CUSTOM; ignored otherwise. | [optional] 
**PlanName** | Pointer to **string** | PlanName maps to GcpMarketplaceProductPurchaseOptionSpec.Name on the product. Resolved against product catalog at apply time to recover the full plan object. | [optional] 
**UsagePlanPriceModel** | Pointer to [**GcpMarketplaceUsagePlanPriceModel**](GcpMarketplaceUsagePlanPriceModel.md) | UsagePlanPriceModel is the GCP usage-plan price model. Only relevant when the selected plan is USAGE-based. | [optional] 

## Methods

### NewProductDefaultOfferValues

`func NewProductDefaultOfferValues() *ProductDefaultOfferValues`

NewProductDefaultOfferValues instantiates a new ProductDefaultOfferValues object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewProductDefaultOfferValuesWithDefaults

`func NewProductDefaultOfferValuesWithDefaults() *ProductDefaultOfferValues`

NewProductDefaultOfferValuesWithDefaults instantiates a new ProductDefaultOfferValues object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetAttachStandardContract

`func (o *ProductDefaultOfferValues) GetAttachStandardContract() bool`

GetAttachStandardContract returns the AttachStandardContract field if non-nil, zero value otherwise.

### GetAttachStandardContractOk

`func (o *ProductDefaultOfferValues) GetAttachStandardContractOk() (*bool, bool)`

GetAttachStandardContractOk returns a tuple with the AttachStandardContract field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAttachStandardContract

`func (o *ProductDefaultOfferValues) SetAttachStandardContract(v bool)`

SetAttachStandardContract sets AttachStandardContract field to given value.

### HasAttachStandardContract

`func (o *ProductDefaultOfferValues) HasAttachStandardContract() bool`

HasAttachStandardContract returns a boolean if a field has been set.

### GetDealType

`func (o *ProductDefaultOfferValues) GetDealType() GcpMarketplaceOfferDealType`

GetDealType returns the DealType field if non-nil, zero value otherwise.

### GetDealTypeOk

`func (o *ProductDefaultOfferValues) GetDealTypeOk() (*GcpMarketplaceOfferDealType, bool)`

GetDealTypeOk returns a tuple with the DealType field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDealType

`func (o *ProductDefaultOfferValues) SetDealType(v GcpMarketplaceOfferDealType)`

SetDealType sets DealType field to given value.

### HasDealType

`func (o *ProductDefaultOfferValues) HasDealType() bool`

HasDealType returns a boolean if a field has been set.

### GetEulaType

`func (o *ProductDefaultOfferValues) GetEulaType() EulaType`

GetEulaType returns the EulaType field if non-nil, zero value otherwise.

### GetEulaTypeOk

`func (o *ProductDefaultOfferValues) GetEulaTypeOk() (*EulaType, bool)`

GetEulaTypeOk returns a tuple with the EulaType field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetEulaType

`func (o *ProductDefaultOfferValues) SetEulaType(v EulaType)`

SetEulaType sets EulaType field to given value.

### HasEulaType

`func (o *ProductDefaultOfferValues) HasEulaType() bool`

HasEulaType returns a boolean if a field has been set.

### GetEulaUrl

`func (o *ProductDefaultOfferValues) GetEulaUrl() string`

GetEulaUrl returns the EulaUrl field if non-nil, zero value otherwise.

### GetEulaUrlOk

`func (o *ProductDefaultOfferValues) GetEulaUrlOk() (*string, bool)`

GetEulaUrlOk returns a tuple with the EulaUrl field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetEulaUrl

`func (o *ProductDefaultOfferValues) SetEulaUrl(v string)`

SetEulaUrl sets EulaUrl field to given value.

### HasEulaUrl

`func (o *ProductDefaultOfferValues) HasEulaUrl() bool`

HasEulaUrl returns a boolean if a field has been set.

### GetPlanName

`func (o *ProductDefaultOfferValues) GetPlanName() string`

GetPlanName returns the PlanName field if non-nil, zero value otherwise.

### GetPlanNameOk

`func (o *ProductDefaultOfferValues) GetPlanNameOk() (*string, bool)`

GetPlanNameOk returns a tuple with the PlanName field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPlanName

`func (o *ProductDefaultOfferValues) SetPlanName(v string)`

SetPlanName sets PlanName field to given value.

### HasPlanName

`func (o *ProductDefaultOfferValues) HasPlanName() bool`

HasPlanName returns a boolean if a field has been set.

### GetUsagePlanPriceModel

`func (o *ProductDefaultOfferValues) GetUsagePlanPriceModel() GcpMarketplaceUsagePlanPriceModel`

GetUsagePlanPriceModel returns the UsagePlanPriceModel field if non-nil, zero value otherwise.

### GetUsagePlanPriceModelOk

`func (o *ProductDefaultOfferValues) GetUsagePlanPriceModelOk() (*GcpMarketplaceUsagePlanPriceModel, bool)`

GetUsagePlanPriceModelOk returns a tuple with the UsagePlanPriceModel field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetUsagePlanPriceModel

`func (o *ProductDefaultOfferValues) SetUsagePlanPriceModel(v GcpMarketplaceUsagePlanPriceModel)`

SetUsagePlanPriceModel sets UsagePlanPriceModel field to given value.

### HasUsagePlanPriceModel

`func (o *ProductDefaultOfferValues) HasUsagePlanPriceModel() bool`

HasUsagePlanPriceModel returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


