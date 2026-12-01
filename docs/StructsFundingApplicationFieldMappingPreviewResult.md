# StructsFundingApplicationFieldMappingPreviewResult

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**CrmOpportunityID** | Pointer to **string** |  | [optional] 
**FundingApplication** | Pointer to **map[string]map[string]interface{}** |  | [optional] 
**MappingErrors** | Pointer to [**[]StructsFundingApplicationFieldMappingIssue**](StructsFundingApplicationFieldMappingIssue.md) |  | [optional] 
**Success** | Pointer to **bool** |  | [optional] 
**Warnings** | Pointer to [**[]StructsFundingApplicationFieldMappingIssue**](StructsFundingApplicationFieldMappingIssue.md) |  | [optional] 

## Methods

### NewStructsFundingApplicationFieldMappingPreviewResult

`func NewStructsFundingApplicationFieldMappingPreviewResult() *StructsFundingApplicationFieldMappingPreviewResult`

NewStructsFundingApplicationFieldMappingPreviewResult instantiates a new StructsFundingApplicationFieldMappingPreviewResult object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewStructsFundingApplicationFieldMappingPreviewResultWithDefaults

`func NewStructsFundingApplicationFieldMappingPreviewResultWithDefaults() *StructsFundingApplicationFieldMappingPreviewResult`

NewStructsFundingApplicationFieldMappingPreviewResultWithDefaults instantiates a new StructsFundingApplicationFieldMappingPreviewResult object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetCrmOpportunityID

`func (o *StructsFundingApplicationFieldMappingPreviewResult) GetCrmOpportunityID() string`

GetCrmOpportunityID returns the CrmOpportunityID field if non-nil, zero value otherwise.

### GetCrmOpportunityIDOk

`func (o *StructsFundingApplicationFieldMappingPreviewResult) GetCrmOpportunityIDOk() (*string, bool)`

GetCrmOpportunityIDOk returns a tuple with the CrmOpportunityID field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCrmOpportunityID

`func (o *StructsFundingApplicationFieldMappingPreviewResult) SetCrmOpportunityID(v string)`

SetCrmOpportunityID sets CrmOpportunityID field to given value.

### HasCrmOpportunityID

`func (o *StructsFundingApplicationFieldMappingPreviewResult) HasCrmOpportunityID() bool`

HasCrmOpportunityID returns a boolean if a field has been set.

### GetFundingApplication

`func (o *StructsFundingApplicationFieldMappingPreviewResult) GetFundingApplication() map[string]map[string]interface{}`

GetFundingApplication returns the FundingApplication field if non-nil, zero value otherwise.

### GetFundingApplicationOk

`func (o *StructsFundingApplicationFieldMappingPreviewResult) GetFundingApplicationOk() (*map[string]map[string]interface{}, bool)`

GetFundingApplicationOk returns a tuple with the FundingApplication field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetFundingApplication

`func (o *StructsFundingApplicationFieldMappingPreviewResult) SetFundingApplication(v map[string]map[string]interface{})`

SetFundingApplication sets FundingApplication field to given value.

### HasFundingApplication

`func (o *StructsFundingApplicationFieldMappingPreviewResult) HasFundingApplication() bool`

HasFundingApplication returns a boolean if a field has been set.

### GetMappingErrors

`func (o *StructsFundingApplicationFieldMappingPreviewResult) GetMappingErrors() []StructsFundingApplicationFieldMappingIssue`

GetMappingErrors returns the MappingErrors field if non-nil, zero value otherwise.

### GetMappingErrorsOk

`func (o *StructsFundingApplicationFieldMappingPreviewResult) GetMappingErrorsOk() (*[]StructsFundingApplicationFieldMappingIssue, bool)`

GetMappingErrorsOk returns a tuple with the MappingErrors field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMappingErrors

`func (o *StructsFundingApplicationFieldMappingPreviewResult) SetMappingErrors(v []StructsFundingApplicationFieldMappingIssue)`

SetMappingErrors sets MappingErrors field to given value.

### HasMappingErrors

`func (o *StructsFundingApplicationFieldMappingPreviewResult) HasMappingErrors() bool`

HasMappingErrors returns a boolean if a field has been set.

### GetSuccess

`func (o *StructsFundingApplicationFieldMappingPreviewResult) GetSuccess() bool`

GetSuccess returns the Success field if non-nil, zero value otherwise.

### GetSuccessOk

`func (o *StructsFundingApplicationFieldMappingPreviewResult) GetSuccessOk() (*bool, bool)`

GetSuccessOk returns a tuple with the Success field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSuccess

`func (o *StructsFundingApplicationFieldMappingPreviewResult) SetSuccess(v bool)`

SetSuccess sets Success field to given value.

### HasSuccess

`func (o *StructsFundingApplicationFieldMappingPreviewResult) HasSuccess() bool`

HasSuccess returns a boolean if a field has been set.

### GetWarnings

`func (o *StructsFundingApplicationFieldMappingPreviewResult) GetWarnings() []StructsFundingApplicationFieldMappingIssue`

GetWarnings returns the Warnings field if non-nil, zero value otherwise.

### GetWarningsOk

`func (o *StructsFundingApplicationFieldMappingPreviewResult) GetWarningsOk() (*[]StructsFundingApplicationFieldMappingIssue, bool)`

GetWarningsOk returns a tuple with the Warnings field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetWarnings

`func (o *StructsFundingApplicationFieldMappingPreviewResult) SetWarnings(v []StructsFundingApplicationFieldMappingIssue)`

SetWarnings sets Warnings field to given value.

### HasWarnings

`func (o *StructsFundingApplicationFieldMappingPreviewResult) HasWarnings() bool`

HasWarnings returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


