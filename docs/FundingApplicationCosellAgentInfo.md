# FundingApplicationCosellAgentInfo

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**ApprovedBy** | Pointer to **string** | ApprovedBy is the person who approved it; in AUTO, the person the run acted for. | [optional] 
**Mode** | Pointer to [**StructsCosellAgentMode**](StructsCosellAgentMode.md) |  | [optional] 
**ReferralId** | Pointer to **string** | ReferralID is the co-sell referral the application was filed for. | [optional] 
**RunId** | Pointer to **string** | RunID is the agent run that proposed it (\&quot;chat\&quot; for one made in the co-sell chat). | [optional] 
**SkillId** | Pointer to **string** | SkillID is the agent skill that proposed it. | [optional] 

## Methods

### NewFundingApplicationCosellAgentInfo

`func NewFundingApplicationCosellAgentInfo() *FundingApplicationCosellAgentInfo`

NewFundingApplicationCosellAgentInfo instantiates a new FundingApplicationCosellAgentInfo object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewFundingApplicationCosellAgentInfoWithDefaults

`func NewFundingApplicationCosellAgentInfoWithDefaults() *FundingApplicationCosellAgentInfo`

NewFundingApplicationCosellAgentInfoWithDefaults instantiates a new FundingApplicationCosellAgentInfo object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetApprovedBy

`func (o *FundingApplicationCosellAgentInfo) GetApprovedBy() string`

GetApprovedBy returns the ApprovedBy field if non-nil, zero value otherwise.

### GetApprovedByOk

`func (o *FundingApplicationCosellAgentInfo) GetApprovedByOk() (*string, bool)`

GetApprovedByOk returns a tuple with the ApprovedBy field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetApprovedBy

`func (o *FundingApplicationCosellAgentInfo) SetApprovedBy(v string)`

SetApprovedBy sets ApprovedBy field to given value.

### HasApprovedBy

`func (o *FundingApplicationCosellAgentInfo) HasApprovedBy() bool`

HasApprovedBy returns a boolean if a field has been set.

### GetMode

`func (o *FundingApplicationCosellAgentInfo) GetMode() StructsCosellAgentMode`

GetMode returns the Mode field if non-nil, zero value otherwise.

### GetModeOk

`func (o *FundingApplicationCosellAgentInfo) GetModeOk() (*StructsCosellAgentMode, bool)`

GetModeOk returns a tuple with the Mode field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMode

`func (o *FundingApplicationCosellAgentInfo) SetMode(v StructsCosellAgentMode)`

SetMode sets Mode field to given value.

### HasMode

`func (o *FundingApplicationCosellAgentInfo) HasMode() bool`

HasMode returns a boolean if a field has been set.

### GetReferralId

`func (o *FundingApplicationCosellAgentInfo) GetReferralId() string`

GetReferralId returns the ReferralId field if non-nil, zero value otherwise.

### GetReferralIdOk

`func (o *FundingApplicationCosellAgentInfo) GetReferralIdOk() (*string, bool)`

GetReferralIdOk returns a tuple with the ReferralId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetReferralId

`func (o *FundingApplicationCosellAgentInfo) SetReferralId(v string)`

SetReferralId sets ReferralId field to given value.

### HasReferralId

`func (o *FundingApplicationCosellAgentInfo) HasReferralId() bool`

HasReferralId returns a boolean if a field has been set.

### GetRunId

`func (o *FundingApplicationCosellAgentInfo) GetRunId() string`

GetRunId returns the RunId field if non-nil, zero value otherwise.

### GetRunIdOk

`func (o *FundingApplicationCosellAgentInfo) GetRunIdOk() (*string, bool)`

GetRunIdOk returns a tuple with the RunId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRunId

`func (o *FundingApplicationCosellAgentInfo) SetRunId(v string)`

SetRunId sets RunId field to given value.

### HasRunId

`func (o *FundingApplicationCosellAgentInfo) HasRunId() bool`

HasRunId returns a boolean if a field has been set.

### GetSkillId

`func (o *FundingApplicationCosellAgentInfo) GetSkillId() string`

GetSkillId returns the SkillId field if non-nil, zero value otherwise.

### GetSkillIdOk

`func (o *FundingApplicationCosellAgentInfo) GetSkillIdOk() (*string, bool)`

GetSkillIdOk returns a tuple with the SkillId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSkillId

`func (o *FundingApplicationCosellAgentInfo) SetSkillId(v string)`

SetSkillId sets SkillId field to given value.

### HasSkillId

`func (o *FundingApplicationCosellAgentInfo) HasSkillId() bool`

HasSkillId returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


