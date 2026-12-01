# AzureMarketplacePriceAndAvailabilityPrivateOfferPlan

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Schema** | Pointer to **string** |  | [optional] 
**AutoActivation** | Pointer to **bool** | Requests that Azure activate the SaaS subscription automatically when the customer purchases the private offer. Defined on the 2026-07-01(-preview1)+ pricing schema, which every outbound plan resource is created on. omitempty keeps the field out of payloads that must not carry it: VM software reservations and container system-meter plans, which price no SaaS subscription for Azure to activate. | [optional] 
**AutoActivationConfiguration** | Pointer to [**AzureMarketplacePrivateOfferPlanAutoActivationConfiguration**](AzureMarketplacePrivateOfferPlanAutoActivationConfiguration.md) | When the subscription activates and billing starts, for a single-click purchase offer (private-offer plan schema 2026-09-01+). Absent: at purchase (\&quot;Immediate start\&quot;). Set: on activationDate, which Partner Center requires to be after the offer&#39;s expiry date and at most one year ahead (\&quot;Future start date\&quot;). Only sent on a plan that requests auto-activation under single-click purchase; dropped elsewhere. | [optional] 
**ExternalId** | Pointer to **string** | The azure plan external ID (e.g., the plan slug visible in the marketplace URL). | [optional] 
**Id** | Pointer to **string** |  | [optional] 
**LifecycleState** | Pointer to [**AzureMarketplaceResourceLifecycleState**](AzureMarketplaceResourceLifecycleState.md) |  | [optional] 
**OfferPricingType** | Pointer to [**AzureMarketplaceOfferPricingType**](AzureMarketplaceOfferPricingType.md) | default \&quot;editExistingOfferPricingOnly\&quot; | [optional] 
**Plan** | Pointer to **string** |  | [optional] 
**PlanName** | Pointer to **string** | The azure plan friendly name, from the Azure Marketplace. | [optional] 
**Pricing** | Pointer to [**AzureMarketplacePriceAndAvailabilityPrivateOfferPrice**](AzureMarketplacePriceAndAvailabilityPrivateOfferPrice.md) |  | [optional] 
**Product** | Pointer to **string** |  | [optional] 
**ResourceName** | Pointer to **string** |  | [optional] 
**SoftwareReservation** | Pointer to [**AzureMarketplacePriceAndAvailabilityPrivateOfferPlanSoftwareReservation**](AzureMarketplacePriceAndAvailabilityPrivateOfferPlanSoftwareReservation.md) |  | [optional] 
**SubType** | Pointer to **string** | The plan subType for AzureApplication-type products (e.g., \&quot;solution-template\&quot;, \&quot;managed-application\&quot;). Preserved from the AzureProductVariant.SubType during product sync. | [optional] 
**Validations** | Pointer to [**[]AzureMarketplaceValidation**](AzureMarketplaceValidation.md) |  | [optional] 
**Visibility** | Pointer to **string** | default \&quot;visible\&quot; | [optional] 

## Methods

### NewAzureMarketplacePriceAndAvailabilityPrivateOfferPlan

`func NewAzureMarketplacePriceAndAvailabilityPrivateOfferPlan() *AzureMarketplacePriceAndAvailabilityPrivateOfferPlan`

NewAzureMarketplacePriceAndAvailabilityPrivateOfferPlan instantiates a new AzureMarketplacePriceAndAvailabilityPrivateOfferPlan object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewAzureMarketplacePriceAndAvailabilityPrivateOfferPlanWithDefaults

`func NewAzureMarketplacePriceAndAvailabilityPrivateOfferPlanWithDefaults() *AzureMarketplacePriceAndAvailabilityPrivateOfferPlan`

NewAzureMarketplacePriceAndAvailabilityPrivateOfferPlanWithDefaults instantiates a new AzureMarketplacePriceAndAvailabilityPrivateOfferPlan object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetSchema

`func (o *AzureMarketplacePriceAndAvailabilityPrivateOfferPlan) GetSchema() string`

GetSchema returns the Schema field if non-nil, zero value otherwise.

### GetSchemaOk

`func (o *AzureMarketplacePriceAndAvailabilityPrivateOfferPlan) GetSchemaOk() (*string, bool)`

GetSchemaOk returns a tuple with the Schema field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSchema

`func (o *AzureMarketplacePriceAndAvailabilityPrivateOfferPlan) SetSchema(v string)`

SetSchema sets Schema field to given value.

### HasSchema

`func (o *AzureMarketplacePriceAndAvailabilityPrivateOfferPlan) HasSchema() bool`

HasSchema returns a boolean if a field has been set.

### GetAutoActivation

`func (o *AzureMarketplacePriceAndAvailabilityPrivateOfferPlan) GetAutoActivation() bool`

GetAutoActivation returns the AutoActivation field if non-nil, zero value otherwise.

### GetAutoActivationOk

`func (o *AzureMarketplacePriceAndAvailabilityPrivateOfferPlan) GetAutoActivationOk() (*bool, bool)`

GetAutoActivationOk returns a tuple with the AutoActivation field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAutoActivation

`func (o *AzureMarketplacePriceAndAvailabilityPrivateOfferPlan) SetAutoActivation(v bool)`

SetAutoActivation sets AutoActivation field to given value.

### HasAutoActivation

`func (o *AzureMarketplacePriceAndAvailabilityPrivateOfferPlan) HasAutoActivation() bool`

HasAutoActivation returns a boolean if a field has been set.

### GetAutoActivationConfiguration

`func (o *AzureMarketplacePriceAndAvailabilityPrivateOfferPlan) GetAutoActivationConfiguration() AzureMarketplacePrivateOfferPlanAutoActivationConfiguration`

GetAutoActivationConfiguration returns the AutoActivationConfiguration field if non-nil, zero value otherwise.

### GetAutoActivationConfigurationOk

`func (o *AzureMarketplacePriceAndAvailabilityPrivateOfferPlan) GetAutoActivationConfigurationOk() (*AzureMarketplacePrivateOfferPlanAutoActivationConfiguration, bool)`

GetAutoActivationConfigurationOk returns a tuple with the AutoActivationConfiguration field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAutoActivationConfiguration

`func (o *AzureMarketplacePriceAndAvailabilityPrivateOfferPlan) SetAutoActivationConfiguration(v AzureMarketplacePrivateOfferPlanAutoActivationConfiguration)`

SetAutoActivationConfiguration sets AutoActivationConfiguration field to given value.

### HasAutoActivationConfiguration

`func (o *AzureMarketplacePriceAndAvailabilityPrivateOfferPlan) HasAutoActivationConfiguration() bool`

HasAutoActivationConfiguration returns a boolean if a field has been set.

### GetExternalId

`func (o *AzureMarketplacePriceAndAvailabilityPrivateOfferPlan) GetExternalId() string`

GetExternalId returns the ExternalId field if non-nil, zero value otherwise.

### GetExternalIdOk

`func (o *AzureMarketplacePriceAndAvailabilityPrivateOfferPlan) GetExternalIdOk() (*string, bool)`

GetExternalIdOk returns a tuple with the ExternalId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetExternalId

`func (o *AzureMarketplacePriceAndAvailabilityPrivateOfferPlan) SetExternalId(v string)`

SetExternalId sets ExternalId field to given value.

### HasExternalId

`func (o *AzureMarketplacePriceAndAvailabilityPrivateOfferPlan) HasExternalId() bool`

HasExternalId returns a boolean if a field has been set.

### GetId

`func (o *AzureMarketplacePriceAndAvailabilityPrivateOfferPlan) GetId() string`

GetId returns the Id field if non-nil, zero value otherwise.

### GetIdOk

`func (o *AzureMarketplacePriceAndAvailabilityPrivateOfferPlan) GetIdOk() (*string, bool)`

GetIdOk returns a tuple with the Id field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetId

`func (o *AzureMarketplacePriceAndAvailabilityPrivateOfferPlan) SetId(v string)`

SetId sets Id field to given value.

### HasId

`func (o *AzureMarketplacePriceAndAvailabilityPrivateOfferPlan) HasId() bool`

HasId returns a boolean if a field has been set.

### GetLifecycleState

`func (o *AzureMarketplacePriceAndAvailabilityPrivateOfferPlan) GetLifecycleState() AzureMarketplaceResourceLifecycleState`

GetLifecycleState returns the LifecycleState field if non-nil, zero value otherwise.

### GetLifecycleStateOk

`func (o *AzureMarketplacePriceAndAvailabilityPrivateOfferPlan) GetLifecycleStateOk() (*AzureMarketplaceResourceLifecycleState, bool)`

GetLifecycleStateOk returns a tuple with the LifecycleState field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLifecycleState

`func (o *AzureMarketplacePriceAndAvailabilityPrivateOfferPlan) SetLifecycleState(v AzureMarketplaceResourceLifecycleState)`

SetLifecycleState sets LifecycleState field to given value.

### HasLifecycleState

`func (o *AzureMarketplacePriceAndAvailabilityPrivateOfferPlan) HasLifecycleState() bool`

HasLifecycleState returns a boolean if a field has been set.

### GetOfferPricingType

`func (o *AzureMarketplacePriceAndAvailabilityPrivateOfferPlan) GetOfferPricingType() AzureMarketplaceOfferPricingType`

GetOfferPricingType returns the OfferPricingType field if non-nil, zero value otherwise.

### GetOfferPricingTypeOk

`func (o *AzureMarketplacePriceAndAvailabilityPrivateOfferPlan) GetOfferPricingTypeOk() (*AzureMarketplaceOfferPricingType, bool)`

GetOfferPricingTypeOk returns a tuple with the OfferPricingType field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetOfferPricingType

`func (o *AzureMarketplacePriceAndAvailabilityPrivateOfferPlan) SetOfferPricingType(v AzureMarketplaceOfferPricingType)`

SetOfferPricingType sets OfferPricingType field to given value.

### HasOfferPricingType

`func (o *AzureMarketplacePriceAndAvailabilityPrivateOfferPlan) HasOfferPricingType() bool`

HasOfferPricingType returns a boolean if a field has been set.

### GetPlan

`func (o *AzureMarketplacePriceAndAvailabilityPrivateOfferPlan) GetPlan() string`

GetPlan returns the Plan field if non-nil, zero value otherwise.

### GetPlanOk

`func (o *AzureMarketplacePriceAndAvailabilityPrivateOfferPlan) GetPlanOk() (*string, bool)`

GetPlanOk returns a tuple with the Plan field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPlan

`func (o *AzureMarketplacePriceAndAvailabilityPrivateOfferPlan) SetPlan(v string)`

SetPlan sets Plan field to given value.

### HasPlan

`func (o *AzureMarketplacePriceAndAvailabilityPrivateOfferPlan) HasPlan() bool`

HasPlan returns a boolean if a field has been set.

### GetPlanName

`func (o *AzureMarketplacePriceAndAvailabilityPrivateOfferPlan) GetPlanName() string`

GetPlanName returns the PlanName field if non-nil, zero value otherwise.

### GetPlanNameOk

`func (o *AzureMarketplacePriceAndAvailabilityPrivateOfferPlan) GetPlanNameOk() (*string, bool)`

GetPlanNameOk returns a tuple with the PlanName field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPlanName

`func (o *AzureMarketplacePriceAndAvailabilityPrivateOfferPlan) SetPlanName(v string)`

SetPlanName sets PlanName field to given value.

### HasPlanName

`func (o *AzureMarketplacePriceAndAvailabilityPrivateOfferPlan) HasPlanName() bool`

HasPlanName returns a boolean if a field has been set.

### GetPricing

`func (o *AzureMarketplacePriceAndAvailabilityPrivateOfferPlan) GetPricing() AzureMarketplacePriceAndAvailabilityPrivateOfferPrice`

GetPricing returns the Pricing field if non-nil, zero value otherwise.

### GetPricingOk

`func (o *AzureMarketplacePriceAndAvailabilityPrivateOfferPlan) GetPricingOk() (*AzureMarketplacePriceAndAvailabilityPrivateOfferPrice, bool)`

GetPricingOk returns a tuple with the Pricing field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPricing

`func (o *AzureMarketplacePriceAndAvailabilityPrivateOfferPlan) SetPricing(v AzureMarketplacePriceAndAvailabilityPrivateOfferPrice)`

SetPricing sets Pricing field to given value.

### HasPricing

`func (o *AzureMarketplacePriceAndAvailabilityPrivateOfferPlan) HasPricing() bool`

HasPricing returns a boolean if a field has been set.

### GetProduct

`func (o *AzureMarketplacePriceAndAvailabilityPrivateOfferPlan) GetProduct() string`

GetProduct returns the Product field if non-nil, zero value otherwise.

### GetProductOk

`func (o *AzureMarketplacePriceAndAvailabilityPrivateOfferPlan) GetProductOk() (*string, bool)`

GetProductOk returns a tuple with the Product field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetProduct

`func (o *AzureMarketplacePriceAndAvailabilityPrivateOfferPlan) SetProduct(v string)`

SetProduct sets Product field to given value.

### HasProduct

`func (o *AzureMarketplacePriceAndAvailabilityPrivateOfferPlan) HasProduct() bool`

HasProduct returns a boolean if a field has been set.

### GetResourceName

`func (o *AzureMarketplacePriceAndAvailabilityPrivateOfferPlan) GetResourceName() string`

GetResourceName returns the ResourceName field if non-nil, zero value otherwise.

### GetResourceNameOk

`func (o *AzureMarketplacePriceAndAvailabilityPrivateOfferPlan) GetResourceNameOk() (*string, bool)`

GetResourceNameOk returns a tuple with the ResourceName field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetResourceName

`func (o *AzureMarketplacePriceAndAvailabilityPrivateOfferPlan) SetResourceName(v string)`

SetResourceName sets ResourceName field to given value.

### HasResourceName

`func (o *AzureMarketplacePriceAndAvailabilityPrivateOfferPlan) HasResourceName() bool`

HasResourceName returns a boolean if a field has been set.

### GetSoftwareReservation

`func (o *AzureMarketplacePriceAndAvailabilityPrivateOfferPlan) GetSoftwareReservation() AzureMarketplacePriceAndAvailabilityPrivateOfferPlanSoftwareReservation`

GetSoftwareReservation returns the SoftwareReservation field if non-nil, zero value otherwise.

### GetSoftwareReservationOk

`func (o *AzureMarketplacePriceAndAvailabilityPrivateOfferPlan) GetSoftwareReservationOk() (*AzureMarketplacePriceAndAvailabilityPrivateOfferPlanSoftwareReservation, bool)`

GetSoftwareReservationOk returns a tuple with the SoftwareReservation field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSoftwareReservation

`func (o *AzureMarketplacePriceAndAvailabilityPrivateOfferPlan) SetSoftwareReservation(v AzureMarketplacePriceAndAvailabilityPrivateOfferPlanSoftwareReservation)`

SetSoftwareReservation sets SoftwareReservation field to given value.

### HasSoftwareReservation

`func (o *AzureMarketplacePriceAndAvailabilityPrivateOfferPlan) HasSoftwareReservation() bool`

HasSoftwareReservation returns a boolean if a field has been set.

### GetSubType

`func (o *AzureMarketplacePriceAndAvailabilityPrivateOfferPlan) GetSubType() string`

GetSubType returns the SubType field if non-nil, zero value otherwise.

### GetSubTypeOk

`func (o *AzureMarketplacePriceAndAvailabilityPrivateOfferPlan) GetSubTypeOk() (*string, bool)`

GetSubTypeOk returns a tuple with the SubType field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSubType

`func (o *AzureMarketplacePriceAndAvailabilityPrivateOfferPlan) SetSubType(v string)`

SetSubType sets SubType field to given value.

### HasSubType

`func (o *AzureMarketplacePriceAndAvailabilityPrivateOfferPlan) HasSubType() bool`

HasSubType returns a boolean if a field has been set.

### GetValidations

`func (o *AzureMarketplacePriceAndAvailabilityPrivateOfferPlan) GetValidations() []AzureMarketplaceValidation`

GetValidations returns the Validations field if non-nil, zero value otherwise.

### GetValidationsOk

`func (o *AzureMarketplacePriceAndAvailabilityPrivateOfferPlan) GetValidationsOk() (*[]AzureMarketplaceValidation, bool)`

GetValidationsOk returns a tuple with the Validations field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetValidations

`func (o *AzureMarketplacePriceAndAvailabilityPrivateOfferPlan) SetValidations(v []AzureMarketplaceValidation)`

SetValidations sets Validations field to given value.

### HasValidations

`func (o *AzureMarketplacePriceAndAvailabilityPrivateOfferPlan) HasValidations() bool`

HasValidations returns a boolean if a field has been set.

### GetVisibility

`func (o *AzureMarketplacePriceAndAvailabilityPrivateOfferPlan) GetVisibility() string`

GetVisibility returns the Visibility field if non-nil, zero value otherwise.

### GetVisibilityOk

`func (o *AzureMarketplacePriceAndAvailabilityPrivateOfferPlan) GetVisibilityOk() (*string, bool)`

GetVisibilityOk returns a tuple with the Visibility field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetVisibility

`func (o *AzureMarketplacePriceAndAvailabilityPrivateOfferPlan) SetVisibility(v string)`

SetVisibility sets Visibility field to given value.

### HasVisibility

`func (o *AzureMarketplacePriceAndAvailabilityPrivateOfferPlan) HasVisibility() bool`

HasVisibility returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


