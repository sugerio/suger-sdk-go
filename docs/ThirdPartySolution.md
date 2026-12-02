# ThirdPartySolution

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Identifiers** | Pointer to [**[]MicrosoftSolutionIdentifier**](MicrosoftSolutionIdentifier.md) |  | [optional] 
**Incentives** | Pointer to **[]map[string]interface{}** |  | [optional] 
**MpnId** | Pointer to **string** |  | [optional] 
**Name** | Pointer to **string** |  | [optional] 
**PriceListName** | Pointer to **string** |  | [optional] 
**PublisherName** | Pointer to **string** |  | [optional] 
**ReferralOrganizationId** | Pointer to **string** |  | [optional] 
**Type** | Pointer to **string** |  | [optional] 

## Methods

### NewThirdPartySolution

`func NewThirdPartySolution() *ThirdPartySolution`

NewThirdPartySolution instantiates a new ThirdPartySolution object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewThirdPartySolutionWithDefaults

`func NewThirdPartySolutionWithDefaults() *ThirdPartySolution`

NewThirdPartySolutionWithDefaults instantiates a new ThirdPartySolution object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetIdentifiers

`func (o *ThirdPartySolution) GetIdentifiers() []MicrosoftSolutionIdentifier`

GetIdentifiers returns the Identifiers field if non-nil, zero value otherwise.

### GetIdentifiersOk

`func (o *ThirdPartySolution) GetIdentifiersOk() (*[]MicrosoftSolutionIdentifier, bool)`

GetIdentifiersOk returns a tuple with the Identifiers field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetIdentifiers

`func (o *ThirdPartySolution) SetIdentifiers(v []MicrosoftSolutionIdentifier)`

SetIdentifiers sets Identifiers field to given value.

### HasIdentifiers

`func (o *ThirdPartySolution) HasIdentifiers() bool`

HasIdentifiers returns a boolean if a field has been set.

### GetIncentives

`func (o *ThirdPartySolution) GetIncentives() []map[string]interface{}`

GetIncentives returns the Incentives field if non-nil, zero value otherwise.

### GetIncentivesOk

`func (o *ThirdPartySolution) GetIncentivesOk() (*[]map[string]interface{}, bool)`

GetIncentivesOk returns a tuple with the Incentives field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetIncentives

`func (o *ThirdPartySolution) SetIncentives(v []map[string]interface{})`

SetIncentives sets Incentives field to given value.

### HasIncentives

`func (o *ThirdPartySolution) HasIncentives() bool`

HasIncentives returns a boolean if a field has been set.

### GetMpnId

`func (o *ThirdPartySolution) GetMpnId() string`

GetMpnId returns the MpnId field if non-nil, zero value otherwise.

### GetMpnIdOk

`func (o *ThirdPartySolution) GetMpnIdOk() (*string, bool)`

GetMpnIdOk returns a tuple with the MpnId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMpnId

`func (o *ThirdPartySolution) SetMpnId(v string)`

SetMpnId sets MpnId field to given value.

### HasMpnId

`func (o *ThirdPartySolution) HasMpnId() bool`

HasMpnId returns a boolean if a field has been set.

### GetName

`func (o *ThirdPartySolution) GetName() string`

GetName returns the Name field if non-nil, zero value otherwise.

### GetNameOk

`func (o *ThirdPartySolution) GetNameOk() (*string, bool)`

GetNameOk returns a tuple with the Name field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetName

`func (o *ThirdPartySolution) SetName(v string)`

SetName sets Name field to given value.

### HasName

`func (o *ThirdPartySolution) HasName() bool`

HasName returns a boolean if a field has been set.

### GetPriceListName

`func (o *ThirdPartySolution) GetPriceListName() string`

GetPriceListName returns the PriceListName field if non-nil, zero value otherwise.

### GetPriceListNameOk

`func (o *ThirdPartySolution) GetPriceListNameOk() (*string, bool)`

GetPriceListNameOk returns a tuple with the PriceListName field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPriceListName

`func (o *ThirdPartySolution) SetPriceListName(v string)`

SetPriceListName sets PriceListName field to given value.

### HasPriceListName

`func (o *ThirdPartySolution) HasPriceListName() bool`

HasPriceListName returns a boolean if a field has been set.

### GetPublisherName

`func (o *ThirdPartySolution) GetPublisherName() string`

GetPublisherName returns the PublisherName field if non-nil, zero value otherwise.

### GetPublisherNameOk

`func (o *ThirdPartySolution) GetPublisherNameOk() (*string, bool)`

GetPublisherNameOk returns a tuple with the PublisherName field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPublisherName

`func (o *ThirdPartySolution) SetPublisherName(v string)`

SetPublisherName sets PublisherName field to given value.

### HasPublisherName

`func (o *ThirdPartySolution) HasPublisherName() bool`

HasPublisherName returns a boolean if a field has been set.

### GetReferralOrganizationId

`func (o *ThirdPartySolution) GetReferralOrganizationId() string`

GetReferralOrganizationId returns the ReferralOrganizationId field if non-nil, zero value otherwise.

### GetReferralOrganizationIdOk

`func (o *ThirdPartySolution) GetReferralOrganizationIdOk() (*string, bool)`

GetReferralOrganizationIdOk returns a tuple with the ReferralOrganizationId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetReferralOrganizationId

`func (o *ThirdPartySolution) SetReferralOrganizationId(v string)`

SetReferralOrganizationId sets ReferralOrganizationId field to given value.

### HasReferralOrganizationId

`func (o *ThirdPartySolution) HasReferralOrganizationId() bool`

HasReferralOrganizationId returns a boolean if a field has been set.

### GetType

`func (o *ThirdPartySolution) GetType() string`

GetType returns the Type field if non-nil, zero value otherwise.

### GetTypeOk

`func (o *ThirdPartySolution) GetTypeOk() (*string, bool)`

GetTypeOk returns a tuple with the Type field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetType

`func (o *ThirdPartySolution) SetType(v string)`

SetType sets Type field to given value.

### HasType

`func (o *ThirdPartySolution) HasType() bool`

HasType returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


