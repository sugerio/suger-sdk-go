# SugerRevenueShareTerms

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**ClawbackWindowDays** | Pointer to **int32** | ClawbackWindowDays is the agreed grace period (in days) after the commission is paid during which the commission can be reversed if the deal churns. Zero/unset means \&quot;no clawback applies\&quot; — the Clawed Back state is unavailable on the lifecycle. When set (&gt;0), the detail UI computes Clawback Expiry Date &#x3D; PaymentDate + ClawbackWindowDays. | [optional] 
**CommissionPlanId** | Pointer to **string** | CommissionPlanID and CommissionPlanVersion name the commission plan, and its version, that applied to this partner and commission type when the terms were first set. The server writes them; a value a client sends is ignored. Both are empty when the terms came from the Standard Defaults. Later plan changes never alter them. | [optional] 
**CommissionPlanVersion** | Pointer to **int32** |  | [optional] 
**CommissionType** | Pointer to **string** | Referral Fee, Reseller Margin, Cosell Split, Finder Fee | [optional] 
**FromStandardDefaults** | Pointer to **bool** | FromStandardDefaults says the terms were picked by hand from the Standard Defaults (\&quot;Use Standard Defaults\&quot;) when they were first set: no commission plan is recorded for them. A client may set it on the terms a copy first gets; the server keeps the stored value on every later write. | [optional] 
**LastEditedAt** | Pointer to **time.Time** | LastEditedAt and LastEditedBy are the latest change, on this deal, of what the partner is paid or when, made after the terms were first set: once set, the terms are no longer what the record above (the plan and version, or FromStandardDefaults) gave. Both are empty while they still are. The server writes them; values a client sends are ignored, and once set they stay. LastEditedAt is when the change was saved. | [optional] 
**LastEditedBy** | Pointer to **string** | LastEditedBy names the person who made it: their name, or their email when they have no name. Empty when no person made it (a sync, an automation). | [optional] 
**MaxCap** | Pointer to **float32** | MaxCap is the per-deal commission ceiling, snapshotted from the matching CommissionSetting at terms-agreed time. Pointer so nil (\&quot;no cap\&quot;) distinguishes from an explicit cap of 0. ComputeCommissionValue clamps the computed commission to this value when set. | [optional] 
**MinDealValue** | Pointer to **float32** | MinDealValue is the per-deal threshold below which no commission is earned, snapshotted from the matching CommissionSetting at terms-agreed time. Pointer so nil (\&quot;no floor\&quot;) distinguishes from an explicit 0. ComputeCommissionValue returns a $0 commission when DealValueAmount is below this floor; the lifecycle still runs so the audit trail records the closed-Won transition. | [optional] 
**PaymentTrigger** | Pointer to **string** | On Close, On Invoice, On Payment, Custom, Not Applicable | [optional] 
**RevenueShareModel** | Pointer to [**StructsSugerRevenueShareModel**](StructsSugerRevenueShareModel.md) |  | [optional] 
**RevenueShareNotes** | Pointer to **string** |  | [optional] 
**ShareAmount** | Pointer to **float32** | flat fee, used when model is \&quot;Fixed Amount\&quot; | [optional] 
**ShareCurrency** | Pointer to **string** | ISO 4217, paired with ShareAmount | [optional] 
**SharePercentage** | Pointer to **float32** | SharePercentage and ShareAmount are always present, zero included: 0 is a legitimate value (parties may agree on \&quot;no commission for this deal\&quot;), so a client can tell \&quot;saved as 0\&quot; from \&quot;never set\&quot;. | [optional] 

## Methods

### NewSugerRevenueShareTerms

`func NewSugerRevenueShareTerms() *SugerRevenueShareTerms`

NewSugerRevenueShareTerms instantiates a new SugerRevenueShareTerms object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewSugerRevenueShareTermsWithDefaults

`func NewSugerRevenueShareTermsWithDefaults() *SugerRevenueShareTerms`

NewSugerRevenueShareTermsWithDefaults instantiates a new SugerRevenueShareTerms object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetClawbackWindowDays

`func (o *SugerRevenueShareTerms) GetClawbackWindowDays() int32`

GetClawbackWindowDays returns the ClawbackWindowDays field if non-nil, zero value otherwise.

### GetClawbackWindowDaysOk

`func (o *SugerRevenueShareTerms) GetClawbackWindowDaysOk() (*int32, bool)`

GetClawbackWindowDaysOk returns a tuple with the ClawbackWindowDays field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetClawbackWindowDays

`func (o *SugerRevenueShareTerms) SetClawbackWindowDays(v int32)`

SetClawbackWindowDays sets ClawbackWindowDays field to given value.

### HasClawbackWindowDays

`func (o *SugerRevenueShareTerms) HasClawbackWindowDays() bool`

HasClawbackWindowDays returns a boolean if a field has been set.

### GetCommissionPlanId

`func (o *SugerRevenueShareTerms) GetCommissionPlanId() string`

GetCommissionPlanId returns the CommissionPlanId field if non-nil, zero value otherwise.

### GetCommissionPlanIdOk

`func (o *SugerRevenueShareTerms) GetCommissionPlanIdOk() (*string, bool)`

GetCommissionPlanIdOk returns a tuple with the CommissionPlanId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCommissionPlanId

`func (o *SugerRevenueShareTerms) SetCommissionPlanId(v string)`

SetCommissionPlanId sets CommissionPlanId field to given value.

### HasCommissionPlanId

`func (o *SugerRevenueShareTerms) HasCommissionPlanId() bool`

HasCommissionPlanId returns a boolean if a field has been set.

### GetCommissionPlanVersion

`func (o *SugerRevenueShareTerms) GetCommissionPlanVersion() int32`

GetCommissionPlanVersion returns the CommissionPlanVersion field if non-nil, zero value otherwise.

### GetCommissionPlanVersionOk

`func (o *SugerRevenueShareTerms) GetCommissionPlanVersionOk() (*int32, bool)`

GetCommissionPlanVersionOk returns a tuple with the CommissionPlanVersion field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCommissionPlanVersion

`func (o *SugerRevenueShareTerms) SetCommissionPlanVersion(v int32)`

SetCommissionPlanVersion sets CommissionPlanVersion field to given value.

### HasCommissionPlanVersion

`func (o *SugerRevenueShareTerms) HasCommissionPlanVersion() bool`

HasCommissionPlanVersion returns a boolean if a field has been set.

### GetCommissionType

`func (o *SugerRevenueShareTerms) GetCommissionType() string`

GetCommissionType returns the CommissionType field if non-nil, zero value otherwise.

### GetCommissionTypeOk

`func (o *SugerRevenueShareTerms) GetCommissionTypeOk() (*string, bool)`

GetCommissionTypeOk returns a tuple with the CommissionType field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCommissionType

`func (o *SugerRevenueShareTerms) SetCommissionType(v string)`

SetCommissionType sets CommissionType field to given value.

### HasCommissionType

`func (o *SugerRevenueShareTerms) HasCommissionType() bool`

HasCommissionType returns a boolean if a field has been set.

### GetFromStandardDefaults

`func (o *SugerRevenueShareTerms) GetFromStandardDefaults() bool`

GetFromStandardDefaults returns the FromStandardDefaults field if non-nil, zero value otherwise.

### GetFromStandardDefaultsOk

`func (o *SugerRevenueShareTerms) GetFromStandardDefaultsOk() (*bool, bool)`

GetFromStandardDefaultsOk returns a tuple with the FromStandardDefaults field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetFromStandardDefaults

`func (o *SugerRevenueShareTerms) SetFromStandardDefaults(v bool)`

SetFromStandardDefaults sets FromStandardDefaults field to given value.

### HasFromStandardDefaults

`func (o *SugerRevenueShareTerms) HasFromStandardDefaults() bool`

HasFromStandardDefaults returns a boolean if a field has been set.

### GetLastEditedAt

`func (o *SugerRevenueShareTerms) GetLastEditedAt() time.Time`

GetLastEditedAt returns the LastEditedAt field if non-nil, zero value otherwise.

### GetLastEditedAtOk

`func (o *SugerRevenueShareTerms) GetLastEditedAtOk() (*time.Time, bool)`

GetLastEditedAtOk returns a tuple with the LastEditedAt field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLastEditedAt

`func (o *SugerRevenueShareTerms) SetLastEditedAt(v time.Time)`

SetLastEditedAt sets LastEditedAt field to given value.

### HasLastEditedAt

`func (o *SugerRevenueShareTerms) HasLastEditedAt() bool`

HasLastEditedAt returns a boolean if a field has been set.

### GetLastEditedBy

`func (o *SugerRevenueShareTerms) GetLastEditedBy() string`

GetLastEditedBy returns the LastEditedBy field if non-nil, zero value otherwise.

### GetLastEditedByOk

`func (o *SugerRevenueShareTerms) GetLastEditedByOk() (*string, bool)`

GetLastEditedByOk returns a tuple with the LastEditedBy field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLastEditedBy

`func (o *SugerRevenueShareTerms) SetLastEditedBy(v string)`

SetLastEditedBy sets LastEditedBy field to given value.

### HasLastEditedBy

`func (o *SugerRevenueShareTerms) HasLastEditedBy() bool`

HasLastEditedBy returns a boolean if a field has been set.

### GetMaxCap

`func (o *SugerRevenueShareTerms) GetMaxCap() float32`

GetMaxCap returns the MaxCap field if non-nil, zero value otherwise.

### GetMaxCapOk

`func (o *SugerRevenueShareTerms) GetMaxCapOk() (*float32, bool)`

GetMaxCapOk returns a tuple with the MaxCap field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMaxCap

`func (o *SugerRevenueShareTerms) SetMaxCap(v float32)`

SetMaxCap sets MaxCap field to given value.

### HasMaxCap

`func (o *SugerRevenueShareTerms) HasMaxCap() bool`

HasMaxCap returns a boolean if a field has been set.

### GetMinDealValue

`func (o *SugerRevenueShareTerms) GetMinDealValue() float32`

GetMinDealValue returns the MinDealValue field if non-nil, zero value otherwise.

### GetMinDealValueOk

`func (o *SugerRevenueShareTerms) GetMinDealValueOk() (*float32, bool)`

GetMinDealValueOk returns a tuple with the MinDealValue field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMinDealValue

`func (o *SugerRevenueShareTerms) SetMinDealValue(v float32)`

SetMinDealValue sets MinDealValue field to given value.

### HasMinDealValue

`func (o *SugerRevenueShareTerms) HasMinDealValue() bool`

HasMinDealValue returns a boolean if a field has been set.

### GetPaymentTrigger

`func (o *SugerRevenueShareTerms) GetPaymentTrigger() string`

GetPaymentTrigger returns the PaymentTrigger field if non-nil, zero value otherwise.

### GetPaymentTriggerOk

`func (o *SugerRevenueShareTerms) GetPaymentTriggerOk() (*string, bool)`

GetPaymentTriggerOk returns a tuple with the PaymentTrigger field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPaymentTrigger

`func (o *SugerRevenueShareTerms) SetPaymentTrigger(v string)`

SetPaymentTrigger sets PaymentTrigger field to given value.

### HasPaymentTrigger

`func (o *SugerRevenueShareTerms) HasPaymentTrigger() bool`

HasPaymentTrigger returns a boolean if a field has been set.

### GetRevenueShareModel

`func (o *SugerRevenueShareTerms) GetRevenueShareModel() StructsSugerRevenueShareModel`

GetRevenueShareModel returns the RevenueShareModel field if non-nil, zero value otherwise.

### GetRevenueShareModelOk

`func (o *SugerRevenueShareTerms) GetRevenueShareModelOk() (*StructsSugerRevenueShareModel, bool)`

GetRevenueShareModelOk returns a tuple with the RevenueShareModel field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRevenueShareModel

`func (o *SugerRevenueShareTerms) SetRevenueShareModel(v StructsSugerRevenueShareModel)`

SetRevenueShareModel sets RevenueShareModel field to given value.

### HasRevenueShareModel

`func (o *SugerRevenueShareTerms) HasRevenueShareModel() bool`

HasRevenueShareModel returns a boolean if a field has been set.

### GetRevenueShareNotes

`func (o *SugerRevenueShareTerms) GetRevenueShareNotes() string`

GetRevenueShareNotes returns the RevenueShareNotes field if non-nil, zero value otherwise.

### GetRevenueShareNotesOk

`func (o *SugerRevenueShareTerms) GetRevenueShareNotesOk() (*string, bool)`

GetRevenueShareNotesOk returns a tuple with the RevenueShareNotes field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRevenueShareNotes

`func (o *SugerRevenueShareTerms) SetRevenueShareNotes(v string)`

SetRevenueShareNotes sets RevenueShareNotes field to given value.

### HasRevenueShareNotes

`func (o *SugerRevenueShareTerms) HasRevenueShareNotes() bool`

HasRevenueShareNotes returns a boolean if a field has been set.

### GetShareAmount

`func (o *SugerRevenueShareTerms) GetShareAmount() float32`

GetShareAmount returns the ShareAmount field if non-nil, zero value otherwise.

### GetShareAmountOk

`func (o *SugerRevenueShareTerms) GetShareAmountOk() (*float32, bool)`

GetShareAmountOk returns a tuple with the ShareAmount field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetShareAmount

`func (o *SugerRevenueShareTerms) SetShareAmount(v float32)`

SetShareAmount sets ShareAmount field to given value.

### HasShareAmount

`func (o *SugerRevenueShareTerms) HasShareAmount() bool`

HasShareAmount returns a boolean if a field has been set.

### GetShareCurrency

`func (o *SugerRevenueShareTerms) GetShareCurrency() string`

GetShareCurrency returns the ShareCurrency field if non-nil, zero value otherwise.

### GetShareCurrencyOk

`func (o *SugerRevenueShareTerms) GetShareCurrencyOk() (*string, bool)`

GetShareCurrencyOk returns a tuple with the ShareCurrency field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetShareCurrency

`func (o *SugerRevenueShareTerms) SetShareCurrency(v string)`

SetShareCurrency sets ShareCurrency field to given value.

### HasShareCurrency

`func (o *SugerRevenueShareTerms) HasShareCurrency() bool`

HasShareCurrency returns a boolean if a field has been set.

### GetSharePercentage

`func (o *SugerRevenueShareTerms) GetSharePercentage() float32`

GetSharePercentage returns the SharePercentage field if non-nil, zero value otherwise.

### GetSharePercentageOk

`func (o *SugerRevenueShareTerms) GetSharePercentageOk() (*float32, bool)`

GetSharePercentageOk returns a tuple with the SharePercentage field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSharePercentage

`func (o *SugerRevenueShareTerms) SetSharePercentage(v float32)`

SetSharePercentage sets SharePercentage field to given value.

### HasSharePercentage

`func (o *SugerRevenueShareTerms) HasSharePercentage() bool`

HasSharePercentage returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


