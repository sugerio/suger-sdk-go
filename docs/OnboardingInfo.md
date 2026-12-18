# OnboardingInfo

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Dismissed** | Pointer to **bool** | Org-scoped checklist dismissal. | [optional] 
**OrgReady** | Pointer to [**NotificationLease**](NotificationLease.md) | Read-only. Delivery state of the organization&#39;s onboarding-ready notification, which is sent at most once per organization. | [optional] 
**ReadinessNotified** | Pointer to [**map[string]ReadinessNotifiedEntry**](ReadinessNotifiedEntry.md) | Read-only. Per-integration notification markers, keyed by integration ID. | [optional] 
**SkippedSteps** | Pointer to **[]string** | Org-scoped user intent: any member&#39;s skip applies to the org. Valid values: \&quot;crm\&quot;, \&quot;notification\&quot;. | [optional] 

## Methods

### NewOnboardingInfo

`func NewOnboardingInfo() *OnboardingInfo`

NewOnboardingInfo instantiates a new OnboardingInfo object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewOnboardingInfoWithDefaults

`func NewOnboardingInfoWithDefaults() *OnboardingInfo`

NewOnboardingInfoWithDefaults instantiates a new OnboardingInfo object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetDismissed

`func (o *OnboardingInfo) GetDismissed() bool`

GetDismissed returns the Dismissed field if non-nil, zero value otherwise.

### GetDismissedOk

`func (o *OnboardingInfo) GetDismissedOk() (*bool, bool)`

GetDismissedOk returns a tuple with the Dismissed field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDismissed

`func (o *OnboardingInfo) SetDismissed(v bool)`

SetDismissed sets Dismissed field to given value.

### HasDismissed

`func (o *OnboardingInfo) HasDismissed() bool`

HasDismissed returns a boolean if a field has been set.

### GetOrgReady

`func (o *OnboardingInfo) GetOrgReady() NotificationLease`

GetOrgReady returns the OrgReady field if non-nil, zero value otherwise.

### GetOrgReadyOk

`func (o *OnboardingInfo) GetOrgReadyOk() (*NotificationLease, bool)`

GetOrgReadyOk returns a tuple with the OrgReady field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetOrgReady

`func (o *OnboardingInfo) SetOrgReady(v NotificationLease)`

SetOrgReady sets OrgReady field to given value.

### HasOrgReady

`func (o *OnboardingInfo) HasOrgReady() bool`

HasOrgReady returns a boolean if a field has been set.

### GetReadinessNotified

`func (o *OnboardingInfo) GetReadinessNotified() map[string]ReadinessNotifiedEntry`

GetReadinessNotified returns the ReadinessNotified field if non-nil, zero value otherwise.

### GetReadinessNotifiedOk

`func (o *OnboardingInfo) GetReadinessNotifiedOk() (*map[string]ReadinessNotifiedEntry, bool)`

GetReadinessNotifiedOk returns a tuple with the ReadinessNotified field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetReadinessNotified

`func (o *OnboardingInfo) SetReadinessNotified(v map[string]ReadinessNotifiedEntry)`

SetReadinessNotified sets ReadinessNotified field to given value.

### HasReadinessNotified

`func (o *OnboardingInfo) HasReadinessNotified() bool`

HasReadinessNotified returns a boolean if a field has been set.

### GetSkippedSteps

`func (o *OnboardingInfo) GetSkippedSteps() []string`

GetSkippedSteps returns the SkippedSteps field if non-nil, zero value otherwise.

### GetSkippedStepsOk

`func (o *OnboardingInfo) GetSkippedStepsOk() (*[]string, bool)`

GetSkippedStepsOk returns a tuple with the SkippedSteps field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSkippedSteps

`func (o *OnboardingInfo) SetSkippedSteps(v []string)`

SetSkippedSteps sets SkippedSteps field to given value.

### HasSkippedSteps

`func (o *OnboardingInfo) HasSkippedSteps() bool`

HasSkippedSteps returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


