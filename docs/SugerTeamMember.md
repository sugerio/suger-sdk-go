# SugerTeamMember

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Email** | Pointer to **string** |  | [optional] 
**Name** | Pointer to **string** |  | [optional] 
**Role** | Pointer to **string** | Role is a system-set role, not user-editable: \&quot;Partner Manager\&quot; (always the first member), or one of the CRM roles a co-sell field mapping stamps on the people it maps from the org&#39;s CRM (PE-13050: \&quot;Opportunity Owner\&quot;, \&quot;Account Owner\&quot;, \&quot;CSM\&quot;, \&quot;Account Manager\&quot;). One email is one member: a person the CRM names who is already on the team takes the role on their own row, and a person named for several roles holds the first. The CRM sync replaces the holder of a role when the CRM names someone else, and never touches the first member or a member without a CRM role. | [optional] 
**Title** | Pointer to **string** |  | [optional] 

## Methods

### NewSugerTeamMember

`func NewSugerTeamMember() *SugerTeamMember`

NewSugerTeamMember instantiates a new SugerTeamMember object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewSugerTeamMemberWithDefaults

`func NewSugerTeamMemberWithDefaults() *SugerTeamMember`

NewSugerTeamMemberWithDefaults instantiates a new SugerTeamMember object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetEmail

`func (o *SugerTeamMember) GetEmail() string`

GetEmail returns the Email field if non-nil, zero value otherwise.

### GetEmailOk

`func (o *SugerTeamMember) GetEmailOk() (*string, bool)`

GetEmailOk returns a tuple with the Email field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetEmail

`func (o *SugerTeamMember) SetEmail(v string)`

SetEmail sets Email field to given value.

### HasEmail

`func (o *SugerTeamMember) HasEmail() bool`

HasEmail returns a boolean if a field has been set.

### GetName

`func (o *SugerTeamMember) GetName() string`

GetName returns the Name field if non-nil, zero value otherwise.

### GetNameOk

`func (o *SugerTeamMember) GetNameOk() (*string, bool)`

GetNameOk returns a tuple with the Name field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetName

`func (o *SugerTeamMember) SetName(v string)`

SetName sets Name field to given value.

### HasName

`func (o *SugerTeamMember) HasName() bool`

HasName returns a boolean if a field has been set.

### GetRole

`func (o *SugerTeamMember) GetRole() string`

GetRole returns the Role field if non-nil, zero value otherwise.

### GetRoleOk

`func (o *SugerTeamMember) GetRoleOk() (*string, bool)`

GetRoleOk returns a tuple with the Role field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRole

`func (o *SugerTeamMember) SetRole(v string)`

SetRole sets Role field to given value.

### HasRole

`func (o *SugerTeamMember) HasRole() bool`

HasRole returns a boolean if a field has been set.

### GetTitle

`func (o *SugerTeamMember) GetTitle() string`

GetTitle returns the Title field if non-nil, zero value otherwise.

### GetTitleOk

`func (o *SugerTeamMember) GetTitleOk() (*string, bool)`

GetTitleOk returns a tuple with the Title field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTitle

`func (o *SugerTeamMember) SetTitle(v string)`

SetTitle sets Title field to given value.

### HasTitle

`func (o *SugerTeamMember) HasTitle() bool`

HasTitle returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


