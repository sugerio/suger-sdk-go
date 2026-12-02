# OnboardingStatus

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**CompletedCount** | Pointer to **int32** | Number of done steps (skipped steps never count). | [optional] 
**Dismissed** | Pointer to **bool** | Org-scoped checklist dismissal (page stays reachable). | [optional] 
**SkippedSteps** | Pointer to **[]string** | Raw persisted skip intent, verbatim. Distinct from step.state &#x3D;&#x3D; \&quot;skipped\&quot;: derived-done overrides skip for RENDERING, so a skipped step that later completes shows done while its intent stays here. To change it, send this list back — modified — to UpdateOnboardingInfo (PATCH /org/{orgId}/onboarding/info), whose skippedSteps is a full replacement array. Build that array from THIS list; rebuilding it from the visible step states silently erases intent hidden behind steps that have since completed. Never omitted (empty &#x3D; []). | [optional] 
**Steps** | Pointer to [**[]OnboardingStep**](OnboardingStep.md) |  | [optional] 
**TotalCount** | Pointer to **int32** |  | [optional] 

## Methods

### NewOnboardingStatus

`func NewOnboardingStatus() *OnboardingStatus`

NewOnboardingStatus instantiates a new OnboardingStatus object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewOnboardingStatusWithDefaults

`func NewOnboardingStatusWithDefaults() *OnboardingStatus`

NewOnboardingStatusWithDefaults instantiates a new OnboardingStatus object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetCompletedCount

`func (o *OnboardingStatus) GetCompletedCount() int32`

GetCompletedCount returns the CompletedCount field if non-nil, zero value otherwise.

### GetCompletedCountOk

`func (o *OnboardingStatus) GetCompletedCountOk() (*int32, bool)`

GetCompletedCountOk returns a tuple with the CompletedCount field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCompletedCount

`func (o *OnboardingStatus) SetCompletedCount(v int32)`

SetCompletedCount sets CompletedCount field to given value.

### HasCompletedCount

`func (o *OnboardingStatus) HasCompletedCount() bool`

HasCompletedCount returns a boolean if a field has been set.

### GetDismissed

`func (o *OnboardingStatus) GetDismissed() bool`

GetDismissed returns the Dismissed field if non-nil, zero value otherwise.

### GetDismissedOk

`func (o *OnboardingStatus) GetDismissedOk() (*bool, bool)`

GetDismissedOk returns a tuple with the Dismissed field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDismissed

`func (o *OnboardingStatus) SetDismissed(v bool)`

SetDismissed sets Dismissed field to given value.

### HasDismissed

`func (o *OnboardingStatus) HasDismissed() bool`

HasDismissed returns a boolean if a field has been set.

### GetSkippedSteps

`func (o *OnboardingStatus) GetSkippedSteps() []string`

GetSkippedSteps returns the SkippedSteps field if non-nil, zero value otherwise.

### GetSkippedStepsOk

`func (o *OnboardingStatus) GetSkippedStepsOk() (*[]string, bool)`

GetSkippedStepsOk returns a tuple with the SkippedSteps field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSkippedSteps

`func (o *OnboardingStatus) SetSkippedSteps(v []string)`

SetSkippedSteps sets SkippedSteps field to given value.

### HasSkippedSteps

`func (o *OnboardingStatus) HasSkippedSteps() bool`

HasSkippedSteps returns a boolean if a field has been set.

### GetSteps

`func (o *OnboardingStatus) GetSteps() []OnboardingStep`

GetSteps returns the Steps field if non-nil, zero value otherwise.

### GetStepsOk

`func (o *OnboardingStatus) GetStepsOk() (*[]OnboardingStep, bool)`

GetStepsOk returns a tuple with the Steps field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSteps

`func (o *OnboardingStatus) SetSteps(v []OnboardingStep)`

SetSteps sets Steps field to given value.

### HasSteps

`func (o *OnboardingStatus) HasSteps() bool`

HasSteps returns a boolean if a field has been set.

### GetTotalCount

`func (o *OnboardingStatus) GetTotalCount() int32`

GetTotalCount returns the TotalCount field if non-nil, zero value otherwise.

### GetTotalCountOk

`func (o *OnboardingStatus) GetTotalCountOk() (*int32, bool)`

GetTotalCountOk returns a tuple with the TotalCount field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTotalCount

`func (o *OnboardingStatus) SetTotalCount(v int32)`

SetTotalCount sets TotalCount field to given value.

### HasTotalCount

`func (o *OnboardingStatus) HasTotalCount() bool`

HasTotalCount returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


