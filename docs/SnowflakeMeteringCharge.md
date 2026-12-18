# SnowflakeMeteringCharge

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**AdditionalData** | Pointer to **string** |  | [optional] 
**BilledAmount** | Pointer to **float32** | BilledAmount is what the consumer was billed, once the charge is CHARGED. | [optional] 
**ChargeStatus** | Pointer to **string** | The fields below are written by the usage record report status sync from the matching MARKETPLACE_PROVIDER_USAGE_EVENTS row; they are empty until Snowflake has persisted the charge.  ChargeStatus is the consumer-side validation outcome: PENDING, CHARGED or REJECTED. | [optional] 
**ConsumerIdentifier** | Pointer to **string** |  | [optional] 
**EventName** | Pointer to **string** |  | [optional] 
**EventTimestampMs** | Pointer to **int32** |  | [optional] 
**ListingGlobalName** | Pointer to **string** |  | [optional] 
**RejectionReason** | Pointer to **string** | RejectionReason is why the consumer rejected the charge, when it did. | [optional] 
**Result** | Pointer to **string** | Result is \&quot;true\&quot; on success, otherwise the Snowflake error text or skip reason. | [optional] 
**Skipped** | Pointer to **bool** | Skipped is true when the dimension was not sent (unmapped to catalog, or units &lt;&#x3D; 0). | [optional] 
**Units** | Pointer to **float32** |  | [optional] 

## Methods

### NewSnowflakeMeteringCharge

`func NewSnowflakeMeteringCharge() *SnowflakeMeteringCharge`

NewSnowflakeMeteringCharge instantiates a new SnowflakeMeteringCharge object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewSnowflakeMeteringChargeWithDefaults

`func NewSnowflakeMeteringChargeWithDefaults() *SnowflakeMeteringCharge`

NewSnowflakeMeteringChargeWithDefaults instantiates a new SnowflakeMeteringCharge object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetAdditionalData

`func (o *SnowflakeMeteringCharge) GetAdditionalData() string`

GetAdditionalData returns the AdditionalData field if non-nil, zero value otherwise.

### GetAdditionalDataOk

`func (o *SnowflakeMeteringCharge) GetAdditionalDataOk() (*string, bool)`

GetAdditionalDataOk returns a tuple with the AdditionalData field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAdditionalData

`func (o *SnowflakeMeteringCharge) SetAdditionalData(v string)`

SetAdditionalData sets AdditionalData field to given value.

### HasAdditionalData

`func (o *SnowflakeMeteringCharge) HasAdditionalData() bool`

HasAdditionalData returns a boolean if a field has been set.

### GetBilledAmount

`func (o *SnowflakeMeteringCharge) GetBilledAmount() float32`

GetBilledAmount returns the BilledAmount field if non-nil, zero value otherwise.

### GetBilledAmountOk

`func (o *SnowflakeMeteringCharge) GetBilledAmountOk() (*float32, bool)`

GetBilledAmountOk returns a tuple with the BilledAmount field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetBilledAmount

`func (o *SnowflakeMeteringCharge) SetBilledAmount(v float32)`

SetBilledAmount sets BilledAmount field to given value.

### HasBilledAmount

`func (o *SnowflakeMeteringCharge) HasBilledAmount() bool`

HasBilledAmount returns a boolean if a field has been set.

### GetChargeStatus

`func (o *SnowflakeMeteringCharge) GetChargeStatus() string`

GetChargeStatus returns the ChargeStatus field if non-nil, zero value otherwise.

### GetChargeStatusOk

`func (o *SnowflakeMeteringCharge) GetChargeStatusOk() (*string, bool)`

GetChargeStatusOk returns a tuple with the ChargeStatus field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetChargeStatus

`func (o *SnowflakeMeteringCharge) SetChargeStatus(v string)`

SetChargeStatus sets ChargeStatus field to given value.

### HasChargeStatus

`func (o *SnowflakeMeteringCharge) HasChargeStatus() bool`

HasChargeStatus returns a boolean if a field has been set.

### GetConsumerIdentifier

`func (o *SnowflakeMeteringCharge) GetConsumerIdentifier() string`

GetConsumerIdentifier returns the ConsumerIdentifier field if non-nil, zero value otherwise.

### GetConsumerIdentifierOk

`func (o *SnowflakeMeteringCharge) GetConsumerIdentifierOk() (*string, bool)`

GetConsumerIdentifierOk returns a tuple with the ConsumerIdentifier field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetConsumerIdentifier

`func (o *SnowflakeMeteringCharge) SetConsumerIdentifier(v string)`

SetConsumerIdentifier sets ConsumerIdentifier field to given value.

### HasConsumerIdentifier

`func (o *SnowflakeMeteringCharge) HasConsumerIdentifier() bool`

HasConsumerIdentifier returns a boolean if a field has been set.

### GetEventName

`func (o *SnowflakeMeteringCharge) GetEventName() string`

GetEventName returns the EventName field if non-nil, zero value otherwise.

### GetEventNameOk

`func (o *SnowflakeMeteringCharge) GetEventNameOk() (*string, bool)`

GetEventNameOk returns a tuple with the EventName field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetEventName

`func (o *SnowflakeMeteringCharge) SetEventName(v string)`

SetEventName sets EventName field to given value.

### HasEventName

`func (o *SnowflakeMeteringCharge) HasEventName() bool`

HasEventName returns a boolean if a field has been set.

### GetEventTimestampMs

`func (o *SnowflakeMeteringCharge) GetEventTimestampMs() int32`

GetEventTimestampMs returns the EventTimestampMs field if non-nil, zero value otherwise.

### GetEventTimestampMsOk

`func (o *SnowflakeMeteringCharge) GetEventTimestampMsOk() (*int32, bool)`

GetEventTimestampMsOk returns a tuple with the EventTimestampMs field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetEventTimestampMs

`func (o *SnowflakeMeteringCharge) SetEventTimestampMs(v int32)`

SetEventTimestampMs sets EventTimestampMs field to given value.

### HasEventTimestampMs

`func (o *SnowflakeMeteringCharge) HasEventTimestampMs() bool`

HasEventTimestampMs returns a boolean if a field has been set.

### GetListingGlobalName

`func (o *SnowflakeMeteringCharge) GetListingGlobalName() string`

GetListingGlobalName returns the ListingGlobalName field if non-nil, zero value otherwise.

### GetListingGlobalNameOk

`func (o *SnowflakeMeteringCharge) GetListingGlobalNameOk() (*string, bool)`

GetListingGlobalNameOk returns a tuple with the ListingGlobalName field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetListingGlobalName

`func (o *SnowflakeMeteringCharge) SetListingGlobalName(v string)`

SetListingGlobalName sets ListingGlobalName field to given value.

### HasListingGlobalName

`func (o *SnowflakeMeteringCharge) HasListingGlobalName() bool`

HasListingGlobalName returns a boolean if a field has been set.

### GetRejectionReason

`func (o *SnowflakeMeteringCharge) GetRejectionReason() string`

GetRejectionReason returns the RejectionReason field if non-nil, zero value otherwise.

### GetRejectionReasonOk

`func (o *SnowflakeMeteringCharge) GetRejectionReasonOk() (*string, bool)`

GetRejectionReasonOk returns a tuple with the RejectionReason field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRejectionReason

`func (o *SnowflakeMeteringCharge) SetRejectionReason(v string)`

SetRejectionReason sets RejectionReason field to given value.

### HasRejectionReason

`func (o *SnowflakeMeteringCharge) HasRejectionReason() bool`

HasRejectionReason returns a boolean if a field has been set.

### GetResult

`func (o *SnowflakeMeteringCharge) GetResult() string`

GetResult returns the Result field if non-nil, zero value otherwise.

### GetResultOk

`func (o *SnowflakeMeteringCharge) GetResultOk() (*string, bool)`

GetResultOk returns a tuple with the Result field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetResult

`func (o *SnowflakeMeteringCharge) SetResult(v string)`

SetResult sets Result field to given value.

### HasResult

`func (o *SnowflakeMeteringCharge) HasResult() bool`

HasResult returns a boolean if a field has been set.

### GetSkipped

`func (o *SnowflakeMeteringCharge) GetSkipped() bool`

GetSkipped returns the Skipped field if non-nil, zero value otherwise.

### GetSkippedOk

`func (o *SnowflakeMeteringCharge) GetSkippedOk() (*bool, bool)`

GetSkippedOk returns a tuple with the Skipped field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSkipped

`func (o *SnowflakeMeteringCharge) SetSkipped(v bool)`

SetSkipped sets Skipped field to given value.

### HasSkipped

`func (o *SnowflakeMeteringCharge) HasSkipped() bool`

HasSkipped returns a boolean if a field has been set.

### GetUnits

`func (o *SnowflakeMeteringCharge) GetUnits() float32`

GetUnits returns the Units field if non-nil, zero value otherwise.

### GetUnitsOk

`func (o *SnowflakeMeteringCharge) GetUnitsOk() (*float32, bool)`

GetUnitsOk returns a tuple with the Units field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetUnits

`func (o *SnowflakeMeteringCharge) SetUnits(v float32)`

SetUnits sets Units field to given value.

### HasUnits

`func (o *SnowflakeMeteringCharge) HasUnits() bool`

HasUnits returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


