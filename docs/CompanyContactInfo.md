# CompanyContactInfo

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**ApolloId** | Pointer to **string** | ApolloID is the Apollo.io person ID for re-enrichment. | [optional] 
**IsPrimary** | Pointer to **bool** | IsPrimary indicates this is the highest-seniority partnership contact. | [optional] 
**Seniority** | Pointer to **string** | Seniority is the contact&#39;s seniority level inferred from job title (e.g., \&quot;vp\&quot;, \&quot;director\&quot;, \&quot;manager\&quot;, \&quot;ic\&quot;). | [optional] 
**State** | Pointer to **string** | State is the person&#39;s state or province, as the provider spells it (e.g. \&quot;Texas\&quot;). It sits beside the City and Country columns so a city name shared by two states (Arlington TX / Arlington VA) can be told apart. | [optional] 
**WorkExperiences** | Pointer to [**[]WorkExperience**](WorkExperience.md) |  | [optional] 

## Methods

### NewCompanyContactInfo

`func NewCompanyContactInfo() *CompanyContactInfo`

NewCompanyContactInfo instantiates a new CompanyContactInfo object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewCompanyContactInfoWithDefaults

`func NewCompanyContactInfoWithDefaults() *CompanyContactInfo`

NewCompanyContactInfoWithDefaults instantiates a new CompanyContactInfo object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetApolloId

`func (o *CompanyContactInfo) GetApolloId() string`

GetApolloId returns the ApolloId field if non-nil, zero value otherwise.

### GetApolloIdOk

`func (o *CompanyContactInfo) GetApolloIdOk() (*string, bool)`

GetApolloIdOk returns a tuple with the ApolloId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetApolloId

`func (o *CompanyContactInfo) SetApolloId(v string)`

SetApolloId sets ApolloId field to given value.

### HasApolloId

`func (o *CompanyContactInfo) HasApolloId() bool`

HasApolloId returns a boolean if a field has been set.

### GetIsPrimary

`func (o *CompanyContactInfo) GetIsPrimary() bool`

GetIsPrimary returns the IsPrimary field if non-nil, zero value otherwise.

### GetIsPrimaryOk

`func (o *CompanyContactInfo) GetIsPrimaryOk() (*bool, bool)`

GetIsPrimaryOk returns a tuple with the IsPrimary field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetIsPrimary

`func (o *CompanyContactInfo) SetIsPrimary(v bool)`

SetIsPrimary sets IsPrimary field to given value.

### HasIsPrimary

`func (o *CompanyContactInfo) HasIsPrimary() bool`

HasIsPrimary returns a boolean if a field has been set.

### GetSeniority

`func (o *CompanyContactInfo) GetSeniority() string`

GetSeniority returns the Seniority field if non-nil, zero value otherwise.

### GetSeniorityOk

`func (o *CompanyContactInfo) GetSeniorityOk() (*string, bool)`

GetSeniorityOk returns a tuple with the Seniority field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSeniority

`func (o *CompanyContactInfo) SetSeniority(v string)`

SetSeniority sets Seniority field to given value.

### HasSeniority

`func (o *CompanyContactInfo) HasSeniority() bool`

HasSeniority returns a boolean if a field has been set.

### GetState

`func (o *CompanyContactInfo) GetState() string`

GetState returns the State field if non-nil, zero value otherwise.

### GetStateOk

`func (o *CompanyContactInfo) GetStateOk() (*string, bool)`

GetStateOk returns a tuple with the State field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetState

`func (o *CompanyContactInfo) SetState(v string)`

SetState sets State field to given value.

### HasState

`func (o *CompanyContactInfo) HasState() bool`

HasState returns a boolean if a field has been set.

### GetWorkExperiences

`func (o *CompanyContactInfo) GetWorkExperiences() []WorkExperience`

GetWorkExperiences returns the WorkExperiences field if non-nil, zero value otherwise.

### GetWorkExperiencesOk

`func (o *CompanyContactInfo) GetWorkExperiencesOk() (*[]WorkExperience, bool)`

GetWorkExperiencesOk returns a tuple with the WorkExperiences field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetWorkExperiences

`func (o *CompanyContactInfo) SetWorkExperiences(v []WorkExperience)`

SetWorkExperiences sets WorkExperiences field to given value.

### HasWorkExperiences

`func (o *CompanyContactInfo) HasWorkExperiences() bool`

HasWorkExperiences returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


