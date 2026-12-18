# ReferralFundingRecommendation

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**AvailableCards** | Pointer to [**[]FundingCardOption**](FundingCardOption.md) | AvailableCards lists the other funding cards this deal qualifies for, with the trigger id to request each. NOT executed: every card is its own call to the AWS agent, so they are offered rather than spent, exactly as the Console offers them for a click. | [optional] 
**AwsOpportunityId** | Pointer to **string** | AWSOpportunityID is the ACE opportunity the recommendation was requested against. | [optional] 
**Content** | Pointer to **[]string** | Content is the AWS agent&#39;s answer, one entry per block of prose. | [optional] 
**Ctas** | Pointer to [**[]AwsMcpRecommendationAction**](AwsMcpRecommendationAction.md) | CTAs are the actions the card offers, e.g. starting a POC funding request. | [optional] 
**FromCache** | Pointer to **bool** | FromCache reports whether AWS was asked again or the stored answer was reused. Answers are kept per organization, opportunity and USER for 48 hours, so another caller — a person in the Console, say — does not warm this for an agent. | [optional] 
**Pending** | Pointer to **bool** | Pending is true when AWS had not answered within the wait: the answer is still being generated, so call again in about a minute with the same triggerId — that call returns it, or the error if AWS failed. Content is empty. | [optional] 
**ReferralId** | Pointer to **string** | ReferralID is the Suger referral this was computed for. | [optional] 
**Title** | Pointer to **string** | Title is the heading of the deal&#39;s funding overview, as the Console shows it, whichever triggerId was run. Empty when the deal has no funding overview. | [optional] 
**TriggerId** | Pointer to **string** | TriggerID is the card that produced Content — the funding overview unless one was asked for. | [optional] 

## Methods

### NewReferralFundingRecommendation

`func NewReferralFundingRecommendation() *ReferralFundingRecommendation`

NewReferralFundingRecommendation instantiates a new ReferralFundingRecommendation object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewReferralFundingRecommendationWithDefaults

`func NewReferralFundingRecommendationWithDefaults() *ReferralFundingRecommendation`

NewReferralFundingRecommendationWithDefaults instantiates a new ReferralFundingRecommendation object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetAvailableCards

`func (o *ReferralFundingRecommendation) GetAvailableCards() []FundingCardOption`

GetAvailableCards returns the AvailableCards field if non-nil, zero value otherwise.

### GetAvailableCardsOk

`func (o *ReferralFundingRecommendation) GetAvailableCardsOk() (*[]FundingCardOption, bool)`

GetAvailableCardsOk returns a tuple with the AvailableCards field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAvailableCards

`func (o *ReferralFundingRecommendation) SetAvailableCards(v []FundingCardOption)`

SetAvailableCards sets AvailableCards field to given value.

### HasAvailableCards

`func (o *ReferralFundingRecommendation) HasAvailableCards() bool`

HasAvailableCards returns a boolean if a field has been set.

### GetAwsOpportunityId

`func (o *ReferralFundingRecommendation) GetAwsOpportunityId() string`

GetAwsOpportunityId returns the AwsOpportunityId field if non-nil, zero value otherwise.

### GetAwsOpportunityIdOk

`func (o *ReferralFundingRecommendation) GetAwsOpportunityIdOk() (*string, bool)`

GetAwsOpportunityIdOk returns a tuple with the AwsOpportunityId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAwsOpportunityId

`func (o *ReferralFundingRecommendation) SetAwsOpportunityId(v string)`

SetAwsOpportunityId sets AwsOpportunityId field to given value.

### HasAwsOpportunityId

`func (o *ReferralFundingRecommendation) HasAwsOpportunityId() bool`

HasAwsOpportunityId returns a boolean if a field has been set.

### GetContent

`func (o *ReferralFundingRecommendation) GetContent() []string`

GetContent returns the Content field if non-nil, zero value otherwise.

### GetContentOk

`func (o *ReferralFundingRecommendation) GetContentOk() (*[]string, bool)`

GetContentOk returns a tuple with the Content field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetContent

`func (o *ReferralFundingRecommendation) SetContent(v []string)`

SetContent sets Content field to given value.

### HasContent

`func (o *ReferralFundingRecommendation) HasContent() bool`

HasContent returns a boolean if a field has been set.

### GetCtas

`func (o *ReferralFundingRecommendation) GetCtas() []AwsMcpRecommendationAction`

GetCtas returns the Ctas field if non-nil, zero value otherwise.

### GetCtasOk

`func (o *ReferralFundingRecommendation) GetCtasOk() (*[]AwsMcpRecommendationAction, bool)`

GetCtasOk returns a tuple with the Ctas field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCtas

`func (o *ReferralFundingRecommendation) SetCtas(v []AwsMcpRecommendationAction)`

SetCtas sets Ctas field to given value.

### HasCtas

`func (o *ReferralFundingRecommendation) HasCtas() bool`

HasCtas returns a boolean if a field has been set.

### GetFromCache

`func (o *ReferralFundingRecommendation) GetFromCache() bool`

GetFromCache returns the FromCache field if non-nil, zero value otherwise.

### GetFromCacheOk

`func (o *ReferralFundingRecommendation) GetFromCacheOk() (*bool, bool)`

GetFromCacheOk returns a tuple with the FromCache field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetFromCache

`func (o *ReferralFundingRecommendation) SetFromCache(v bool)`

SetFromCache sets FromCache field to given value.

### HasFromCache

`func (o *ReferralFundingRecommendation) HasFromCache() bool`

HasFromCache returns a boolean if a field has been set.

### GetPending

`func (o *ReferralFundingRecommendation) GetPending() bool`

GetPending returns the Pending field if non-nil, zero value otherwise.

### GetPendingOk

`func (o *ReferralFundingRecommendation) GetPendingOk() (*bool, bool)`

GetPendingOk returns a tuple with the Pending field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPending

`func (o *ReferralFundingRecommendation) SetPending(v bool)`

SetPending sets Pending field to given value.

### HasPending

`func (o *ReferralFundingRecommendation) HasPending() bool`

HasPending returns a boolean if a field has been set.

### GetReferralId

`func (o *ReferralFundingRecommendation) GetReferralId() string`

GetReferralId returns the ReferralId field if non-nil, zero value otherwise.

### GetReferralIdOk

`func (o *ReferralFundingRecommendation) GetReferralIdOk() (*string, bool)`

GetReferralIdOk returns a tuple with the ReferralId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetReferralId

`func (o *ReferralFundingRecommendation) SetReferralId(v string)`

SetReferralId sets ReferralId field to given value.

### HasReferralId

`func (o *ReferralFundingRecommendation) HasReferralId() bool`

HasReferralId returns a boolean if a field has been set.

### GetTitle

`func (o *ReferralFundingRecommendation) GetTitle() string`

GetTitle returns the Title field if non-nil, zero value otherwise.

### GetTitleOk

`func (o *ReferralFundingRecommendation) GetTitleOk() (*string, bool)`

GetTitleOk returns a tuple with the Title field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTitle

`func (o *ReferralFundingRecommendation) SetTitle(v string)`

SetTitle sets Title field to given value.

### HasTitle

`func (o *ReferralFundingRecommendation) HasTitle() bool`

HasTitle returns a boolean if a field has been set.

### GetTriggerId

`func (o *ReferralFundingRecommendation) GetTriggerId() string`

GetTriggerId returns the TriggerId field if non-nil, zero value otherwise.

### GetTriggerIdOk

`func (o *ReferralFundingRecommendation) GetTriggerIdOk() (*string, bool)`

GetTriggerIdOk returns a tuple with the TriggerId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTriggerId

`func (o *ReferralFundingRecommendation) SetTriggerId(v string)`

SetTriggerId sets TriggerId field to given value.

### HasTriggerId

`func (o *ReferralFundingRecommendation) HasTriggerId() bool`

HasTriggerId returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


