# GithubComSugerioMarketplaceServicePkgIntegrationAceTypesOpportunityQuality

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Score** | Pointer to **int32** | Score is the deal quality (0-100) based on content completeness and sales methodology. Pointer because nil means \&quot;not yet scored\&quot; — distinct from a real 0. | [optional] 
**Trend** | Pointer to **string** | Trend indicates the direction the Score is moving over time. Values are extensible. Known Values: Improving | Declining | No Change | [optional] 

## Methods

### NewGithubComSugerioMarketplaceServicePkgIntegrationAceTypesOpportunityQuality

`func NewGithubComSugerioMarketplaceServicePkgIntegrationAceTypesOpportunityQuality() *GithubComSugerioMarketplaceServicePkgIntegrationAceTypesOpportunityQuality`

NewGithubComSugerioMarketplaceServicePkgIntegrationAceTypesOpportunityQuality instantiates a new GithubComSugerioMarketplaceServicePkgIntegrationAceTypesOpportunityQuality object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewGithubComSugerioMarketplaceServicePkgIntegrationAceTypesOpportunityQualityWithDefaults

`func NewGithubComSugerioMarketplaceServicePkgIntegrationAceTypesOpportunityQualityWithDefaults() *GithubComSugerioMarketplaceServicePkgIntegrationAceTypesOpportunityQuality`

NewGithubComSugerioMarketplaceServicePkgIntegrationAceTypesOpportunityQualityWithDefaults instantiates a new GithubComSugerioMarketplaceServicePkgIntegrationAceTypesOpportunityQuality object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetScore

`func (o *GithubComSugerioMarketplaceServicePkgIntegrationAceTypesOpportunityQuality) GetScore() int32`

GetScore returns the Score field if non-nil, zero value otherwise.

### GetScoreOk

`func (o *GithubComSugerioMarketplaceServicePkgIntegrationAceTypesOpportunityQuality) GetScoreOk() (*int32, bool)`

GetScoreOk returns a tuple with the Score field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetScore

`func (o *GithubComSugerioMarketplaceServicePkgIntegrationAceTypesOpportunityQuality) SetScore(v int32)`

SetScore sets Score field to given value.

### HasScore

`func (o *GithubComSugerioMarketplaceServicePkgIntegrationAceTypesOpportunityQuality) HasScore() bool`

HasScore returns a boolean if a field has been set.

### GetTrend

`func (o *GithubComSugerioMarketplaceServicePkgIntegrationAceTypesOpportunityQuality) GetTrend() string`

GetTrend returns the Trend field if non-nil, zero value otherwise.

### GetTrendOk

`func (o *GithubComSugerioMarketplaceServicePkgIntegrationAceTypesOpportunityQuality) GetTrendOk() (*string, bool)`

GetTrendOk returns a tuple with the Trend field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTrend

`func (o *GithubComSugerioMarketplaceServicePkgIntegrationAceTypesOpportunityQuality) SetTrend(v string)`

SetTrend sets Trend field to given value.

### HasTrend

`func (o *GithubComSugerioMarketplaceServicePkgIntegrationAceTypesOpportunityQuality) HasTrend() bool`

HasTrend returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


