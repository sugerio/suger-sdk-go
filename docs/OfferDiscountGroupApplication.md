# OfferDiscountGroupApplication

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**AzurePlanExternalId** | Pointer to **string** | AzurePlanExternalID binds this rule to a single Azure plan (the plan&#39;s externalId). When set, the rule only claims dimensions whose plan-qualified key (&#x60;{planExternalId}.{meterId}&#x60;) starts with this id — this is what scopes a discount to one plan even when the same tag value exists on several plans. Empty means GLOBAL: the rule matches across all plans (the pre-feature behavior). AWS/GCP rules never set it (their dimension keys carry no plan prefix), and legacy data has it empty, so resolution of existing offers is unchanged. Azure-only; the frontend matcher reads the JSON name. | [optional] 
**DiscountPercentage** | Pointer to **float32** | DiscountPercentage is the group default applied to matched dimensions, 0-100. | [optional] 
**Filter** | Pointer to [**OfferDiscountGroupFilter**](OfferDiscountGroupFilter.md) | Filter is a snapshot of the group&#39;s filter — it survives later group edits/deletes. | [optional] 
**GroupId** | Pointer to **string** | GroupID references offer_discount_group.id; empty means an ad-hoc in-offer group. | [optional] 
**MatchedKeys** | Pointer to **[]string** | MatchedKeys are the resolved dimension keys, for audit/display only. | [optional] 
**Overrides** | Pointer to **map[string]float32** | Overrides is a per-dimension discount % keyed by dimension key. A dimension absent from this map uses DiscountPercentage. Stored as a percentage (not an absolute rate) so it survives list-price changes and unifies AWS/Azure/GCP. | [optional] 

## Methods

### NewOfferDiscountGroupApplication

`func NewOfferDiscountGroupApplication() *OfferDiscountGroupApplication`

NewOfferDiscountGroupApplication instantiates a new OfferDiscountGroupApplication object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewOfferDiscountGroupApplicationWithDefaults

`func NewOfferDiscountGroupApplicationWithDefaults() *OfferDiscountGroupApplication`

NewOfferDiscountGroupApplicationWithDefaults instantiates a new OfferDiscountGroupApplication object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetAzurePlanExternalId

`func (o *OfferDiscountGroupApplication) GetAzurePlanExternalId() string`

GetAzurePlanExternalId returns the AzurePlanExternalId field if non-nil, zero value otherwise.

### GetAzurePlanExternalIdOk

`func (o *OfferDiscountGroupApplication) GetAzurePlanExternalIdOk() (*string, bool)`

GetAzurePlanExternalIdOk returns a tuple with the AzurePlanExternalId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAzurePlanExternalId

`func (o *OfferDiscountGroupApplication) SetAzurePlanExternalId(v string)`

SetAzurePlanExternalId sets AzurePlanExternalId field to given value.

### HasAzurePlanExternalId

`func (o *OfferDiscountGroupApplication) HasAzurePlanExternalId() bool`

HasAzurePlanExternalId returns a boolean if a field has been set.

### GetDiscountPercentage

`func (o *OfferDiscountGroupApplication) GetDiscountPercentage() float32`

GetDiscountPercentage returns the DiscountPercentage field if non-nil, zero value otherwise.

### GetDiscountPercentageOk

`func (o *OfferDiscountGroupApplication) GetDiscountPercentageOk() (*float32, bool)`

GetDiscountPercentageOk returns a tuple with the DiscountPercentage field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDiscountPercentage

`func (o *OfferDiscountGroupApplication) SetDiscountPercentage(v float32)`

SetDiscountPercentage sets DiscountPercentage field to given value.

### HasDiscountPercentage

`func (o *OfferDiscountGroupApplication) HasDiscountPercentage() bool`

HasDiscountPercentage returns a boolean if a field has been set.

### GetFilter

`func (o *OfferDiscountGroupApplication) GetFilter() OfferDiscountGroupFilter`

GetFilter returns the Filter field if non-nil, zero value otherwise.

### GetFilterOk

`func (o *OfferDiscountGroupApplication) GetFilterOk() (*OfferDiscountGroupFilter, bool)`

GetFilterOk returns a tuple with the Filter field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetFilter

`func (o *OfferDiscountGroupApplication) SetFilter(v OfferDiscountGroupFilter)`

SetFilter sets Filter field to given value.

### HasFilter

`func (o *OfferDiscountGroupApplication) HasFilter() bool`

HasFilter returns a boolean if a field has been set.

### GetGroupId

`func (o *OfferDiscountGroupApplication) GetGroupId() string`

GetGroupId returns the GroupId field if non-nil, zero value otherwise.

### GetGroupIdOk

`func (o *OfferDiscountGroupApplication) GetGroupIdOk() (*string, bool)`

GetGroupIdOk returns a tuple with the GroupId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetGroupId

`func (o *OfferDiscountGroupApplication) SetGroupId(v string)`

SetGroupId sets GroupId field to given value.

### HasGroupId

`func (o *OfferDiscountGroupApplication) HasGroupId() bool`

HasGroupId returns a boolean if a field has been set.

### GetMatchedKeys

`func (o *OfferDiscountGroupApplication) GetMatchedKeys() []string`

GetMatchedKeys returns the MatchedKeys field if non-nil, zero value otherwise.

### GetMatchedKeysOk

`func (o *OfferDiscountGroupApplication) GetMatchedKeysOk() (*[]string, bool)`

GetMatchedKeysOk returns a tuple with the MatchedKeys field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMatchedKeys

`func (o *OfferDiscountGroupApplication) SetMatchedKeys(v []string)`

SetMatchedKeys sets MatchedKeys field to given value.

### HasMatchedKeys

`func (o *OfferDiscountGroupApplication) HasMatchedKeys() bool`

HasMatchedKeys returns a boolean if a field has been set.

### GetOverrides

`func (o *OfferDiscountGroupApplication) GetOverrides() map[string]float32`

GetOverrides returns the Overrides field if non-nil, zero value otherwise.

### GetOverridesOk

`func (o *OfferDiscountGroupApplication) GetOverridesOk() (*map[string]float32, bool)`

GetOverridesOk returns a tuple with the Overrides field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetOverrides

`func (o *OfferDiscountGroupApplication) SetOverrides(v map[string]float32)`

SetOverrides sets Overrides field to given value.

### HasOverrides

`func (o *OfferDiscountGroupApplication) HasOverrides() bool`

HasOverrides returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


