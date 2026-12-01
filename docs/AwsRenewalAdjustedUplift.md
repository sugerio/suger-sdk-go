# AwsRenewalAdjustedUplift

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**AdjustedAt** | Pointer to **string** | When the adjustment was applied. | [optional] 
**AdjustedBy** | Pointer to [**LastModifiedBy**](LastModifiedBy.md) | Who applied it (audit; not shown in the UI). | [optional] 
**FinalizedAt** | Pointer to **string** | FinalizedAt is set once the renewal uplift can no longer change — either the seller published a draft (US8) or AWS emitted RenewalTermsFinalized. Nil means the uplift is still a draft. Lives on MetaInfo, survives buyer sync, and needs no DB migration (data-model Entity: FinalizedAt). | [optional] 
**Percentage** | Pointer to **string** | Deprecated: no longer written. The authoritative uplift is per-line on the repriced renewal offer (a scalar cannot represent per-dimension pricing; in per-dimension mode this only ever held the flat fallback/default, which was misleading). Kept for back-compat with already-stored records and to avoid an SDK regen; no code reads it. Remove in a dedicated schema change. | [optional] 

## Methods

### NewAwsRenewalAdjustedUplift

`func NewAwsRenewalAdjustedUplift() *AwsRenewalAdjustedUplift`

NewAwsRenewalAdjustedUplift instantiates a new AwsRenewalAdjustedUplift object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewAwsRenewalAdjustedUpliftWithDefaults

`func NewAwsRenewalAdjustedUpliftWithDefaults() *AwsRenewalAdjustedUplift`

NewAwsRenewalAdjustedUpliftWithDefaults instantiates a new AwsRenewalAdjustedUplift object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetAdjustedAt

`func (o *AwsRenewalAdjustedUplift) GetAdjustedAt() string`

GetAdjustedAt returns the AdjustedAt field if non-nil, zero value otherwise.

### GetAdjustedAtOk

`func (o *AwsRenewalAdjustedUplift) GetAdjustedAtOk() (*string, bool)`

GetAdjustedAtOk returns a tuple with the AdjustedAt field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAdjustedAt

`func (o *AwsRenewalAdjustedUplift) SetAdjustedAt(v string)`

SetAdjustedAt sets AdjustedAt field to given value.

### HasAdjustedAt

`func (o *AwsRenewalAdjustedUplift) HasAdjustedAt() bool`

HasAdjustedAt returns a boolean if a field has been set.

### GetAdjustedBy

`func (o *AwsRenewalAdjustedUplift) GetAdjustedBy() LastModifiedBy`

GetAdjustedBy returns the AdjustedBy field if non-nil, zero value otherwise.

### GetAdjustedByOk

`func (o *AwsRenewalAdjustedUplift) GetAdjustedByOk() (*LastModifiedBy, bool)`

GetAdjustedByOk returns a tuple with the AdjustedBy field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAdjustedBy

`func (o *AwsRenewalAdjustedUplift) SetAdjustedBy(v LastModifiedBy)`

SetAdjustedBy sets AdjustedBy field to given value.

### HasAdjustedBy

`func (o *AwsRenewalAdjustedUplift) HasAdjustedBy() bool`

HasAdjustedBy returns a boolean if a field has been set.

### GetFinalizedAt

`func (o *AwsRenewalAdjustedUplift) GetFinalizedAt() string`

GetFinalizedAt returns the FinalizedAt field if non-nil, zero value otherwise.

### GetFinalizedAtOk

`func (o *AwsRenewalAdjustedUplift) GetFinalizedAtOk() (*string, bool)`

GetFinalizedAtOk returns a tuple with the FinalizedAt field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetFinalizedAt

`func (o *AwsRenewalAdjustedUplift) SetFinalizedAt(v string)`

SetFinalizedAt sets FinalizedAt field to given value.

### HasFinalizedAt

`func (o *AwsRenewalAdjustedUplift) HasFinalizedAt() bool`

HasFinalizedAt returns a boolean if a field has been set.

### GetPercentage

`func (o *AwsRenewalAdjustedUplift) GetPercentage() string`

GetPercentage returns the Percentage field if non-nil, zero value otherwise.

### GetPercentageOk

`func (o *AwsRenewalAdjustedUplift) GetPercentageOk() (*string, bool)`

GetPercentageOk returns a tuple with the Percentage field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPercentage

`func (o *AwsRenewalAdjustedUplift) SetPercentage(v string)`

SetPercentage sets Percentage field to given value.

### HasPercentage

`func (o *AwsRenewalAdjustedUplift) HasPercentage() bool`

HasPercentage returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


