# UnifiedPlan

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Commits** | Pointer to [**[]UnifiedCommit**](UnifiedCommit.md) | Commits are the non-usage, recurring / committed fees. AWS -&gt; Entitled commit dimensions (ConfigurableUpfrontPricingTerm). Azure -&gt; the plan&#39;s recurrentPrice (a flat monthly/annual subscription fee — NOT a contractual commitment; named \&quot;commits\&quot; only for cross-partner consistency with the AWS model). GCP -&gt; subscription / fixed price. | [optional] 
**Dimensions** | Pointer to [**[]UnifiedDimension**](UnifiedDimension.md) | Dimensions are the per-unit metered charges. AWS -&gt; ExternallyMetered dimensions (UsageBasedPricingTerm). Azure -&gt; the plan&#39;s customMeters. GCP -&gt; usage fees / metrics. | [optional] 
**PlanId** | Pointer to **string** | PlanId locates the plan. AWS: omit/\&quot;\&quot; (single implicit default offer). Azure: plan.identity.externalId. GCP: purchase option / service level name. | [optional] 
**State** | Pointer to **string** | State changes the plan lifecycle. Azure only (AWS/GCP ignore it): active -&gt; generallyAvailable, deprecated -&gt; deprecated, hidden -&gt; plan visibility \&quot;hidden\&quot;. | [optional] 

## Methods

### NewUnifiedPlan

`func NewUnifiedPlan() *UnifiedPlan`

NewUnifiedPlan instantiates a new UnifiedPlan object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewUnifiedPlanWithDefaults

`func NewUnifiedPlanWithDefaults() *UnifiedPlan`

NewUnifiedPlanWithDefaults instantiates a new UnifiedPlan object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetCommits

`func (o *UnifiedPlan) GetCommits() []UnifiedCommit`

GetCommits returns the Commits field if non-nil, zero value otherwise.

### GetCommitsOk

`func (o *UnifiedPlan) GetCommitsOk() (*[]UnifiedCommit, bool)`

GetCommitsOk returns a tuple with the Commits field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCommits

`func (o *UnifiedPlan) SetCommits(v []UnifiedCommit)`

SetCommits sets Commits field to given value.

### HasCommits

`func (o *UnifiedPlan) HasCommits() bool`

HasCommits returns a boolean if a field has been set.

### GetDimensions

`func (o *UnifiedPlan) GetDimensions() []UnifiedDimension`

GetDimensions returns the Dimensions field if non-nil, zero value otherwise.

### GetDimensionsOk

`func (o *UnifiedPlan) GetDimensionsOk() (*[]UnifiedDimension, bool)`

GetDimensionsOk returns a tuple with the Dimensions field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDimensions

`func (o *UnifiedPlan) SetDimensions(v []UnifiedDimension)`

SetDimensions sets Dimensions field to given value.

### HasDimensions

`func (o *UnifiedPlan) HasDimensions() bool`

HasDimensions returns a boolean if a field has been set.

### GetPlanId

`func (o *UnifiedPlan) GetPlanId() string`

GetPlanId returns the PlanId field if non-nil, zero value otherwise.

### GetPlanIdOk

`func (o *UnifiedPlan) GetPlanIdOk() (*string, bool)`

GetPlanIdOk returns a tuple with the PlanId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPlanId

`func (o *UnifiedPlan) SetPlanId(v string)`

SetPlanId sets PlanId field to given value.

### HasPlanId

`func (o *UnifiedPlan) HasPlanId() bool`

HasPlanId returns a boolean if a field has been set.

### GetState

`func (o *UnifiedPlan) GetState() string`

GetState returns the State field if non-nil, zero value otherwise.

### GetStateOk

`func (o *UnifiedPlan) GetStateOk() (*string, bool)`

GetStateOk returns a tuple with the State field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetState

`func (o *UnifiedPlan) SetState(v string)`

SetState sets State field to given value.

### HasState

`func (o *UnifiedPlan) HasState() bool`

HasState returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


