# GcpOfferSkuDiscount

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Discount** | Pointer to **float32** | Discount is the discount percentage for this metric (0-100). Example: 15 means 15% discount. | [optional] 
**MetricId** | Pointer to **string** | MetricID is the usage metric identifier from the plan&#39;s usageFees. This must match a MetricID from the selected plan&#39;s PriceInfo.UsageFees. used for offer creation. Example: \&quot;offer_count\&quot;, \&quot;cosell_count\&quot;, \&quot;listing_count\&quot; | [optional] 
**SkuId** | Pointer to **string** | SkuID comes from GCP marketplace,  Example:  \&quot;6433-8887-7596\&quot;, used for display only. | [optional] 

## Methods

### NewGcpOfferSkuDiscount

`func NewGcpOfferSkuDiscount() *GcpOfferSkuDiscount`

NewGcpOfferSkuDiscount instantiates a new GcpOfferSkuDiscount object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewGcpOfferSkuDiscountWithDefaults

`func NewGcpOfferSkuDiscountWithDefaults() *GcpOfferSkuDiscount`

NewGcpOfferSkuDiscountWithDefaults instantiates a new GcpOfferSkuDiscount object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetDiscount

`func (o *GcpOfferSkuDiscount) GetDiscount() float32`

GetDiscount returns the Discount field if non-nil, zero value otherwise.

### GetDiscountOk

`func (o *GcpOfferSkuDiscount) GetDiscountOk() (*float32, bool)`

GetDiscountOk returns a tuple with the Discount field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDiscount

`func (o *GcpOfferSkuDiscount) SetDiscount(v float32)`

SetDiscount sets Discount field to given value.

### HasDiscount

`func (o *GcpOfferSkuDiscount) HasDiscount() bool`

HasDiscount returns a boolean if a field has been set.

### GetMetricId

`func (o *GcpOfferSkuDiscount) GetMetricId() string`

GetMetricId returns the MetricId field if non-nil, zero value otherwise.

### GetMetricIdOk

`func (o *GcpOfferSkuDiscount) GetMetricIdOk() (*string, bool)`

GetMetricIdOk returns a tuple with the MetricId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMetricId

`func (o *GcpOfferSkuDiscount) SetMetricId(v string)`

SetMetricId sets MetricId field to given value.

### HasMetricId

`func (o *GcpOfferSkuDiscount) HasMetricId() bool`

HasMetricId returns a boolean if a field has been set.

### GetSkuId

`func (o *GcpOfferSkuDiscount) GetSkuId() string`

GetSkuId returns the SkuId field if non-nil, zero value otherwise.

### GetSkuIdOk

`func (o *GcpOfferSkuDiscount) GetSkuIdOk() (*string, bool)`

GetSkuIdOk returns a tuple with the SkuId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSkuId

`func (o *GcpOfferSkuDiscount) SetSkuId(v string)`

SetSkuId sets SkuId field to given value.

### HasSkuId

`func (o *GcpOfferSkuDiscount) HasSkuId() bool`

HasSkuId returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


