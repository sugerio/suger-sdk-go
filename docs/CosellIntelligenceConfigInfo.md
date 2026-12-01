# CosellIntelligenceConfigInfo

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**AwsSignalsEnabled** | Pointer to **bool** | Per-cloud signal toggles are optional. We use *bool so we can distinguish three states: - nil: not set — fall back to the legacy/global CosellIntelligenceSignalsEnabled value - true: explicitly enabled for this cloud - false: explicitly disabled for this cloud  This preserves backward compatibility for orgs that only have the legacy field set while allowing clients to make explicit per-cloud overrides. AwsSignalsEnabled controls whether AWS co-sell intelligence signals are enabled | [optional] 
**AzureSignalsEnabled** | Pointer to **bool** | AzureSignalsEnabled controls whether Azure co-sell intelligence signals are enabled | [optional] 
**CosellIntelligenceSignalsEnabled** | Pointer to **bool** | CosellIntelligenceSignalsEnabled controls whether co-sell intelligence signals are enabled for the organization | [optional] 
**GcpSignalsEnabled** | Pointer to **bool** | GcpSignalsEnabled controls whether GCP co-sell intelligence signals are enabled | [optional] 

## Methods

### NewCosellIntelligenceConfigInfo

`func NewCosellIntelligenceConfigInfo() *CosellIntelligenceConfigInfo`

NewCosellIntelligenceConfigInfo instantiates a new CosellIntelligenceConfigInfo object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewCosellIntelligenceConfigInfoWithDefaults

`func NewCosellIntelligenceConfigInfoWithDefaults() *CosellIntelligenceConfigInfo`

NewCosellIntelligenceConfigInfoWithDefaults instantiates a new CosellIntelligenceConfigInfo object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetAwsSignalsEnabled

`func (o *CosellIntelligenceConfigInfo) GetAwsSignalsEnabled() bool`

GetAwsSignalsEnabled returns the AwsSignalsEnabled field if non-nil, zero value otherwise.

### GetAwsSignalsEnabledOk

`func (o *CosellIntelligenceConfigInfo) GetAwsSignalsEnabledOk() (*bool, bool)`

GetAwsSignalsEnabledOk returns a tuple with the AwsSignalsEnabled field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAwsSignalsEnabled

`func (o *CosellIntelligenceConfigInfo) SetAwsSignalsEnabled(v bool)`

SetAwsSignalsEnabled sets AwsSignalsEnabled field to given value.

### HasAwsSignalsEnabled

`func (o *CosellIntelligenceConfigInfo) HasAwsSignalsEnabled() bool`

HasAwsSignalsEnabled returns a boolean if a field has been set.

### GetAzureSignalsEnabled

`func (o *CosellIntelligenceConfigInfo) GetAzureSignalsEnabled() bool`

GetAzureSignalsEnabled returns the AzureSignalsEnabled field if non-nil, zero value otherwise.

### GetAzureSignalsEnabledOk

`func (o *CosellIntelligenceConfigInfo) GetAzureSignalsEnabledOk() (*bool, bool)`

GetAzureSignalsEnabledOk returns a tuple with the AzureSignalsEnabled field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAzureSignalsEnabled

`func (o *CosellIntelligenceConfigInfo) SetAzureSignalsEnabled(v bool)`

SetAzureSignalsEnabled sets AzureSignalsEnabled field to given value.

### HasAzureSignalsEnabled

`func (o *CosellIntelligenceConfigInfo) HasAzureSignalsEnabled() bool`

HasAzureSignalsEnabled returns a boolean if a field has been set.

### GetCosellIntelligenceSignalsEnabled

`func (o *CosellIntelligenceConfigInfo) GetCosellIntelligenceSignalsEnabled() bool`

GetCosellIntelligenceSignalsEnabled returns the CosellIntelligenceSignalsEnabled field if non-nil, zero value otherwise.

### GetCosellIntelligenceSignalsEnabledOk

`func (o *CosellIntelligenceConfigInfo) GetCosellIntelligenceSignalsEnabledOk() (*bool, bool)`

GetCosellIntelligenceSignalsEnabledOk returns a tuple with the CosellIntelligenceSignalsEnabled field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCosellIntelligenceSignalsEnabled

`func (o *CosellIntelligenceConfigInfo) SetCosellIntelligenceSignalsEnabled(v bool)`

SetCosellIntelligenceSignalsEnabled sets CosellIntelligenceSignalsEnabled field to given value.

### HasCosellIntelligenceSignalsEnabled

`func (o *CosellIntelligenceConfigInfo) HasCosellIntelligenceSignalsEnabled() bool`

HasCosellIntelligenceSignalsEnabled returns a boolean if a field has been set.

### GetGcpSignalsEnabled

`func (o *CosellIntelligenceConfigInfo) GetGcpSignalsEnabled() bool`

GetGcpSignalsEnabled returns the GcpSignalsEnabled field if non-nil, zero value otherwise.

### GetGcpSignalsEnabledOk

`func (o *CosellIntelligenceConfigInfo) GetGcpSignalsEnabledOk() (*bool, bool)`

GetGcpSignalsEnabledOk returns a tuple with the GcpSignalsEnabled field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetGcpSignalsEnabled

`func (o *CosellIntelligenceConfigInfo) SetGcpSignalsEnabled(v bool)`

SetGcpSignalsEnabled sets GcpSignalsEnabled field to given value.

### HasGcpSignalsEnabled

`func (o *CosellIntelligenceConfigInfo) HasGcpSignalsEnabled() bool`

HasGcpSignalsEnabled returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


