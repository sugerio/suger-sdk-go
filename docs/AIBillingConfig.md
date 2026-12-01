# AIBillingConfig

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**BillingEmail** | Pointer to **string** | Override email for invoice delivery. If empty, invoices go to the org creator&#39;s email. | [optional] 
**DisabledAt** | Pointer to **time.Time** | When AI usage was disabled, if applicable. | [optional] 
**DisabledReason** | Pointer to [**AIBillingDisabledReason**](AIBillingDisabledReason.md) | Reason for AI usage being disabled, if applicable. Valid values: SPENDING_CAP_REACHED, MANUAL, PAYMENT_OVERDUE | [optional] 
**Enabled** | Pointer to **bool** | Whether AI usage billing is enabled for this organization. Default is true. Set to false to disable AI features. | [optional] 
**MonthlyCreditCents** | Pointer to **int32** | Monthly credit in cents. Default is 10000 ($100). Set to 0 for no credit, or a custom value for VIP customers. | [optional] 
**MonthlySpendingCapCents** | Pointer to **int32** | Monthly spending cap in cents. Default is 50000 ($500). Set to nil for unlimited spending. | [optional] 

## Methods

### NewAIBillingConfig

`func NewAIBillingConfig() *AIBillingConfig`

NewAIBillingConfig instantiates a new AIBillingConfig object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewAIBillingConfigWithDefaults

`func NewAIBillingConfigWithDefaults() *AIBillingConfig`

NewAIBillingConfigWithDefaults instantiates a new AIBillingConfig object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetBillingEmail

`func (o *AIBillingConfig) GetBillingEmail() string`

GetBillingEmail returns the BillingEmail field if non-nil, zero value otherwise.

### GetBillingEmailOk

`func (o *AIBillingConfig) GetBillingEmailOk() (*string, bool)`

GetBillingEmailOk returns a tuple with the BillingEmail field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetBillingEmail

`func (o *AIBillingConfig) SetBillingEmail(v string)`

SetBillingEmail sets BillingEmail field to given value.

### HasBillingEmail

`func (o *AIBillingConfig) HasBillingEmail() bool`

HasBillingEmail returns a boolean if a field has been set.

### GetDisabledAt

`func (o *AIBillingConfig) GetDisabledAt() time.Time`

GetDisabledAt returns the DisabledAt field if non-nil, zero value otherwise.

### GetDisabledAtOk

`func (o *AIBillingConfig) GetDisabledAtOk() (*time.Time, bool)`

GetDisabledAtOk returns a tuple with the DisabledAt field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDisabledAt

`func (o *AIBillingConfig) SetDisabledAt(v time.Time)`

SetDisabledAt sets DisabledAt field to given value.

### HasDisabledAt

`func (o *AIBillingConfig) HasDisabledAt() bool`

HasDisabledAt returns a boolean if a field has been set.

### GetDisabledReason

`func (o *AIBillingConfig) GetDisabledReason() AIBillingDisabledReason`

GetDisabledReason returns the DisabledReason field if non-nil, zero value otherwise.

### GetDisabledReasonOk

`func (o *AIBillingConfig) GetDisabledReasonOk() (*AIBillingDisabledReason, bool)`

GetDisabledReasonOk returns a tuple with the DisabledReason field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDisabledReason

`func (o *AIBillingConfig) SetDisabledReason(v AIBillingDisabledReason)`

SetDisabledReason sets DisabledReason field to given value.

### HasDisabledReason

`func (o *AIBillingConfig) HasDisabledReason() bool`

HasDisabledReason returns a boolean if a field has been set.

### GetEnabled

`func (o *AIBillingConfig) GetEnabled() bool`

GetEnabled returns the Enabled field if non-nil, zero value otherwise.

### GetEnabledOk

`func (o *AIBillingConfig) GetEnabledOk() (*bool, bool)`

GetEnabledOk returns a tuple with the Enabled field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetEnabled

`func (o *AIBillingConfig) SetEnabled(v bool)`

SetEnabled sets Enabled field to given value.

### HasEnabled

`func (o *AIBillingConfig) HasEnabled() bool`

HasEnabled returns a boolean if a field has been set.

### GetMonthlyCreditCents

`func (o *AIBillingConfig) GetMonthlyCreditCents() int32`

GetMonthlyCreditCents returns the MonthlyCreditCents field if non-nil, zero value otherwise.

### GetMonthlyCreditCentsOk

`func (o *AIBillingConfig) GetMonthlyCreditCentsOk() (*int32, bool)`

GetMonthlyCreditCentsOk returns a tuple with the MonthlyCreditCents field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMonthlyCreditCents

`func (o *AIBillingConfig) SetMonthlyCreditCents(v int32)`

SetMonthlyCreditCents sets MonthlyCreditCents field to given value.

### HasMonthlyCreditCents

`func (o *AIBillingConfig) HasMonthlyCreditCents() bool`

HasMonthlyCreditCents returns a boolean if a field has been set.

### GetMonthlySpendingCapCents

`func (o *AIBillingConfig) GetMonthlySpendingCapCents() int32`

GetMonthlySpendingCapCents returns the MonthlySpendingCapCents field if non-nil, zero value otherwise.

### GetMonthlySpendingCapCentsOk

`func (o *AIBillingConfig) GetMonthlySpendingCapCentsOk() (*int32, bool)`

GetMonthlySpendingCapCentsOk returns a tuple with the MonthlySpendingCapCents field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMonthlySpendingCapCents

`func (o *AIBillingConfig) SetMonthlySpendingCapCents(v int32)`

SetMonthlySpendingCapCents sets MonthlySpendingCapCents field to given value.

### HasMonthlySpendingCapCents

`func (o *AIBillingConfig) HasMonthlySpendingCapCents() bool`

HasMonthlySpendingCapCents returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


