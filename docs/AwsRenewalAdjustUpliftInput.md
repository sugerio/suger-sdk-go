# AwsRenewalAdjustUpliftInput

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**CommitUplifts** | Pointer to **map[string]string** | CommitUplifts maps contract rate card dimension keys to uplift percentages within the agreement&#39;s range. Commit and usage dimensions can share a key. Supply their uplifts separately. | [optional] 
**DimensionUplifts** | Pointer to **map[string]string** | DimensionUplifts maps metered usage dimension keys to uplift percentages within the agreement&#39;s range. Supplying either map selects per-dimension pricing and overrides UpliftPercentage. When both maps are empty, UpliftPercentage applies to every line. A renewal payment schedule requires a single uplift. | [optional] 
**Publish** | Pointer to **bool** | Publish releases the repriced renewal offer to the buyer and records the finalized timestamp. Publication is irreversible. The default, false, saves an editable draft without notifying the buyer. | [optional] 
**UpliftPercentage** | Pointer to **string** | UpliftPercentage is the seller&#39;s chosen FLAT uplift within the agreement&#39;s [Min,Max] range, e.g. \&quot;6.00\&quot; — applied uniformly across every pricing line. Used when DimensionUplifts is empty. | [optional] 

## Methods

### NewAwsRenewalAdjustUpliftInput

`func NewAwsRenewalAdjustUpliftInput() *AwsRenewalAdjustUpliftInput`

NewAwsRenewalAdjustUpliftInput instantiates a new AwsRenewalAdjustUpliftInput object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewAwsRenewalAdjustUpliftInputWithDefaults

`func NewAwsRenewalAdjustUpliftInputWithDefaults() *AwsRenewalAdjustUpliftInput`

NewAwsRenewalAdjustUpliftInputWithDefaults instantiates a new AwsRenewalAdjustUpliftInput object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetCommitUplifts

`func (o *AwsRenewalAdjustUpliftInput) GetCommitUplifts() map[string]string`

GetCommitUplifts returns the CommitUplifts field if non-nil, zero value otherwise.

### GetCommitUpliftsOk

`func (o *AwsRenewalAdjustUpliftInput) GetCommitUpliftsOk() (*map[string]string, bool)`

GetCommitUpliftsOk returns a tuple with the CommitUplifts field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCommitUplifts

`func (o *AwsRenewalAdjustUpliftInput) SetCommitUplifts(v map[string]string)`

SetCommitUplifts sets CommitUplifts field to given value.

### HasCommitUplifts

`func (o *AwsRenewalAdjustUpliftInput) HasCommitUplifts() bool`

HasCommitUplifts returns a boolean if a field has been set.

### GetDimensionUplifts

`func (o *AwsRenewalAdjustUpliftInput) GetDimensionUplifts() map[string]string`

GetDimensionUplifts returns the DimensionUplifts field if non-nil, zero value otherwise.

### GetDimensionUpliftsOk

`func (o *AwsRenewalAdjustUpliftInput) GetDimensionUpliftsOk() (*map[string]string, bool)`

GetDimensionUpliftsOk returns a tuple with the DimensionUplifts field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDimensionUplifts

`func (o *AwsRenewalAdjustUpliftInput) SetDimensionUplifts(v map[string]string)`

SetDimensionUplifts sets DimensionUplifts field to given value.

### HasDimensionUplifts

`func (o *AwsRenewalAdjustUpliftInput) HasDimensionUplifts() bool`

HasDimensionUplifts returns a boolean if a field has been set.

### GetPublish

`func (o *AwsRenewalAdjustUpliftInput) GetPublish() bool`

GetPublish returns the Publish field if non-nil, zero value otherwise.

### GetPublishOk

`func (o *AwsRenewalAdjustUpliftInput) GetPublishOk() (*bool, bool)`

GetPublishOk returns a tuple with the Publish field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPublish

`func (o *AwsRenewalAdjustUpliftInput) SetPublish(v bool)`

SetPublish sets Publish field to given value.

### HasPublish

`func (o *AwsRenewalAdjustUpliftInput) HasPublish() bool`

HasPublish returns a boolean if a field has been set.

### GetUpliftPercentage

`func (o *AwsRenewalAdjustUpliftInput) GetUpliftPercentage() string`

GetUpliftPercentage returns the UpliftPercentage field if non-nil, zero value otherwise.

### GetUpliftPercentageOk

`func (o *AwsRenewalAdjustUpliftInput) GetUpliftPercentageOk() (*string, bool)`

GetUpliftPercentageOk returns a tuple with the UpliftPercentage field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetUpliftPercentage

`func (o *AwsRenewalAdjustUpliftInput) SetUpliftPercentage(v string)`

SetUpliftPercentage sets UpliftPercentage field to given value.

### HasUpliftPercentage

`func (o *AwsRenewalAdjustUpliftInput) HasUpliftPercentage() bool`

HasUpliftPercentage returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


