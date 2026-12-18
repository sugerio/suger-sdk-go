# GcpMarketplaceProductTermsSpec

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**EulaUri** | Pointer to **string** |  | [optional] 
**InlineEula** | Pointer to **map[string]interface{}** | The inline EULA, untyped, as GCP returns it. | [optional] 
**StandardEula** | Pointer to **map[string]interface{}** | The standard EULA, untyped, as GCP returns it. | [optional] 

## Methods

### NewGcpMarketplaceProductTermsSpec

`func NewGcpMarketplaceProductTermsSpec() *GcpMarketplaceProductTermsSpec`

NewGcpMarketplaceProductTermsSpec instantiates a new GcpMarketplaceProductTermsSpec object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewGcpMarketplaceProductTermsSpecWithDefaults

`func NewGcpMarketplaceProductTermsSpecWithDefaults() *GcpMarketplaceProductTermsSpec`

NewGcpMarketplaceProductTermsSpecWithDefaults instantiates a new GcpMarketplaceProductTermsSpec object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetEulaUri

`func (o *GcpMarketplaceProductTermsSpec) GetEulaUri() string`

GetEulaUri returns the EulaUri field if non-nil, zero value otherwise.

### GetEulaUriOk

`func (o *GcpMarketplaceProductTermsSpec) GetEulaUriOk() (*string, bool)`

GetEulaUriOk returns a tuple with the EulaUri field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetEulaUri

`func (o *GcpMarketplaceProductTermsSpec) SetEulaUri(v string)`

SetEulaUri sets EulaUri field to given value.

### HasEulaUri

`func (o *GcpMarketplaceProductTermsSpec) HasEulaUri() bool`

HasEulaUri returns a boolean if a field has been set.

### GetInlineEula

`func (o *GcpMarketplaceProductTermsSpec) GetInlineEula() map[string]interface{}`

GetInlineEula returns the InlineEula field if non-nil, zero value otherwise.

### GetInlineEulaOk

`func (o *GcpMarketplaceProductTermsSpec) GetInlineEulaOk() (*map[string]interface{}, bool)`

GetInlineEulaOk returns a tuple with the InlineEula field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetInlineEula

`func (o *GcpMarketplaceProductTermsSpec) SetInlineEula(v map[string]interface{})`

SetInlineEula sets InlineEula field to given value.

### HasInlineEula

`func (o *GcpMarketplaceProductTermsSpec) HasInlineEula() bool`

HasInlineEula returns a boolean if a field has been set.

### GetStandardEula

`func (o *GcpMarketplaceProductTermsSpec) GetStandardEula() map[string]interface{}`

GetStandardEula returns the StandardEula field if non-nil, zero value otherwise.

### GetStandardEulaOk

`func (o *GcpMarketplaceProductTermsSpec) GetStandardEulaOk() (*map[string]interface{}, bool)`

GetStandardEulaOk returns a tuple with the StandardEula field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetStandardEula

`func (o *GcpMarketplaceProductTermsSpec) SetStandardEula(v map[string]interface{})`

SetStandardEula sets StandardEula field to given value.

### HasStandardEula

`func (o *GcpMarketplaceProductTermsSpec) HasStandardEula() bool`

HasStandardEula returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


