# LeadEnrichmentAutoShare

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Conditions** | Pointer to **string** | Conditions is a SOQL WHERE-clause body, in the same string form the existing co-sell auto-share query builder already consumes. It is operator-authored input that reaches a query against the customer&#39;s own Salesforce, so it MUST pass salesforce.ValidateSyncFilterCondition before any SOQL is built — on save, on preview, and on the scheduled run alike. pkg/structs cannot call that validator itself (pkg/integration/salesforce imports this package), so the handler does. | [optional] 
**Enabled** | Pointer to **bool** | Enabled gates the scheduled run and DEFAULTS TO FALSE. Configuring or validating a condition must never be the thing that starts creating leads; turning this on is. It is per config, so the Lead and Contact populations enable independently, and it gates only the automatic path. | [optional] 

## Methods

### NewLeadEnrichmentAutoShare

`func NewLeadEnrichmentAutoShare() *LeadEnrichmentAutoShare`

NewLeadEnrichmentAutoShare instantiates a new LeadEnrichmentAutoShare object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewLeadEnrichmentAutoShareWithDefaults

`func NewLeadEnrichmentAutoShareWithDefaults() *LeadEnrichmentAutoShare`

NewLeadEnrichmentAutoShareWithDefaults instantiates a new LeadEnrichmentAutoShare object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetConditions

`func (o *LeadEnrichmentAutoShare) GetConditions() string`

GetConditions returns the Conditions field if non-nil, zero value otherwise.

### GetConditionsOk

`func (o *LeadEnrichmentAutoShare) GetConditionsOk() (*string, bool)`

GetConditionsOk returns a tuple with the Conditions field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetConditions

`func (o *LeadEnrichmentAutoShare) SetConditions(v string)`

SetConditions sets Conditions field to given value.

### HasConditions

`func (o *LeadEnrichmentAutoShare) HasConditions() bool`

HasConditions returns a boolean if a field has been set.

### GetEnabled

`func (o *LeadEnrichmentAutoShare) GetEnabled() bool`

GetEnabled returns the Enabled field if non-nil, zero value otherwise.

### GetEnabledOk

`func (o *LeadEnrichmentAutoShare) GetEnabledOk() (*bool, bool)`

GetEnabledOk returns a tuple with the Enabled field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetEnabled

`func (o *LeadEnrichmentAutoShare) SetEnabled(v bool)`

SetEnabled sets Enabled field to given value.

### HasEnabled

`func (o *LeadEnrichmentAutoShare) HasEnabled() bool`

HasEnabled returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


