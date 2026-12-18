# SnowflakeListingAccess

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**AccessEndOn** | Pointer to **time.Time** | When the subscription term ends. Nil for usage-based plans. | [optional] 
**ConsumerAccountLocator** | Pointer to **string** |  | [optional] 
**ConsumerAccountName** | Pointer to **string** |  | [optional] 
**ConsumerOrganizationName** | Pointer to **string** |  | [optional] 
**ConsumerSnowflakeRegion** | Pointer to **string** |  | [optional] 
**CurrentPricingPlan** | Pointer to [**SnowflakeListingPricingPlan**](SnowflakeListingPricingPlan.md) |  | [optional] 
**CurrentPricingPlanEndOn** | Pointer to **time.Time** |  | [optional] 
**CurrentPricingPlanStartOn** | Pointer to **time.Time** |  | [optional] 
**EventDate** | Pointer to **time.Time** | When Snowflake wrote the row (the change event time). | [optional] 
**IsConsumerAutoRenewalEnabled** | Pointer to **bool** | Whether the consumer enabled auto-renewal (subscription plans only). | [optional] 
**ListingDisplayName** | Pointer to **string** |  | [optional] 
**ListingGlobalName** | Pointer to **string** |  | [optional] 
**ListingName** | Pointer to **string** |  | [optional] 
**PurchaseState** | Pointer to **string** | The consumer&#39;s access state: TRIAL, PURCHASED, EXPIRED or DELETED. | [optional] 
**TrialEndOn** | Pointer to **time.Time** |  | [optional] 

## Methods

### NewSnowflakeListingAccess

`func NewSnowflakeListingAccess() *SnowflakeListingAccess`

NewSnowflakeListingAccess instantiates a new SnowflakeListingAccess object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewSnowflakeListingAccessWithDefaults

`func NewSnowflakeListingAccessWithDefaults() *SnowflakeListingAccess`

NewSnowflakeListingAccessWithDefaults instantiates a new SnowflakeListingAccess object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetAccessEndOn

`func (o *SnowflakeListingAccess) GetAccessEndOn() time.Time`

GetAccessEndOn returns the AccessEndOn field if non-nil, zero value otherwise.

### GetAccessEndOnOk

`func (o *SnowflakeListingAccess) GetAccessEndOnOk() (*time.Time, bool)`

GetAccessEndOnOk returns a tuple with the AccessEndOn field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAccessEndOn

`func (o *SnowflakeListingAccess) SetAccessEndOn(v time.Time)`

SetAccessEndOn sets AccessEndOn field to given value.

### HasAccessEndOn

`func (o *SnowflakeListingAccess) HasAccessEndOn() bool`

HasAccessEndOn returns a boolean if a field has been set.

### GetConsumerAccountLocator

`func (o *SnowflakeListingAccess) GetConsumerAccountLocator() string`

GetConsumerAccountLocator returns the ConsumerAccountLocator field if non-nil, zero value otherwise.

### GetConsumerAccountLocatorOk

`func (o *SnowflakeListingAccess) GetConsumerAccountLocatorOk() (*string, bool)`

GetConsumerAccountLocatorOk returns a tuple with the ConsumerAccountLocator field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetConsumerAccountLocator

`func (o *SnowflakeListingAccess) SetConsumerAccountLocator(v string)`

SetConsumerAccountLocator sets ConsumerAccountLocator field to given value.

### HasConsumerAccountLocator

`func (o *SnowflakeListingAccess) HasConsumerAccountLocator() bool`

HasConsumerAccountLocator returns a boolean if a field has been set.

### GetConsumerAccountName

`func (o *SnowflakeListingAccess) GetConsumerAccountName() string`

GetConsumerAccountName returns the ConsumerAccountName field if non-nil, zero value otherwise.

### GetConsumerAccountNameOk

`func (o *SnowflakeListingAccess) GetConsumerAccountNameOk() (*string, bool)`

GetConsumerAccountNameOk returns a tuple with the ConsumerAccountName field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetConsumerAccountName

`func (o *SnowflakeListingAccess) SetConsumerAccountName(v string)`

SetConsumerAccountName sets ConsumerAccountName field to given value.

### HasConsumerAccountName

`func (o *SnowflakeListingAccess) HasConsumerAccountName() bool`

HasConsumerAccountName returns a boolean if a field has been set.

### GetConsumerOrganizationName

`func (o *SnowflakeListingAccess) GetConsumerOrganizationName() string`

GetConsumerOrganizationName returns the ConsumerOrganizationName field if non-nil, zero value otherwise.

### GetConsumerOrganizationNameOk

`func (o *SnowflakeListingAccess) GetConsumerOrganizationNameOk() (*string, bool)`

GetConsumerOrganizationNameOk returns a tuple with the ConsumerOrganizationName field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetConsumerOrganizationName

`func (o *SnowflakeListingAccess) SetConsumerOrganizationName(v string)`

SetConsumerOrganizationName sets ConsumerOrganizationName field to given value.

### HasConsumerOrganizationName

`func (o *SnowflakeListingAccess) HasConsumerOrganizationName() bool`

HasConsumerOrganizationName returns a boolean if a field has been set.

### GetConsumerSnowflakeRegion

`func (o *SnowflakeListingAccess) GetConsumerSnowflakeRegion() string`

GetConsumerSnowflakeRegion returns the ConsumerSnowflakeRegion field if non-nil, zero value otherwise.

### GetConsumerSnowflakeRegionOk

`func (o *SnowflakeListingAccess) GetConsumerSnowflakeRegionOk() (*string, bool)`

GetConsumerSnowflakeRegionOk returns a tuple with the ConsumerSnowflakeRegion field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetConsumerSnowflakeRegion

`func (o *SnowflakeListingAccess) SetConsumerSnowflakeRegion(v string)`

SetConsumerSnowflakeRegion sets ConsumerSnowflakeRegion field to given value.

### HasConsumerSnowflakeRegion

`func (o *SnowflakeListingAccess) HasConsumerSnowflakeRegion() bool`

HasConsumerSnowflakeRegion returns a boolean if a field has been set.

### GetCurrentPricingPlan

`func (o *SnowflakeListingAccess) GetCurrentPricingPlan() SnowflakeListingPricingPlan`

GetCurrentPricingPlan returns the CurrentPricingPlan field if non-nil, zero value otherwise.

### GetCurrentPricingPlanOk

`func (o *SnowflakeListingAccess) GetCurrentPricingPlanOk() (*SnowflakeListingPricingPlan, bool)`

GetCurrentPricingPlanOk returns a tuple with the CurrentPricingPlan field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCurrentPricingPlan

`func (o *SnowflakeListingAccess) SetCurrentPricingPlan(v SnowflakeListingPricingPlan)`

SetCurrentPricingPlan sets CurrentPricingPlan field to given value.

### HasCurrentPricingPlan

`func (o *SnowflakeListingAccess) HasCurrentPricingPlan() bool`

HasCurrentPricingPlan returns a boolean if a field has been set.

### GetCurrentPricingPlanEndOn

`func (o *SnowflakeListingAccess) GetCurrentPricingPlanEndOn() time.Time`

GetCurrentPricingPlanEndOn returns the CurrentPricingPlanEndOn field if non-nil, zero value otherwise.

### GetCurrentPricingPlanEndOnOk

`func (o *SnowflakeListingAccess) GetCurrentPricingPlanEndOnOk() (*time.Time, bool)`

GetCurrentPricingPlanEndOnOk returns a tuple with the CurrentPricingPlanEndOn field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCurrentPricingPlanEndOn

`func (o *SnowflakeListingAccess) SetCurrentPricingPlanEndOn(v time.Time)`

SetCurrentPricingPlanEndOn sets CurrentPricingPlanEndOn field to given value.

### HasCurrentPricingPlanEndOn

`func (o *SnowflakeListingAccess) HasCurrentPricingPlanEndOn() bool`

HasCurrentPricingPlanEndOn returns a boolean if a field has been set.

### GetCurrentPricingPlanStartOn

`func (o *SnowflakeListingAccess) GetCurrentPricingPlanStartOn() time.Time`

GetCurrentPricingPlanStartOn returns the CurrentPricingPlanStartOn field if non-nil, zero value otherwise.

### GetCurrentPricingPlanStartOnOk

`func (o *SnowflakeListingAccess) GetCurrentPricingPlanStartOnOk() (*time.Time, bool)`

GetCurrentPricingPlanStartOnOk returns a tuple with the CurrentPricingPlanStartOn field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCurrentPricingPlanStartOn

`func (o *SnowflakeListingAccess) SetCurrentPricingPlanStartOn(v time.Time)`

SetCurrentPricingPlanStartOn sets CurrentPricingPlanStartOn field to given value.

### HasCurrentPricingPlanStartOn

`func (o *SnowflakeListingAccess) HasCurrentPricingPlanStartOn() bool`

HasCurrentPricingPlanStartOn returns a boolean if a field has been set.

### GetEventDate

`func (o *SnowflakeListingAccess) GetEventDate() time.Time`

GetEventDate returns the EventDate field if non-nil, zero value otherwise.

### GetEventDateOk

`func (o *SnowflakeListingAccess) GetEventDateOk() (*time.Time, bool)`

GetEventDateOk returns a tuple with the EventDate field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetEventDate

`func (o *SnowflakeListingAccess) SetEventDate(v time.Time)`

SetEventDate sets EventDate field to given value.

### HasEventDate

`func (o *SnowflakeListingAccess) HasEventDate() bool`

HasEventDate returns a boolean if a field has been set.

### GetIsConsumerAutoRenewalEnabled

`func (o *SnowflakeListingAccess) GetIsConsumerAutoRenewalEnabled() bool`

GetIsConsumerAutoRenewalEnabled returns the IsConsumerAutoRenewalEnabled field if non-nil, zero value otherwise.

### GetIsConsumerAutoRenewalEnabledOk

`func (o *SnowflakeListingAccess) GetIsConsumerAutoRenewalEnabledOk() (*bool, bool)`

GetIsConsumerAutoRenewalEnabledOk returns a tuple with the IsConsumerAutoRenewalEnabled field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetIsConsumerAutoRenewalEnabled

`func (o *SnowflakeListingAccess) SetIsConsumerAutoRenewalEnabled(v bool)`

SetIsConsumerAutoRenewalEnabled sets IsConsumerAutoRenewalEnabled field to given value.

### HasIsConsumerAutoRenewalEnabled

`func (o *SnowflakeListingAccess) HasIsConsumerAutoRenewalEnabled() bool`

HasIsConsumerAutoRenewalEnabled returns a boolean if a field has been set.

### GetListingDisplayName

`func (o *SnowflakeListingAccess) GetListingDisplayName() string`

GetListingDisplayName returns the ListingDisplayName field if non-nil, zero value otherwise.

### GetListingDisplayNameOk

`func (o *SnowflakeListingAccess) GetListingDisplayNameOk() (*string, bool)`

GetListingDisplayNameOk returns a tuple with the ListingDisplayName field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetListingDisplayName

`func (o *SnowflakeListingAccess) SetListingDisplayName(v string)`

SetListingDisplayName sets ListingDisplayName field to given value.

### HasListingDisplayName

`func (o *SnowflakeListingAccess) HasListingDisplayName() bool`

HasListingDisplayName returns a boolean if a field has been set.

### GetListingGlobalName

`func (o *SnowflakeListingAccess) GetListingGlobalName() string`

GetListingGlobalName returns the ListingGlobalName field if non-nil, zero value otherwise.

### GetListingGlobalNameOk

`func (o *SnowflakeListingAccess) GetListingGlobalNameOk() (*string, bool)`

GetListingGlobalNameOk returns a tuple with the ListingGlobalName field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetListingGlobalName

`func (o *SnowflakeListingAccess) SetListingGlobalName(v string)`

SetListingGlobalName sets ListingGlobalName field to given value.

### HasListingGlobalName

`func (o *SnowflakeListingAccess) HasListingGlobalName() bool`

HasListingGlobalName returns a boolean if a field has been set.

### GetListingName

`func (o *SnowflakeListingAccess) GetListingName() string`

GetListingName returns the ListingName field if non-nil, zero value otherwise.

### GetListingNameOk

`func (o *SnowflakeListingAccess) GetListingNameOk() (*string, bool)`

GetListingNameOk returns a tuple with the ListingName field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetListingName

`func (o *SnowflakeListingAccess) SetListingName(v string)`

SetListingName sets ListingName field to given value.

### HasListingName

`func (o *SnowflakeListingAccess) HasListingName() bool`

HasListingName returns a boolean if a field has been set.

### GetPurchaseState

`func (o *SnowflakeListingAccess) GetPurchaseState() string`

GetPurchaseState returns the PurchaseState field if non-nil, zero value otherwise.

### GetPurchaseStateOk

`func (o *SnowflakeListingAccess) GetPurchaseStateOk() (*string, bool)`

GetPurchaseStateOk returns a tuple with the PurchaseState field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPurchaseState

`func (o *SnowflakeListingAccess) SetPurchaseState(v string)`

SetPurchaseState sets PurchaseState field to given value.

### HasPurchaseState

`func (o *SnowflakeListingAccess) HasPurchaseState() bool`

HasPurchaseState returns a boolean if a field has been set.

### GetTrialEndOn

`func (o *SnowflakeListingAccess) GetTrialEndOn() time.Time`

GetTrialEndOn returns the TrialEndOn field if non-nil, zero value otherwise.

### GetTrialEndOnOk

`func (o *SnowflakeListingAccess) GetTrialEndOnOk() (*time.Time, bool)`

GetTrialEndOnOk returns a tuple with the TrialEndOn field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTrialEndOn

`func (o *SnowflakeListingAccess) SetTrialEndOn(v time.Time)`

SetTrialEndOn sets TrialEndOn field to given value.

### HasTrialEndOn

`func (o *SnowflakeListingAccess) HasTrialEndOn() bool`

HasTrialEndOn returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


