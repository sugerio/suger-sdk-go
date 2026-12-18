# SnowflakeListingPricingPlan

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Currency** | Pointer to **string** |  | [optional] 
**Description** | Pointer to **string** |  | [optional] 
**IsDefault** | Pointer to **bool** | Whether the plan is the listing&#39;s default (public) offer. Nil when Snowflake does not report it. | [optional] 
**PlanSubType** | Pointer to **string** | For subscriptions INSTALLMENTS or FIXED; for usage PER_QUERY, COMPUTE_POOL_SURCHARGE or CUSTOM_BILLING. | [optional] 
**PlanType** | Pointer to **string** | SUBSCRIPTION or USAGE. | [optional] 

## Methods

### NewSnowflakeListingPricingPlan

`func NewSnowflakeListingPricingPlan() *SnowflakeListingPricingPlan`

NewSnowflakeListingPricingPlan instantiates a new SnowflakeListingPricingPlan object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewSnowflakeListingPricingPlanWithDefaults

`func NewSnowflakeListingPricingPlanWithDefaults() *SnowflakeListingPricingPlan`

NewSnowflakeListingPricingPlanWithDefaults instantiates a new SnowflakeListingPricingPlan object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetCurrency

`func (o *SnowflakeListingPricingPlan) GetCurrency() string`

GetCurrency returns the Currency field if non-nil, zero value otherwise.

### GetCurrencyOk

`func (o *SnowflakeListingPricingPlan) GetCurrencyOk() (*string, bool)`

GetCurrencyOk returns a tuple with the Currency field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCurrency

`func (o *SnowflakeListingPricingPlan) SetCurrency(v string)`

SetCurrency sets Currency field to given value.

### HasCurrency

`func (o *SnowflakeListingPricingPlan) HasCurrency() bool`

HasCurrency returns a boolean if a field has been set.

### GetDescription

`func (o *SnowflakeListingPricingPlan) GetDescription() string`

GetDescription returns the Description field if non-nil, zero value otherwise.

### GetDescriptionOk

`func (o *SnowflakeListingPricingPlan) GetDescriptionOk() (*string, bool)`

GetDescriptionOk returns a tuple with the Description field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDescription

`func (o *SnowflakeListingPricingPlan) SetDescription(v string)`

SetDescription sets Description field to given value.

### HasDescription

`func (o *SnowflakeListingPricingPlan) HasDescription() bool`

HasDescription returns a boolean if a field has been set.

### GetIsDefault

`func (o *SnowflakeListingPricingPlan) GetIsDefault() bool`

GetIsDefault returns the IsDefault field if non-nil, zero value otherwise.

### GetIsDefaultOk

`func (o *SnowflakeListingPricingPlan) GetIsDefaultOk() (*bool, bool)`

GetIsDefaultOk returns a tuple with the IsDefault field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetIsDefault

`func (o *SnowflakeListingPricingPlan) SetIsDefault(v bool)`

SetIsDefault sets IsDefault field to given value.

### HasIsDefault

`func (o *SnowflakeListingPricingPlan) HasIsDefault() bool`

HasIsDefault returns a boolean if a field has been set.

### GetPlanSubType

`func (o *SnowflakeListingPricingPlan) GetPlanSubType() string`

GetPlanSubType returns the PlanSubType field if non-nil, zero value otherwise.

### GetPlanSubTypeOk

`func (o *SnowflakeListingPricingPlan) GetPlanSubTypeOk() (*string, bool)`

GetPlanSubTypeOk returns a tuple with the PlanSubType field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPlanSubType

`func (o *SnowflakeListingPricingPlan) SetPlanSubType(v string)`

SetPlanSubType sets PlanSubType field to given value.

### HasPlanSubType

`func (o *SnowflakeListingPricingPlan) HasPlanSubType() bool`

HasPlanSubType returns a boolean if a field has been set.

### GetPlanType

`func (o *SnowflakeListingPricingPlan) GetPlanType() string`

GetPlanType returns the PlanType field if non-nil, zero value otherwise.

### GetPlanTypeOk

`func (o *SnowflakeListingPricingPlan) GetPlanTypeOk() (*string, bool)`

GetPlanTypeOk returns a tuple with the PlanType field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPlanType

`func (o *SnowflakeListingPricingPlan) SetPlanType(v string)`

SetPlanType sets PlanType field to given value.

### HasPlanType

`func (o *SnowflakeListingPricingPlan) HasPlanType() bool`

HasPlanType returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


