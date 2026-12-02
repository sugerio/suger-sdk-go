# StructsFundingApplicationInfo

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**AwsBenefitAllocation** | Pointer to [**TypesBenefitAllocation**](TypesBenefitAllocation.md) |  | [optional] 
**AwsBenefitAllocations** | Pointer to [**[]TypesBenefitAllocation**](TypesBenefitAllocation.md) | AWSBenefitAllocations is every allocation AWS gave the application, primary first; awsBenefitAllocation holds the primary (see MergeAWSBenefitAllocation) for readers that expect one. AWS can give one application several: a legacy MDF combo request has a cash and a credit pool, and AWS re-creates some credit allocations. Rows synced before this field existed leave it empty. | [optional] 
**AwsBenefitApplication** | Pointer to [**TypesBenefitApplication**](TypesBenefitApplication.md) |  | [optional] 
**CosellAgent** | Pointer to [**FundingApplicationCosellAgentInfo**](FundingApplicationCosellAgentInfo.md) | CosellAgent is set when the Co-sell Agent filed the application, so the console can say who filed it and who approved it. | [optional] 

## Methods

### NewStructsFundingApplicationInfo

`func NewStructsFundingApplicationInfo() *StructsFundingApplicationInfo`

NewStructsFundingApplicationInfo instantiates a new StructsFundingApplicationInfo object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewStructsFundingApplicationInfoWithDefaults

`func NewStructsFundingApplicationInfoWithDefaults() *StructsFundingApplicationInfo`

NewStructsFundingApplicationInfoWithDefaults instantiates a new StructsFundingApplicationInfo object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetAwsBenefitAllocation

`func (o *StructsFundingApplicationInfo) GetAwsBenefitAllocation() TypesBenefitAllocation`

GetAwsBenefitAllocation returns the AwsBenefitAllocation field if non-nil, zero value otherwise.

### GetAwsBenefitAllocationOk

`func (o *StructsFundingApplicationInfo) GetAwsBenefitAllocationOk() (*TypesBenefitAllocation, bool)`

GetAwsBenefitAllocationOk returns a tuple with the AwsBenefitAllocation field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAwsBenefitAllocation

`func (o *StructsFundingApplicationInfo) SetAwsBenefitAllocation(v TypesBenefitAllocation)`

SetAwsBenefitAllocation sets AwsBenefitAllocation field to given value.

### HasAwsBenefitAllocation

`func (o *StructsFundingApplicationInfo) HasAwsBenefitAllocation() bool`

HasAwsBenefitAllocation returns a boolean if a field has been set.

### GetAwsBenefitAllocations

`func (o *StructsFundingApplicationInfo) GetAwsBenefitAllocations() []TypesBenefitAllocation`

GetAwsBenefitAllocations returns the AwsBenefitAllocations field if non-nil, zero value otherwise.

### GetAwsBenefitAllocationsOk

`func (o *StructsFundingApplicationInfo) GetAwsBenefitAllocationsOk() (*[]TypesBenefitAllocation, bool)`

GetAwsBenefitAllocationsOk returns a tuple with the AwsBenefitAllocations field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAwsBenefitAllocations

`func (o *StructsFundingApplicationInfo) SetAwsBenefitAllocations(v []TypesBenefitAllocation)`

SetAwsBenefitAllocations sets AwsBenefitAllocations field to given value.

### HasAwsBenefitAllocations

`func (o *StructsFundingApplicationInfo) HasAwsBenefitAllocations() bool`

HasAwsBenefitAllocations returns a boolean if a field has been set.

### GetAwsBenefitApplication

`func (o *StructsFundingApplicationInfo) GetAwsBenefitApplication() TypesBenefitApplication`

GetAwsBenefitApplication returns the AwsBenefitApplication field if non-nil, zero value otherwise.

### GetAwsBenefitApplicationOk

`func (o *StructsFundingApplicationInfo) GetAwsBenefitApplicationOk() (*TypesBenefitApplication, bool)`

GetAwsBenefitApplicationOk returns a tuple with the AwsBenefitApplication field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAwsBenefitApplication

`func (o *StructsFundingApplicationInfo) SetAwsBenefitApplication(v TypesBenefitApplication)`

SetAwsBenefitApplication sets AwsBenefitApplication field to given value.

### HasAwsBenefitApplication

`func (o *StructsFundingApplicationInfo) HasAwsBenefitApplication() bool`

HasAwsBenefitApplication returns a boolean if a field has been set.

### GetCosellAgent

`func (o *StructsFundingApplicationInfo) GetCosellAgent() FundingApplicationCosellAgentInfo`

GetCosellAgent returns the CosellAgent field if non-nil, zero value otherwise.

### GetCosellAgentOk

`func (o *StructsFundingApplicationInfo) GetCosellAgentOk() (*FundingApplicationCosellAgentInfo, bool)`

GetCosellAgentOk returns a tuple with the CosellAgent field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCosellAgent

`func (o *StructsFundingApplicationInfo) SetCosellAgent(v FundingApplicationCosellAgentInfo)`

SetCosellAgent sets CosellAgent field to given value.

### HasCosellAgent

`func (o *StructsFundingApplicationInfo) HasCosellAgent() bool`

HasCosellAgent returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


