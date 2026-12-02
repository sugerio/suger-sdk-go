# AwsRenewalScheduleEntry

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**ChargeDateOffset** | Pointer to **string** | ISO-8601 duration, e.g. \&quot;P3M\&quot; / \&quot;P90D\&quot; | [optional] 
**ChargePercentage** | Pointer to **string** | \&quot;%\&quot; of TCV; Σ &#x3D; 100 | [optional] 
**DayOfMonth** | Pointer to **int32** | 1–31; clamps to month end | [optional] 

## Methods

### NewAwsRenewalScheduleEntry

`func NewAwsRenewalScheduleEntry() *AwsRenewalScheduleEntry`

NewAwsRenewalScheduleEntry instantiates a new AwsRenewalScheduleEntry object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewAwsRenewalScheduleEntryWithDefaults

`func NewAwsRenewalScheduleEntryWithDefaults() *AwsRenewalScheduleEntry`

NewAwsRenewalScheduleEntryWithDefaults instantiates a new AwsRenewalScheduleEntry object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetChargeDateOffset

`func (o *AwsRenewalScheduleEntry) GetChargeDateOffset() string`

GetChargeDateOffset returns the ChargeDateOffset field if non-nil, zero value otherwise.

### GetChargeDateOffsetOk

`func (o *AwsRenewalScheduleEntry) GetChargeDateOffsetOk() (*string, bool)`

GetChargeDateOffsetOk returns a tuple with the ChargeDateOffset field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetChargeDateOffset

`func (o *AwsRenewalScheduleEntry) SetChargeDateOffset(v string)`

SetChargeDateOffset sets ChargeDateOffset field to given value.

### HasChargeDateOffset

`func (o *AwsRenewalScheduleEntry) HasChargeDateOffset() bool`

HasChargeDateOffset returns a boolean if a field has been set.

### GetChargePercentage

`func (o *AwsRenewalScheduleEntry) GetChargePercentage() string`

GetChargePercentage returns the ChargePercentage field if non-nil, zero value otherwise.

### GetChargePercentageOk

`func (o *AwsRenewalScheduleEntry) GetChargePercentageOk() (*string, bool)`

GetChargePercentageOk returns a tuple with the ChargePercentage field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetChargePercentage

`func (o *AwsRenewalScheduleEntry) SetChargePercentage(v string)`

SetChargePercentage sets ChargePercentage field to given value.

### HasChargePercentage

`func (o *AwsRenewalScheduleEntry) HasChargePercentage() bool`

HasChargePercentage returns a boolean if a field has been set.

### GetDayOfMonth

`func (o *AwsRenewalScheduleEntry) GetDayOfMonth() int32`

GetDayOfMonth returns the DayOfMonth field if non-nil, zero value otherwise.

### GetDayOfMonthOk

`func (o *AwsRenewalScheduleEntry) GetDayOfMonthOk() (*int32, bool)`

GetDayOfMonthOk returns a tuple with the DayOfMonth field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDayOfMonth

`func (o *AwsRenewalScheduleEntry) SetDayOfMonth(v int32)`

SetDayOfMonth sets DayOfMonth field to given value.

### HasDayOfMonth

`func (o *AwsRenewalScheduleEntry) HasDayOfMonth() bool`

HasDayOfMonth returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


