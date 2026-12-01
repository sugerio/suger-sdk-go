# AIConfig

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**AllowSugerFallback** | Pointer to **bool** | AllowSugerFallback is the credential axis, orthogonal to AllowedIntegrations. nil/true (the default) means Suger&#39;s platform key may serve an allowed integration the org has no BYOK for. false means BYOK-only: an allowed integration with no reachable BYOK fails closed. Pointer to distinguish \&quot;unset\&quot; (nil) from \&quot;explicitly false\&quot;; both nil and true mean baseline. Readers must go through AllowsSugerFallback() to honour the nil-means-baseline contract safely. | [optional] 
**AllowedIntegrations** | Pointer to [**[]AllowedAIIntegration**](AllowedAIIntegration.md) | AllowedIntegrations is the ordered allow-list of AI integrations (canonical partner+service pairs) the org&#39;s AI features may use. Empty/nil &#x3D; no restriction (baseline: Suger platform keys + any BYOK). Non-empty &#x3D; AI features may use ONLY these integrations; a resolved connector whose (partner, service) is not on the list fails closed at runtime, regardless of credential source.  ORDER IS PREFERENCE: index 0 is the org-wide default (picker-less features + initial chat selection); later entries are fallbacks in order. Keying on (partner, service) — not a bare provider name — is required because several AI providers share a partner and differ only by service: gemini&#x3D;(GOOGLE,GEMINI), codex&#x3D;(OPENAI,CODEX), claude-code&#x3D;(ANTHROPIC,CLAUDE). | [optional] 

## Methods

### NewAIConfig

`func NewAIConfig() *AIConfig`

NewAIConfig instantiates a new AIConfig object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewAIConfigWithDefaults

`func NewAIConfigWithDefaults() *AIConfig`

NewAIConfigWithDefaults instantiates a new AIConfig object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetAllowSugerFallback

`func (o *AIConfig) GetAllowSugerFallback() bool`

GetAllowSugerFallback returns the AllowSugerFallback field if non-nil, zero value otherwise.

### GetAllowSugerFallbackOk

`func (o *AIConfig) GetAllowSugerFallbackOk() (*bool, bool)`

GetAllowSugerFallbackOk returns a tuple with the AllowSugerFallback field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAllowSugerFallback

`func (o *AIConfig) SetAllowSugerFallback(v bool)`

SetAllowSugerFallback sets AllowSugerFallback field to given value.

### HasAllowSugerFallback

`func (o *AIConfig) HasAllowSugerFallback() bool`

HasAllowSugerFallback returns a boolean if a field has been set.

### GetAllowedIntegrations

`func (o *AIConfig) GetAllowedIntegrations() []AllowedAIIntegration`

GetAllowedIntegrations returns the AllowedIntegrations field if non-nil, zero value otherwise.

### GetAllowedIntegrationsOk

`func (o *AIConfig) GetAllowedIntegrationsOk() (*[]AllowedAIIntegration, bool)`

GetAllowedIntegrationsOk returns a tuple with the AllowedIntegrations field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAllowedIntegrations

`func (o *AIConfig) SetAllowedIntegrations(v []AllowedAIIntegration)`

SetAllowedIntegrations sets AllowedIntegrations field to given value.

### HasAllowedIntegrations

`func (o *AIConfig) HasAllowedIntegrations() bool`

HasAllowedIntegrations returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


