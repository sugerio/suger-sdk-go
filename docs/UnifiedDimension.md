# UnifiedDimension

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Category** | Pointer to **string** |  | [optional] 
**Description** | Pointer to **string** |  | [optional] 
**Key** | Pointer to **string** | locator: AWS dimension key / Azure custom-meter key / GCP metric id | [optional] 
**Name** | Pointer to **string** | Name, Category, Unit and Description are only used when creating a brand-new AWS dimension. Unit defaults to \&quot;Units\&quot; and Description defaults to Name when omitted. | [optional] 
**Rate** | Pointer to **float32** | unit price | [optional] 
**RegionalRates** | Pointer to [**[]RegionalRate**](RegionalRate.md) | RegionalRates sets per-region prices that replace Rate in the listed regions. AWS private offers only. A listed region is added or repriced; a region not listed keeps its current price. Rate must be sent as well and non-zero (the current rate to leave the default price unchanged). | [optional] 
**Unit** | Pointer to **string** |  | [optional] 

## Methods

### NewUnifiedDimension

`func NewUnifiedDimension() *UnifiedDimension`

NewUnifiedDimension instantiates a new UnifiedDimension object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewUnifiedDimensionWithDefaults

`func NewUnifiedDimensionWithDefaults() *UnifiedDimension`

NewUnifiedDimensionWithDefaults instantiates a new UnifiedDimension object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetCategory

`func (o *UnifiedDimension) GetCategory() string`

GetCategory returns the Category field if non-nil, zero value otherwise.

### GetCategoryOk

`func (o *UnifiedDimension) GetCategoryOk() (*string, bool)`

GetCategoryOk returns a tuple with the Category field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCategory

`func (o *UnifiedDimension) SetCategory(v string)`

SetCategory sets Category field to given value.

### HasCategory

`func (o *UnifiedDimension) HasCategory() bool`

HasCategory returns a boolean if a field has been set.

### GetDescription

`func (o *UnifiedDimension) GetDescription() string`

GetDescription returns the Description field if non-nil, zero value otherwise.

### GetDescriptionOk

`func (o *UnifiedDimension) GetDescriptionOk() (*string, bool)`

GetDescriptionOk returns a tuple with the Description field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDescription

`func (o *UnifiedDimension) SetDescription(v string)`

SetDescription sets Description field to given value.

### HasDescription

`func (o *UnifiedDimension) HasDescription() bool`

HasDescription returns a boolean if a field has been set.

### GetKey

`func (o *UnifiedDimension) GetKey() string`

GetKey returns the Key field if non-nil, zero value otherwise.

### GetKeyOk

`func (o *UnifiedDimension) GetKeyOk() (*string, bool)`

GetKeyOk returns a tuple with the Key field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetKey

`func (o *UnifiedDimension) SetKey(v string)`

SetKey sets Key field to given value.

### HasKey

`func (o *UnifiedDimension) HasKey() bool`

HasKey returns a boolean if a field has been set.

### GetName

`func (o *UnifiedDimension) GetName() string`

GetName returns the Name field if non-nil, zero value otherwise.

### GetNameOk

`func (o *UnifiedDimension) GetNameOk() (*string, bool)`

GetNameOk returns a tuple with the Name field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetName

`func (o *UnifiedDimension) SetName(v string)`

SetName sets Name field to given value.

### HasName

`func (o *UnifiedDimension) HasName() bool`

HasName returns a boolean if a field has been set.

### GetRate

`func (o *UnifiedDimension) GetRate() float32`

GetRate returns the Rate field if non-nil, zero value otherwise.

### GetRateOk

`func (o *UnifiedDimension) GetRateOk() (*float32, bool)`

GetRateOk returns a tuple with the Rate field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRate

`func (o *UnifiedDimension) SetRate(v float32)`

SetRate sets Rate field to given value.

### HasRate

`func (o *UnifiedDimension) HasRate() bool`

HasRate returns a boolean if a field has been set.

### GetRegionalRates

`func (o *UnifiedDimension) GetRegionalRates() []RegionalRate`

GetRegionalRates returns the RegionalRates field if non-nil, zero value otherwise.

### GetRegionalRatesOk

`func (o *UnifiedDimension) GetRegionalRatesOk() (*[]RegionalRate, bool)`

GetRegionalRatesOk returns a tuple with the RegionalRates field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRegionalRates

`func (o *UnifiedDimension) SetRegionalRates(v []RegionalRate)`

SetRegionalRates sets RegionalRates field to given value.

### HasRegionalRates

`func (o *UnifiedDimension) HasRegionalRates() bool`

HasRegionalRates returns a boolean if a field has been set.

### GetUnit

`func (o *UnifiedDimension) GetUnit() string`

GetUnit returns the Unit field if non-nil, zero value otherwise.

### GetUnitOk

`func (o *UnifiedDimension) GetUnitOk() (*string, bool)`

GetUnitOk returns a tuple with the Unit field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetUnit

`func (o *UnifiedDimension) SetUnit(v string)`

SetUnit sets Unit field to given value.

### HasUnit

`func (o *UnifiedDimension) HasUnit() bool`

HasUnit returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


