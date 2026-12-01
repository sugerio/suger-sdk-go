# UpdateOnboardingInfoParams

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Dismissed** | Pointer to **bool** | Set or clear the org-scoped checklist dismissal. | [optional] 
**SkippedSteps** | Pointer to **[]string** | Full replacement list of skipped step keys. Valid values: \&quot;crm\&quot;, \&quot;notification\&quot;. | [optional] 

## Methods

### NewUpdateOnboardingInfoParams

`func NewUpdateOnboardingInfoParams() *UpdateOnboardingInfoParams`

NewUpdateOnboardingInfoParams instantiates a new UpdateOnboardingInfoParams object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewUpdateOnboardingInfoParamsWithDefaults

`func NewUpdateOnboardingInfoParamsWithDefaults() *UpdateOnboardingInfoParams`

NewUpdateOnboardingInfoParamsWithDefaults instantiates a new UpdateOnboardingInfoParams object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetDismissed

`func (o *UpdateOnboardingInfoParams) GetDismissed() bool`

GetDismissed returns the Dismissed field if non-nil, zero value otherwise.

### GetDismissedOk

`func (o *UpdateOnboardingInfoParams) GetDismissedOk() (*bool, bool)`

GetDismissedOk returns a tuple with the Dismissed field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDismissed

`func (o *UpdateOnboardingInfoParams) SetDismissed(v bool)`

SetDismissed sets Dismissed field to given value.

### HasDismissed

`func (o *UpdateOnboardingInfoParams) HasDismissed() bool`

HasDismissed returns a boolean if a field has been set.

### GetSkippedSteps

`func (o *UpdateOnboardingInfoParams) GetSkippedSteps() []string`

GetSkippedSteps returns the SkippedSteps field if non-nil, zero value otherwise.

### GetSkippedStepsOk

`func (o *UpdateOnboardingInfoParams) GetSkippedStepsOk() (*[]string, bool)`

GetSkippedStepsOk returns a tuple with the SkippedSteps field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSkippedSteps

`func (o *UpdateOnboardingInfoParams) SetSkippedSteps(v []string)`

SetSkippedSteps sets SkippedSteps field to given value.

### HasSkippedSteps

`func (o *UpdateOnboardingInfoParams) HasSkippedSteps() bool`

HasSkippedSteps returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


