# OracleListingPricingPlan

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**BillingFrequency** | Pointer to **string** | BillingFrequency is the billing frequency, e.g. MONTHLY (not on METERED plans). | [optional] 
**Description** | Pointer to **string** | Description is the plan description (not on METERED plans). | [optional] 
**Dimensions** | Pointer to [**[]OracleListingUsageDimension**](OracleListingUsageDimension.md) | Dimensions are the plan&#39;s usage dimensions (USAGE_BASED and HYBRID plans only). | [optional] 
**Name** | Pointer to **string** | Name is the plan name. For METERED plans it is Oracle&#39;s metering unit, e.g. PER_OCPU_LINEAR. | [optional] 
**PlanDuration** | Pointer to **string** | PlanDuration is the plan duration, e.g. ANNUAL (not on METERED plans). | [optional] 
**PlanType** | Pointer to **string** | PlanType is the raw plan type: FIXED (SaaS plan), METERED, USAGE_BASED or HYBRID. | [optional] 
**Rates** | Pointer to [**[]OracleListingPricingRate**](OracleListingPricingRate.md) | Rates are the plan&#39;s rates, one per billing currency. | [optional] 

## Methods

### NewOracleListingPricingPlan

`func NewOracleListingPricingPlan() *OracleListingPricingPlan`

NewOracleListingPricingPlan instantiates a new OracleListingPricingPlan object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewOracleListingPricingPlanWithDefaults

`func NewOracleListingPricingPlanWithDefaults() *OracleListingPricingPlan`

NewOracleListingPricingPlanWithDefaults instantiates a new OracleListingPricingPlan object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetBillingFrequency

`func (o *OracleListingPricingPlan) GetBillingFrequency() string`

GetBillingFrequency returns the BillingFrequency field if non-nil, zero value otherwise.

### GetBillingFrequencyOk

`func (o *OracleListingPricingPlan) GetBillingFrequencyOk() (*string, bool)`

GetBillingFrequencyOk returns a tuple with the BillingFrequency field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetBillingFrequency

`func (o *OracleListingPricingPlan) SetBillingFrequency(v string)`

SetBillingFrequency sets BillingFrequency field to given value.

### HasBillingFrequency

`func (o *OracleListingPricingPlan) HasBillingFrequency() bool`

HasBillingFrequency returns a boolean if a field has been set.

### GetDescription

`func (o *OracleListingPricingPlan) GetDescription() string`

GetDescription returns the Description field if non-nil, zero value otherwise.

### GetDescriptionOk

`func (o *OracleListingPricingPlan) GetDescriptionOk() (*string, bool)`

GetDescriptionOk returns a tuple with the Description field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDescription

`func (o *OracleListingPricingPlan) SetDescription(v string)`

SetDescription sets Description field to given value.

### HasDescription

`func (o *OracleListingPricingPlan) HasDescription() bool`

HasDescription returns a boolean if a field has been set.

### GetDimensions

`func (o *OracleListingPricingPlan) GetDimensions() []OracleListingUsageDimension`

GetDimensions returns the Dimensions field if non-nil, zero value otherwise.

### GetDimensionsOk

`func (o *OracleListingPricingPlan) GetDimensionsOk() (*[]OracleListingUsageDimension, bool)`

GetDimensionsOk returns a tuple with the Dimensions field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDimensions

`func (o *OracleListingPricingPlan) SetDimensions(v []OracleListingUsageDimension)`

SetDimensions sets Dimensions field to given value.

### HasDimensions

`func (o *OracleListingPricingPlan) HasDimensions() bool`

HasDimensions returns a boolean if a field has been set.

### GetName

`func (o *OracleListingPricingPlan) GetName() string`

GetName returns the Name field if non-nil, zero value otherwise.

### GetNameOk

`func (o *OracleListingPricingPlan) GetNameOk() (*string, bool)`

GetNameOk returns a tuple with the Name field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetName

`func (o *OracleListingPricingPlan) SetName(v string)`

SetName sets Name field to given value.

### HasName

`func (o *OracleListingPricingPlan) HasName() bool`

HasName returns a boolean if a field has been set.

### GetPlanDuration

`func (o *OracleListingPricingPlan) GetPlanDuration() string`

GetPlanDuration returns the PlanDuration field if non-nil, zero value otherwise.

### GetPlanDurationOk

`func (o *OracleListingPricingPlan) GetPlanDurationOk() (*string, bool)`

GetPlanDurationOk returns a tuple with the PlanDuration field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPlanDuration

`func (o *OracleListingPricingPlan) SetPlanDuration(v string)`

SetPlanDuration sets PlanDuration field to given value.

### HasPlanDuration

`func (o *OracleListingPricingPlan) HasPlanDuration() bool`

HasPlanDuration returns a boolean if a field has been set.

### GetPlanType

`func (o *OracleListingPricingPlan) GetPlanType() string`

GetPlanType returns the PlanType field if non-nil, zero value otherwise.

### GetPlanTypeOk

`func (o *OracleListingPricingPlan) GetPlanTypeOk() (*string, bool)`

GetPlanTypeOk returns a tuple with the PlanType field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPlanType

`func (o *OracleListingPricingPlan) SetPlanType(v string)`

SetPlanType sets PlanType field to given value.

### HasPlanType

`func (o *OracleListingPricingPlan) HasPlanType() bool`

HasPlanType returns a boolean if a field has been set.

### GetRates

`func (o *OracleListingPricingPlan) GetRates() []OracleListingPricingRate`

GetRates returns the Rates field if non-nil, zero value otherwise.

### GetRatesOk

`func (o *OracleListingPricingPlan) GetRatesOk() (*[]OracleListingPricingRate, bool)`

GetRatesOk returns a tuple with the Rates field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRates

`func (o *OracleListingPricingPlan) SetRates(v []OracleListingPricingRate)`

SetRates sets Rates field to given value.

### HasRates

`func (o *OracleListingPricingPlan) HasRates() bool`

HasRates returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


