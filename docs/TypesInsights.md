# TypesInsights

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**EngagementScore** | Pointer to **string** | EngagementScore represents a score assigned by AWS to indicate the level of engagement and potential success for the opportunity. This score helps partners prioritize their efforts. Type: String Valid Values: High | Medium | Low Required: No | [optional] 
**NextBestActions** | Pointer to **string** | NextBestActions provides recommendations from AWS on the next best actions to take in order to move the opportunity forward and increase the likelihood of success. Type: String Required: No | [optional] 
**OpportunityQuality** | Pointer to [**GithubComSugerioMarketplaceServicePkgIntegrationAceTypesOpportunityQuality**](GithubComSugerioMarketplaceServicePkgIntegrationAceTypesOpportunityQuality.md) | OpportunityQuality conveys an analytical assessment of how well the opportunity is positioned for co-sell success. Populated asynchronously by AWS&#39;s scoring system; nil until scored. | [optional] 
**Recommendations** | Pointer to [**[]GithubComSugerioMarketplaceServicePkgIntegrationAceTypesRecommendation**](GithubComSugerioMarketplaceServicePkgIntegrationAceTypesRecommendation.md) | Recommendations is the list of AI-generated suggestions to improve opportunity quality. Each entry identifies its source (Type), provides human-readable guidance (Details), and optionally includes metadata (Attributes). The list grows over time as new Type values are added. | [optional] 

## Methods

### NewTypesInsights

`func NewTypesInsights() *TypesInsights`

NewTypesInsights instantiates a new TypesInsights object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewTypesInsightsWithDefaults

`func NewTypesInsightsWithDefaults() *TypesInsights`

NewTypesInsightsWithDefaults instantiates a new TypesInsights object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetEngagementScore

`func (o *TypesInsights) GetEngagementScore() string`

GetEngagementScore returns the EngagementScore field if non-nil, zero value otherwise.

### GetEngagementScoreOk

`func (o *TypesInsights) GetEngagementScoreOk() (*string, bool)`

GetEngagementScoreOk returns a tuple with the EngagementScore field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetEngagementScore

`func (o *TypesInsights) SetEngagementScore(v string)`

SetEngagementScore sets EngagementScore field to given value.

### HasEngagementScore

`func (o *TypesInsights) HasEngagementScore() bool`

HasEngagementScore returns a boolean if a field has been set.

### GetNextBestActions

`func (o *TypesInsights) GetNextBestActions() string`

GetNextBestActions returns the NextBestActions field if non-nil, zero value otherwise.

### GetNextBestActionsOk

`func (o *TypesInsights) GetNextBestActionsOk() (*string, bool)`

GetNextBestActionsOk returns a tuple with the NextBestActions field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetNextBestActions

`func (o *TypesInsights) SetNextBestActions(v string)`

SetNextBestActions sets NextBestActions field to given value.

### HasNextBestActions

`func (o *TypesInsights) HasNextBestActions() bool`

HasNextBestActions returns a boolean if a field has been set.

### GetOpportunityQuality

`func (o *TypesInsights) GetOpportunityQuality() GithubComSugerioMarketplaceServicePkgIntegrationAceTypesOpportunityQuality`

GetOpportunityQuality returns the OpportunityQuality field if non-nil, zero value otherwise.

### GetOpportunityQualityOk

`func (o *TypesInsights) GetOpportunityQualityOk() (*GithubComSugerioMarketplaceServicePkgIntegrationAceTypesOpportunityQuality, bool)`

GetOpportunityQualityOk returns a tuple with the OpportunityQuality field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetOpportunityQuality

`func (o *TypesInsights) SetOpportunityQuality(v GithubComSugerioMarketplaceServicePkgIntegrationAceTypesOpportunityQuality)`

SetOpportunityQuality sets OpportunityQuality field to given value.

### HasOpportunityQuality

`func (o *TypesInsights) HasOpportunityQuality() bool`

HasOpportunityQuality returns a boolean if a field has been set.

### GetRecommendations

`func (o *TypesInsights) GetRecommendations() []GithubComSugerioMarketplaceServicePkgIntegrationAceTypesRecommendation`

GetRecommendations returns the Recommendations field if non-nil, zero value otherwise.

### GetRecommendationsOk

`func (o *TypesInsights) GetRecommendationsOk() (*[]GithubComSugerioMarketplaceServicePkgIntegrationAceTypesRecommendation, bool)`

GetRecommendationsOk returns a tuple with the Recommendations field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRecommendations

`func (o *TypesInsights) SetRecommendations(v []GithubComSugerioMarketplaceServicePkgIntegrationAceTypesRecommendation)`

SetRecommendations sets Recommendations field to given value.

### HasRecommendations

`func (o *TypesInsights) HasRecommendations() bool`

HasRecommendations returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


