# AwsMarketplaceEventBridgeEventAgreement

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**AcceptanceTime** | Pointer to **time.Time** |  | [optional] 
**AutoRenewalEnabled** | Pointer to **bool** |  | [optional] 
**DaysBeforeEndTime** | Pointer to **int32** |  | [optional] 
**EndTime** | Pointer to **time.Time** |  | [optional] 
**Id** | Pointer to **string** |  | [optional] 
**Intent** | Pointer to **string** |  | [optional] 
**PreviousAgreementId** | Pointer to **string** |  | [optional] 
**StartTime** | Pointer to **time.Time** |  | [optional] 
**Status** | Pointer to **string** |  | [optional] 

## Methods

### NewAwsMarketplaceEventBridgeEventAgreement

`func NewAwsMarketplaceEventBridgeEventAgreement() *AwsMarketplaceEventBridgeEventAgreement`

NewAwsMarketplaceEventBridgeEventAgreement instantiates a new AwsMarketplaceEventBridgeEventAgreement object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewAwsMarketplaceEventBridgeEventAgreementWithDefaults

`func NewAwsMarketplaceEventBridgeEventAgreementWithDefaults() *AwsMarketplaceEventBridgeEventAgreement`

NewAwsMarketplaceEventBridgeEventAgreementWithDefaults instantiates a new AwsMarketplaceEventBridgeEventAgreement object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetAcceptanceTime

`func (o *AwsMarketplaceEventBridgeEventAgreement) GetAcceptanceTime() time.Time`

GetAcceptanceTime returns the AcceptanceTime field if non-nil, zero value otherwise.

### GetAcceptanceTimeOk

`func (o *AwsMarketplaceEventBridgeEventAgreement) GetAcceptanceTimeOk() (*time.Time, bool)`

GetAcceptanceTimeOk returns a tuple with the AcceptanceTime field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAcceptanceTime

`func (o *AwsMarketplaceEventBridgeEventAgreement) SetAcceptanceTime(v time.Time)`

SetAcceptanceTime sets AcceptanceTime field to given value.

### HasAcceptanceTime

`func (o *AwsMarketplaceEventBridgeEventAgreement) HasAcceptanceTime() bool`

HasAcceptanceTime returns a boolean if a field has been set.

### GetAutoRenewalEnabled

`func (o *AwsMarketplaceEventBridgeEventAgreement) GetAutoRenewalEnabled() bool`

GetAutoRenewalEnabled returns the AutoRenewalEnabled field if non-nil, zero value otherwise.

### GetAutoRenewalEnabledOk

`func (o *AwsMarketplaceEventBridgeEventAgreement) GetAutoRenewalEnabledOk() (*bool, bool)`

GetAutoRenewalEnabledOk returns a tuple with the AutoRenewalEnabled field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAutoRenewalEnabled

`func (o *AwsMarketplaceEventBridgeEventAgreement) SetAutoRenewalEnabled(v bool)`

SetAutoRenewalEnabled sets AutoRenewalEnabled field to given value.

### HasAutoRenewalEnabled

`func (o *AwsMarketplaceEventBridgeEventAgreement) HasAutoRenewalEnabled() bool`

HasAutoRenewalEnabled returns a boolean if a field has been set.

### GetDaysBeforeEndTime

`func (o *AwsMarketplaceEventBridgeEventAgreement) GetDaysBeforeEndTime() int32`

GetDaysBeforeEndTime returns the DaysBeforeEndTime field if non-nil, zero value otherwise.

### GetDaysBeforeEndTimeOk

`func (o *AwsMarketplaceEventBridgeEventAgreement) GetDaysBeforeEndTimeOk() (*int32, bool)`

GetDaysBeforeEndTimeOk returns a tuple with the DaysBeforeEndTime field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDaysBeforeEndTime

`func (o *AwsMarketplaceEventBridgeEventAgreement) SetDaysBeforeEndTime(v int32)`

SetDaysBeforeEndTime sets DaysBeforeEndTime field to given value.

### HasDaysBeforeEndTime

`func (o *AwsMarketplaceEventBridgeEventAgreement) HasDaysBeforeEndTime() bool`

HasDaysBeforeEndTime returns a boolean if a field has been set.

### GetEndTime

`func (o *AwsMarketplaceEventBridgeEventAgreement) GetEndTime() time.Time`

GetEndTime returns the EndTime field if non-nil, zero value otherwise.

### GetEndTimeOk

`func (o *AwsMarketplaceEventBridgeEventAgreement) GetEndTimeOk() (*time.Time, bool)`

GetEndTimeOk returns a tuple with the EndTime field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetEndTime

`func (o *AwsMarketplaceEventBridgeEventAgreement) SetEndTime(v time.Time)`

SetEndTime sets EndTime field to given value.

### HasEndTime

`func (o *AwsMarketplaceEventBridgeEventAgreement) HasEndTime() bool`

HasEndTime returns a boolean if a field has been set.

### GetId

`func (o *AwsMarketplaceEventBridgeEventAgreement) GetId() string`

GetId returns the Id field if non-nil, zero value otherwise.

### GetIdOk

`func (o *AwsMarketplaceEventBridgeEventAgreement) GetIdOk() (*string, bool)`

GetIdOk returns a tuple with the Id field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetId

`func (o *AwsMarketplaceEventBridgeEventAgreement) SetId(v string)`

SetId sets Id field to given value.

### HasId

`func (o *AwsMarketplaceEventBridgeEventAgreement) HasId() bool`

HasId returns a boolean if a field has been set.

### GetIntent

`func (o *AwsMarketplaceEventBridgeEventAgreement) GetIntent() string`

GetIntent returns the Intent field if non-nil, zero value otherwise.

### GetIntentOk

`func (o *AwsMarketplaceEventBridgeEventAgreement) GetIntentOk() (*string, bool)`

GetIntentOk returns a tuple with the Intent field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetIntent

`func (o *AwsMarketplaceEventBridgeEventAgreement) SetIntent(v string)`

SetIntent sets Intent field to given value.

### HasIntent

`func (o *AwsMarketplaceEventBridgeEventAgreement) HasIntent() bool`

HasIntent returns a boolean if a field has been set.

### GetPreviousAgreementId

`func (o *AwsMarketplaceEventBridgeEventAgreement) GetPreviousAgreementId() string`

GetPreviousAgreementId returns the PreviousAgreementId field if non-nil, zero value otherwise.

### GetPreviousAgreementIdOk

`func (o *AwsMarketplaceEventBridgeEventAgreement) GetPreviousAgreementIdOk() (*string, bool)`

GetPreviousAgreementIdOk returns a tuple with the PreviousAgreementId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPreviousAgreementId

`func (o *AwsMarketplaceEventBridgeEventAgreement) SetPreviousAgreementId(v string)`

SetPreviousAgreementId sets PreviousAgreementId field to given value.

### HasPreviousAgreementId

`func (o *AwsMarketplaceEventBridgeEventAgreement) HasPreviousAgreementId() bool`

HasPreviousAgreementId returns a boolean if a field has been set.

### GetStartTime

`func (o *AwsMarketplaceEventBridgeEventAgreement) GetStartTime() time.Time`

GetStartTime returns the StartTime field if non-nil, zero value otherwise.

### GetStartTimeOk

`func (o *AwsMarketplaceEventBridgeEventAgreement) GetStartTimeOk() (*time.Time, bool)`

GetStartTimeOk returns a tuple with the StartTime field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetStartTime

`func (o *AwsMarketplaceEventBridgeEventAgreement) SetStartTime(v time.Time)`

SetStartTime sets StartTime field to given value.

### HasStartTime

`func (o *AwsMarketplaceEventBridgeEventAgreement) HasStartTime() bool`

HasStartTime returns a boolean if a field has been set.

### GetStatus

`func (o *AwsMarketplaceEventBridgeEventAgreement) GetStatus() string`

GetStatus returns the Status field if non-nil, zero value otherwise.

### GetStatusOk

`func (o *AwsMarketplaceEventBridgeEventAgreement) GetStatusOk() (*string, bool)`

GetStatusOk returns a tuple with the Status field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetStatus

`func (o *AwsMarketplaceEventBridgeEventAgreement) SetStatus(v string)`

SetStatus sets Status field to given value.

### HasStatus

`func (o *AwsMarketplaceEventBridgeEventAgreement) HasStatus() bool`

HasStatus returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


