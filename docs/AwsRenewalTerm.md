# AwsRenewalTerm

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**AdjustmentDeadline** | Pointer to **string** | ISO-8601, anchored to agreement end; absent for FixedPercentage | [optional] 
**Configuration** | Pointer to [**AwsRenewalTermConfiguration**](AwsRenewalTermConfiguration.md) | buyer opt-in, kept nested (NOT flattened) | [optional] 
**LockoutPeriod** | Pointer to **string** | ISO-8601 duration, e.g. \&quot;P30D\&quot; | [optional] 
**MaxRenewals** | Pointer to **int32** | nil &#x3D; unlimited (indefinite) | [optional] 
**PriceIncrease** | Pointer to [**AwsRenewalPriceIncrease**](AwsRenewalPriceIncrease.md) |  | [optional] 
**TermTemplates** | Pointer to [**[]AwsRenewalTermTemplate**](AwsRenewalTermTemplate.md) |  | [optional] 
**Type** | Pointer to **string** |  | [optional] 

## Methods

### NewAwsRenewalTerm

`func NewAwsRenewalTerm() *AwsRenewalTerm`

NewAwsRenewalTerm instantiates a new AwsRenewalTerm object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewAwsRenewalTermWithDefaults

`func NewAwsRenewalTermWithDefaults() *AwsRenewalTerm`

NewAwsRenewalTermWithDefaults instantiates a new AwsRenewalTerm object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetAdjustmentDeadline

`func (o *AwsRenewalTerm) GetAdjustmentDeadline() string`

GetAdjustmentDeadline returns the AdjustmentDeadline field if non-nil, zero value otherwise.

### GetAdjustmentDeadlineOk

`func (o *AwsRenewalTerm) GetAdjustmentDeadlineOk() (*string, bool)`

GetAdjustmentDeadlineOk returns a tuple with the AdjustmentDeadline field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAdjustmentDeadline

`func (o *AwsRenewalTerm) SetAdjustmentDeadline(v string)`

SetAdjustmentDeadline sets AdjustmentDeadline field to given value.

### HasAdjustmentDeadline

`func (o *AwsRenewalTerm) HasAdjustmentDeadline() bool`

HasAdjustmentDeadline returns a boolean if a field has been set.

### GetConfiguration

`func (o *AwsRenewalTerm) GetConfiguration() AwsRenewalTermConfiguration`

GetConfiguration returns the Configuration field if non-nil, zero value otherwise.

### GetConfigurationOk

`func (o *AwsRenewalTerm) GetConfigurationOk() (*AwsRenewalTermConfiguration, bool)`

GetConfigurationOk returns a tuple with the Configuration field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetConfiguration

`func (o *AwsRenewalTerm) SetConfiguration(v AwsRenewalTermConfiguration)`

SetConfiguration sets Configuration field to given value.

### HasConfiguration

`func (o *AwsRenewalTerm) HasConfiguration() bool`

HasConfiguration returns a boolean if a field has been set.

### GetLockoutPeriod

`func (o *AwsRenewalTerm) GetLockoutPeriod() string`

GetLockoutPeriod returns the LockoutPeriod field if non-nil, zero value otherwise.

### GetLockoutPeriodOk

`func (o *AwsRenewalTerm) GetLockoutPeriodOk() (*string, bool)`

GetLockoutPeriodOk returns a tuple with the LockoutPeriod field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLockoutPeriod

`func (o *AwsRenewalTerm) SetLockoutPeriod(v string)`

SetLockoutPeriod sets LockoutPeriod field to given value.

### HasLockoutPeriod

`func (o *AwsRenewalTerm) HasLockoutPeriod() bool`

HasLockoutPeriod returns a boolean if a field has been set.

### GetMaxRenewals

`func (o *AwsRenewalTerm) GetMaxRenewals() int32`

GetMaxRenewals returns the MaxRenewals field if non-nil, zero value otherwise.

### GetMaxRenewalsOk

`func (o *AwsRenewalTerm) GetMaxRenewalsOk() (*int32, bool)`

GetMaxRenewalsOk returns a tuple with the MaxRenewals field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMaxRenewals

`func (o *AwsRenewalTerm) SetMaxRenewals(v int32)`

SetMaxRenewals sets MaxRenewals field to given value.

### HasMaxRenewals

`func (o *AwsRenewalTerm) HasMaxRenewals() bool`

HasMaxRenewals returns a boolean if a field has been set.

### GetPriceIncrease

`func (o *AwsRenewalTerm) GetPriceIncrease() AwsRenewalPriceIncrease`

GetPriceIncrease returns the PriceIncrease field if non-nil, zero value otherwise.

### GetPriceIncreaseOk

`func (o *AwsRenewalTerm) GetPriceIncreaseOk() (*AwsRenewalPriceIncrease, bool)`

GetPriceIncreaseOk returns a tuple with the PriceIncrease field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPriceIncrease

`func (o *AwsRenewalTerm) SetPriceIncrease(v AwsRenewalPriceIncrease)`

SetPriceIncrease sets PriceIncrease field to given value.

### HasPriceIncrease

`func (o *AwsRenewalTerm) HasPriceIncrease() bool`

HasPriceIncrease returns a boolean if a field has been set.

### GetTermTemplates

`func (o *AwsRenewalTerm) GetTermTemplates() []AwsRenewalTermTemplate`

GetTermTemplates returns the TermTemplates field if non-nil, zero value otherwise.

### GetTermTemplatesOk

`func (o *AwsRenewalTerm) GetTermTemplatesOk() (*[]AwsRenewalTermTemplate, bool)`

GetTermTemplatesOk returns a tuple with the TermTemplates field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTermTemplates

`func (o *AwsRenewalTerm) SetTermTemplates(v []AwsRenewalTermTemplate)`

SetTermTemplates sets TermTemplates field to given value.

### HasTermTemplates

`func (o *AwsRenewalTerm) HasTermTemplates() bool`

HasTermTemplates returns a boolean if a field has been set.

### GetType

`func (o *AwsRenewalTerm) GetType() string`

GetType returns the Type field if non-nil, zero value otherwise.

### GetTypeOk

`func (o *AwsRenewalTerm) GetTypeOk() (*string, bool)`

GetTypeOk returns a tuple with the Type field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetType

`func (o *AwsRenewalTerm) SetType(v string)`

SetType sets Type field to given value.

### HasType

`func (o *AwsRenewalTerm) HasType() bool`

HasType returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


