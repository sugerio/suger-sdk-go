# UsageRecordAggregated

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Date** | Pointer to **time.Time** |  | [optional] 
**DimensionKey** | Pointer to **string** |  | [optional] 
**Quantity** | Pointer to **float32** |  | [optional] 

## Methods

### NewUsageRecordAggregated

`func NewUsageRecordAggregated() *UsageRecordAggregated`

NewUsageRecordAggregated instantiates a new UsageRecordAggregated object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewUsageRecordAggregatedWithDefaults

`func NewUsageRecordAggregatedWithDefaults() *UsageRecordAggregated`

NewUsageRecordAggregatedWithDefaults instantiates a new UsageRecordAggregated object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetDate

`func (o *UsageRecordAggregated) GetDate() time.Time`

GetDate returns the Date field if non-nil, zero value otherwise.

### GetDateOk

`func (o *UsageRecordAggregated) GetDateOk() (*time.Time, bool)`

GetDateOk returns a tuple with the Date field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDate

`func (o *UsageRecordAggregated) SetDate(v time.Time)`

SetDate sets Date field to given value.

### HasDate

`func (o *UsageRecordAggregated) HasDate() bool`

HasDate returns a boolean if a field has been set.

### GetDimensionKey

`func (o *UsageRecordAggregated) GetDimensionKey() string`

GetDimensionKey returns the DimensionKey field if non-nil, zero value otherwise.

### GetDimensionKeyOk

`func (o *UsageRecordAggregated) GetDimensionKeyOk() (*string, bool)`

GetDimensionKeyOk returns a tuple with the DimensionKey field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDimensionKey

`func (o *UsageRecordAggregated) SetDimensionKey(v string)`

SetDimensionKey sets DimensionKey field to given value.

### HasDimensionKey

`func (o *UsageRecordAggregated) HasDimensionKey() bool`

HasDimensionKey returns a boolean if a field has been set.

### GetQuantity

`func (o *UsageRecordAggregated) GetQuantity() float32`

GetQuantity returns the Quantity field if non-nil, zero value otherwise.

### GetQuantityOk

`func (o *UsageRecordAggregated) GetQuantityOk() (*float32, bool)`

GetQuantityOk returns a tuple with the Quantity field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetQuantity

`func (o *UsageRecordAggregated) SetQuantity(v float32)`

SetQuantity sets Quantity field to given value.

### HasQuantity

`func (o *UsageRecordAggregated) HasQuantity() bool`

HasQuantity returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


