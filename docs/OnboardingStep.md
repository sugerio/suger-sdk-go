# OnboardingStep

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Checks** | Pointer to [**[]OnboardingCheck**](OnboardingCheck.md) | Readiness detail rows; present on the readiness step only. | [optional] 
**Key** | Pointer to [**OnboardingStepKey**](OnboardingStepKey.md) |  | [optional] 
**State** | Pointer to [**OnboardingStepState**](OnboardingStepState.md) |  | [optional] 

## Methods

### NewOnboardingStep

`func NewOnboardingStep() *OnboardingStep`

NewOnboardingStep instantiates a new OnboardingStep object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewOnboardingStepWithDefaults

`func NewOnboardingStepWithDefaults() *OnboardingStep`

NewOnboardingStepWithDefaults instantiates a new OnboardingStep object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetChecks

`func (o *OnboardingStep) GetChecks() []OnboardingCheck`

GetChecks returns the Checks field if non-nil, zero value otherwise.

### GetChecksOk

`func (o *OnboardingStep) GetChecksOk() (*[]OnboardingCheck, bool)`

GetChecksOk returns a tuple with the Checks field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetChecks

`func (o *OnboardingStep) SetChecks(v []OnboardingCheck)`

SetChecks sets Checks field to given value.

### HasChecks

`func (o *OnboardingStep) HasChecks() bool`

HasChecks returns a boolean if a field has been set.

### GetKey

`func (o *OnboardingStep) GetKey() OnboardingStepKey`

GetKey returns the Key field if non-nil, zero value otherwise.

### GetKeyOk

`func (o *OnboardingStep) GetKeyOk() (*OnboardingStepKey, bool)`

GetKeyOk returns a tuple with the Key field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetKey

`func (o *OnboardingStep) SetKey(v OnboardingStepKey)`

SetKey sets Key field to given value.

### HasKey

`func (o *OnboardingStep) HasKey() bool`

HasKey returns a boolean if a field has been set.

### GetState

`func (o *OnboardingStep) GetState() OnboardingStepState`

GetState returns the State field if non-nil, zero value otherwise.

### GetStateOk

`func (o *OnboardingStep) GetStateOk() (*OnboardingStepState, bool)`

GetStateOk returns a tuple with the State field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetState

`func (o *OnboardingStep) SetState(v OnboardingStepState)`

SetState sets State field to given value.

### HasState

`func (o *OnboardingStep) HasState() bool`

HasState returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


