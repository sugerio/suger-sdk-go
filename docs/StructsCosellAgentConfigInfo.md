# StructsCosellAgentConfigInfo

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**CustomSkills** | Pointer to [**[]StructsCosellAgentCustomSkill**](StructsCosellAgentCustomSkill.md) | CustomSkills are the skills the org&#39;s admins wrote. Any mix of standard and custom skills may be on. | [optional] 
**Enabled** | Pointer to **bool** | Enabled turns the agent on for the org. Off by default. | [optional] 
**Integrations** | Pointer to [**[]StructsCosellAgentIntegration**](StructsCosellAgentIntegration.md) | Integrations are the outside systems the agent may use, each Read-only, Edit or Full, as far as that integration&#39;s own actions reach. Selected means enabled. | [optional] 
**KnowledgeBases** | Pointer to [**[]StructsCosellAgentKnowledgeBase**](StructsCosellAgentKnowledgeBase.md) | KnowledgeBases are the org&#39;s Insulin knowledge bases the agent may use, each Read or Edit. | [optional] 
**Mode** | Pointer to [**StructsCosellAgentMode**](StructsCosellAgentMode.md) | Mode is REVIEW (the default) or AUTO. | [optional] 
**Model** | Pointer to **string** | Model is the AI model the agent runs on, as the AI service lists it (e.g. \&quot;gpt-5.4\&quot;). Empty means the default: Suger&#39;s hosted model, or the org&#39;s own when it has one. | [optional] 
**NightlyRun** | Pointer to **bool** | NightlyRun runs the agent by itself every night (between 2 and 4 AM Pacific) while it is enabled. Off by default: an org opts in, so it spends AI credit only when it wants to. | [optional] 
**NightlyRunAt** | Pointer to **time.Time** | NightlyRunAt is when nightly runs were turned on. Set by the server with NightlyRunBy. | [optional] 
**NightlyRunBy** | Pointer to **string** | NightlyRunBy is the user who turned nightly runs on; each nightly run acts as them. Set by the server when a save turns nightly runs on; a value sent in the request is ignored. | [optional] 
**StandardSkills** | Pointer to **map[string]bool** | StandardSkills holds the standard skills the org turned on or off, by skill id. A standard skill missing from the map is on. | [optional] 

## Methods

### NewStructsCosellAgentConfigInfo

`func NewStructsCosellAgentConfigInfo() *StructsCosellAgentConfigInfo`

NewStructsCosellAgentConfigInfo instantiates a new StructsCosellAgentConfigInfo object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewStructsCosellAgentConfigInfoWithDefaults

`func NewStructsCosellAgentConfigInfoWithDefaults() *StructsCosellAgentConfigInfo`

NewStructsCosellAgentConfigInfoWithDefaults instantiates a new StructsCosellAgentConfigInfo object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetCustomSkills

`func (o *StructsCosellAgentConfigInfo) GetCustomSkills() []StructsCosellAgentCustomSkill`

GetCustomSkills returns the CustomSkills field if non-nil, zero value otherwise.

### GetCustomSkillsOk

`func (o *StructsCosellAgentConfigInfo) GetCustomSkillsOk() (*[]StructsCosellAgentCustomSkill, bool)`

GetCustomSkillsOk returns a tuple with the CustomSkills field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCustomSkills

`func (o *StructsCosellAgentConfigInfo) SetCustomSkills(v []StructsCosellAgentCustomSkill)`

SetCustomSkills sets CustomSkills field to given value.

### HasCustomSkills

`func (o *StructsCosellAgentConfigInfo) HasCustomSkills() bool`

HasCustomSkills returns a boolean if a field has been set.

### GetEnabled

`func (o *StructsCosellAgentConfigInfo) GetEnabled() bool`

GetEnabled returns the Enabled field if non-nil, zero value otherwise.

### GetEnabledOk

`func (o *StructsCosellAgentConfigInfo) GetEnabledOk() (*bool, bool)`

GetEnabledOk returns a tuple with the Enabled field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetEnabled

`func (o *StructsCosellAgentConfigInfo) SetEnabled(v bool)`

SetEnabled sets Enabled field to given value.

### HasEnabled

`func (o *StructsCosellAgentConfigInfo) HasEnabled() bool`

HasEnabled returns a boolean if a field has been set.

### GetIntegrations

`func (o *StructsCosellAgentConfigInfo) GetIntegrations() []StructsCosellAgentIntegration`

GetIntegrations returns the Integrations field if non-nil, zero value otherwise.

### GetIntegrationsOk

`func (o *StructsCosellAgentConfigInfo) GetIntegrationsOk() (*[]StructsCosellAgentIntegration, bool)`

GetIntegrationsOk returns a tuple with the Integrations field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetIntegrations

`func (o *StructsCosellAgentConfigInfo) SetIntegrations(v []StructsCosellAgentIntegration)`

SetIntegrations sets Integrations field to given value.

### HasIntegrations

`func (o *StructsCosellAgentConfigInfo) HasIntegrations() bool`

HasIntegrations returns a boolean if a field has been set.

### GetKnowledgeBases

`func (o *StructsCosellAgentConfigInfo) GetKnowledgeBases() []StructsCosellAgentKnowledgeBase`

GetKnowledgeBases returns the KnowledgeBases field if non-nil, zero value otherwise.

### GetKnowledgeBasesOk

`func (o *StructsCosellAgentConfigInfo) GetKnowledgeBasesOk() (*[]StructsCosellAgentKnowledgeBase, bool)`

GetKnowledgeBasesOk returns a tuple with the KnowledgeBases field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetKnowledgeBases

`func (o *StructsCosellAgentConfigInfo) SetKnowledgeBases(v []StructsCosellAgentKnowledgeBase)`

SetKnowledgeBases sets KnowledgeBases field to given value.

### HasKnowledgeBases

`func (o *StructsCosellAgentConfigInfo) HasKnowledgeBases() bool`

HasKnowledgeBases returns a boolean if a field has been set.

### GetMode

`func (o *StructsCosellAgentConfigInfo) GetMode() StructsCosellAgentMode`

GetMode returns the Mode field if non-nil, zero value otherwise.

### GetModeOk

`func (o *StructsCosellAgentConfigInfo) GetModeOk() (*StructsCosellAgentMode, bool)`

GetModeOk returns a tuple with the Mode field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMode

`func (o *StructsCosellAgentConfigInfo) SetMode(v StructsCosellAgentMode)`

SetMode sets Mode field to given value.

### HasMode

`func (o *StructsCosellAgentConfigInfo) HasMode() bool`

HasMode returns a boolean if a field has been set.

### GetModel

`func (o *StructsCosellAgentConfigInfo) GetModel() string`

GetModel returns the Model field if non-nil, zero value otherwise.

### GetModelOk

`func (o *StructsCosellAgentConfigInfo) GetModelOk() (*string, bool)`

GetModelOk returns a tuple with the Model field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetModel

`func (o *StructsCosellAgentConfigInfo) SetModel(v string)`

SetModel sets Model field to given value.

### HasModel

`func (o *StructsCosellAgentConfigInfo) HasModel() bool`

HasModel returns a boolean if a field has been set.

### GetNightlyRun

`func (o *StructsCosellAgentConfigInfo) GetNightlyRun() bool`

GetNightlyRun returns the NightlyRun field if non-nil, zero value otherwise.

### GetNightlyRunOk

`func (o *StructsCosellAgentConfigInfo) GetNightlyRunOk() (*bool, bool)`

GetNightlyRunOk returns a tuple with the NightlyRun field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetNightlyRun

`func (o *StructsCosellAgentConfigInfo) SetNightlyRun(v bool)`

SetNightlyRun sets NightlyRun field to given value.

### HasNightlyRun

`func (o *StructsCosellAgentConfigInfo) HasNightlyRun() bool`

HasNightlyRun returns a boolean if a field has been set.

### GetNightlyRunAt

`func (o *StructsCosellAgentConfigInfo) GetNightlyRunAt() time.Time`

GetNightlyRunAt returns the NightlyRunAt field if non-nil, zero value otherwise.

### GetNightlyRunAtOk

`func (o *StructsCosellAgentConfigInfo) GetNightlyRunAtOk() (*time.Time, bool)`

GetNightlyRunAtOk returns a tuple with the NightlyRunAt field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetNightlyRunAt

`func (o *StructsCosellAgentConfigInfo) SetNightlyRunAt(v time.Time)`

SetNightlyRunAt sets NightlyRunAt field to given value.

### HasNightlyRunAt

`func (o *StructsCosellAgentConfigInfo) HasNightlyRunAt() bool`

HasNightlyRunAt returns a boolean if a field has been set.

### GetNightlyRunBy

`func (o *StructsCosellAgentConfigInfo) GetNightlyRunBy() string`

GetNightlyRunBy returns the NightlyRunBy field if non-nil, zero value otherwise.

### GetNightlyRunByOk

`func (o *StructsCosellAgentConfigInfo) GetNightlyRunByOk() (*string, bool)`

GetNightlyRunByOk returns a tuple with the NightlyRunBy field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetNightlyRunBy

`func (o *StructsCosellAgentConfigInfo) SetNightlyRunBy(v string)`

SetNightlyRunBy sets NightlyRunBy field to given value.

### HasNightlyRunBy

`func (o *StructsCosellAgentConfigInfo) HasNightlyRunBy() bool`

HasNightlyRunBy returns a boolean if a field has been set.

### GetStandardSkills

`func (o *StructsCosellAgentConfigInfo) GetStandardSkills() map[string]bool`

GetStandardSkills returns the StandardSkills field if non-nil, zero value otherwise.

### GetStandardSkillsOk

`func (o *StructsCosellAgentConfigInfo) GetStandardSkillsOk() (*map[string]bool, bool)`

GetStandardSkillsOk returns a tuple with the StandardSkills field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetStandardSkills

`func (o *StructsCosellAgentConfigInfo) SetStandardSkills(v map[string]bool)`

SetStandardSkills sets StandardSkills field to given value.

### HasStandardSkills

`func (o *StructsCosellAgentConfigInfo) HasStandardSkills() bool`

HasStandardSkills returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


