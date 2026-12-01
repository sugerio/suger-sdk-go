# AwsRenewalPriceIncrease

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**FixedPercentage** | Pointer to **string** | when Type&#x3D;&#x3D;\&quot;FixedPercentage\&quot;, e.g. \&quot;5.00\&quot; | [optional] 
**PercentageRange** | Pointer to [**AwsPercentageRange**](AwsPercentageRange.md) | when Type&#x3D;&#x3D;\&quot;PercentageRange\&quot; | [optional] 
**Type** | Pointer to **string** | \&quot;NoIncrease\&quot; | \&quot;FixedPercentage\&quot; | \&quot;PercentageRange\&quot; | [optional] 

## Methods

### NewAwsRenewalPriceIncrease

`func NewAwsRenewalPriceIncrease() *AwsRenewalPriceIncrease`

NewAwsRenewalPriceIncrease instantiates a new AwsRenewalPriceIncrease object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewAwsRenewalPriceIncreaseWithDefaults

`func NewAwsRenewalPriceIncreaseWithDefaults() *AwsRenewalPriceIncrease`

NewAwsRenewalPriceIncreaseWithDefaults instantiates a new AwsRenewalPriceIncrease object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetFixedPercentage

`func (o *AwsRenewalPriceIncrease) GetFixedPercentage() string`

GetFixedPercentage returns the FixedPercentage field if non-nil, zero value otherwise.

### GetFixedPercentageOk

`func (o *AwsRenewalPriceIncrease) GetFixedPercentageOk() (*string, bool)`

GetFixedPercentageOk returns a tuple with the FixedPercentage field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetFixedPercentage

`func (o *AwsRenewalPriceIncrease) SetFixedPercentage(v string)`

SetFixedPercentage sets FixedPercentage field to given value.

### HasFixedPercentage

`func (o *AwsRenewalPriceIncrease) HasFixedPercentage() bool`

HasFixedPercentage returns a boolean if a field has been set.

### GetPercentageRange

`func (o *AwsRenewalPriceIncrease) GetPercentageRange() AwsPercentageRange`

GetPercentageRange returns the PercentageRange field if non-nil, zero value otherwise.

### GetPercentageRangeOk

`func (o *AwsRenewalPriceIncrease) GetPercentageRangeOk() (*AwsPercentageRange, bool)`

GetPercentageRangeOk returns a tuple with the PercentageRange field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPercentageRange

`func (o *AwsRenewalPriceIncrease) SetPercentageRange(v AwsPercentageRange)`

SetPercentageRange sets PercentageRange field to given value.

### HasPercentageRange

`func (o *AwsRenewalPriceIncrease) HasPercentageRange() bool`

HasPercentageRange returns a boolean if a field has been set.

### GetType

`func (o *AwsRenewalPriceIncrease) GetType() string`

GetType returns the Type field if non-nil, zero value otherwise.

### GetTypeOk

`func (o *AwsRenewalPriceIncrease) GetTypeOk() (*string, bool)`

GetTypeOk returns a tuple with the Type field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetType

`func (o *AwsRenewalPriceIncrease) SetType(v string)`

SetType sets Type field to given value.

### HasType

`func (o *AwsRenewalPriceIncrease) HasType() bool`

HasType returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


