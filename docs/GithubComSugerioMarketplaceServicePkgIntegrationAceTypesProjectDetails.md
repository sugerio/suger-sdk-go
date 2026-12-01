# GithubComSugerioMarketplaceServicePkgIntegrationAceTypesProjectDetails

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**BusinessProblem** | Pointer to **string** | Describes the business problem that the project aims to solve. This information is crucial for understanding the project’s goals and objectives. Type: String Length Constraints: Minimum length of 20. Maximum length of 255. Required: Yes | [optional] 
**ExpectedCustomerSpend** | Pointer to [**[]GithubComSugerioMarketplaceServicePkgIntegrationAceTypesExpectedCustomerSpend**](GithubComSugerioMarketplaceServicePkgIntegrationAceTypesExpectedCustomerSpend.md) | Contains revenue estimates for the partner related to the project. This field provides an idea of the financial potential of the opportunity for the partner. Type: Array of ExpectedCustomerSpend objects Required: No | [optional] 
**TargetCompletionDate** | Pointer to **string** | Specifies the estimated date of project completion. This field helps track the project timeline and manage expectations. Type: String Pattern: ^[1-9][0-9]{3}-(0[1-9]|1[012])-(0[1-9]|[12][0-9]|3[01])$ Required: Yes | [optional] 
**Title** | Pointer to **string** | Specifies the title of the project. This title helps partners quickly identify and understand the focus of the project. Type: String Length Constraints: Minimum length of 0. Maximum length of 80. Required: Yes | [optional] 

## Methods

### NewGithubComSugerioMarketplaceServicePkgIntegrationAceTypesProjectDetails

`func NewGithubComSugerioMarketplaceServicePkgIntegrationAceTypesProjectDetails() *GithubComSugerioMarketplaceServicePkgIntegrationAceTypesProjectDetails`

NewGithubComSugerioMarketplaceServicePkgIntegrationAceTypesProjectDetails instantiates a new GithubComSugerioMarketplaceServicePkgIntegrationAceTypesProjectDetails object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewGithubComSugerioMarketplaceServicePkgIntegrationAceTypesProjectDetailsWithDefaults

`func NewGithubComSugerioMarketplaceServicePkgIntegrationAceTypesProjectDetailsWithDefaults() *GithubComSugerioMarketplaceServicePkgIntegrationAceTypesProjectDetails`

NewGithubComSugerioMarketplaceServicePkgIntegrationAceTypesProjectDetailsWithDefaults instantiates a new GithubComSugerioMarketplaceServicePkgIntegrationAceTypesProjectDetails object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetBusinessProblem

`func (o *GithubComSugerioMarketplaceServicePkgIntegrationAceTypesProjectDetails) GetBusinessProblem() string`

GetBusinessProblem returns the BusinessProblem field if non-nil, zero value otherwise.

### GetBusinessProblemOk

`func (o *GithubComSugerioMarketplaceServicePkgIntegrationAceTypesProjectDetails) GetBusinessProblemOk() (*string, bool)`

GetBusinessProblemOk returns a tuple with the BusinessProblem field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetBusinessProblem

`func (o *GithubComSugerioMarketplaceServicePkgIntegrationAceTypesProjectDetails) SetBusinessProblem(v string)`

SetBusinessProblem sets BusinessProblem field to given value.

### HasBusinessProblem

`func (o *GithubComSugerioMarketplaceServicePkgIntegrationAceTypesProjectDetails) HasBusinessProblem() bool`

HasBusinessProblem returns a boolean if a field has been set.

### GetExpectedCustomerSpend

`func (o *GithubComSugerioMarketplaceServicePkgIntegrationAceTypesProjectDetails) GetExpectedCustomerSpend() []GithubComSugerioMarketplaceServicePkgIntegrationAceTypesExpectedCustomerSpend`

GetExpectedCustomerSpend returns the ExpectedCustomerSpend field if non-nil, zero value otherwise.

### GetExpectedCustomerSpendOk

`func (o *GithubComSugerioMarketplaceServicePkgIntegrationAceTypesProjectDetails) GetExpectedCustomerSpendOk() (*[]GithubComSugerioMarketplaceServicePkgIntegrationAceTypesExpectedCustomerSpend, bool)`

GetExpectedCustomerSpendOk returns a tuple with the ExpectedCustomerSpend field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetExpectedCustomerSpend

`func (o *GithubComSugerioMarketplaceServicePkgIntegrationAceTypesProjectDetails) SetExpectedCustomerSpend(v []GithubComSugerioMarketplaceServicePkgIntegrationAceTypesExpectedCustomerSpend)`

SetExpectedCustomerSpend sets ExpectedCustomerSpend field to given value.

### HasExpectedCustomerSpend

`func (o *GithubComSugerioMarketplaceServicePkgIntegrationAceTypesProjectDetails) HasExpectedCustomerSpend() bool`

HasExpectedCustomerSpend returns a boolean if a field has been set.

### GetTargetCompletionDate

`func (o *GithubComSugerioMarketplaceServicePkgIntegrationAceTypesProjectDetails) GetTargetCompletionDate() string`

GetTargetCompletionDate returns the TargetCompletionDate field if non-nil, zero value otherwise.

### GetTargetCompletionDateOk

`func (o *GithubComSugerioMarketplaceServicePkgIntegrationAceTypesProjectDetails) GetTargetCompletionDateOk() (*string, bool)`

GetTargetCompletionDateOk returns a tuple with the TargetCompletionDate field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTargetCompletionDate

`func (o *GithubComSugerioMarketplaceServicePkgIntegrationAceTypesProjectDetails) SetTargetCompletionDate(v string)`

SetTargetCompletionDate sets TargetCompletionDate field to given value.

### HasTargetCompletionDate

`func (o *GithubComSugerioMarketplaceServicePkgIntegrationAceTypesProjectDetails) HasTargetCompletionDate() bool`

HasTargetCompletionDate returns a boolean if a field has been set.

### GetTitle

`func (o *GithubComSugerioMarketplaceServicePkgIntegrationAceTypesProjectDetails) GetTitle() string`

GetTitle returns the Title field if non-nil, zero value otherwise.

### GetTitleOk

`func (o *GithubComSugerioMarketplaceServicePkgIntegrationAceTypesProjectDetails) GetTitleOk() (*string, bool)`

GetTitleOk returns a tuple with the Title field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTitle

`func (o *GithubComSugerioMarketplaceServicePkgIntegrationAceTypesProjectDetails) SetTitle(v string)`

SetTitle sets Title field to given value.

### HasTitle

`func (o *GithubComSugerioMarketplaceServicePkgIntegrationAceTypesProjectDetails) HasTitle() bool`

HasTitle returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


