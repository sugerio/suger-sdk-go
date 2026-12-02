# LocationWithRegion

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Location** | Pointer to **string** | Location is the customer location string (e.g., \&quot;Seattle, WA, US\&quot;, \&quot;London, UK\&quot;). | [optional] 
**Region** | Pointer to **string** | Region is the mapped sales territory (e.g., \&quot;US West\&quot;, \&quot;EMEA\&quot;, \&quot;APAC\&quot;). | [optional] 

## Methods

### NewLocationWithRegion

`func NewLocationWithRegion() *LocationWithRegion`

NewLocationWithRegion instantiates a new LocationWithRegion object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewLocationWithRegionWithDefaults

`func NewLocationWithRegionWithDefaults() *LocationWithRegion`

NewLocationWithRegionWithDefaults instantiates a new LocationWithRegion object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetLocation

`func (o *LocationWithRegion) GetLocation() string`

GetLocation returns the Location field if non-nil, zero value otherwise.

### GetLocationOk

`func (o *LocationWithRegion) GetLocationOk() (*string, bool)`

GetLocationOk returns a tuple with the Location field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLocation

`func (o *LocationWithRegion) SetLocation(v string)`

SetLocation sets Location field to given value.

### HasLocation

`func (o *LocationWithRegion) HasLocation() bool`

HasLocation returns a boolean if a field has been set.

### GetRegion

`func (o *LocationWithRegion) GetRegion() string`

GetRegion returns the Region field if non-nil, zero value otherwise.

### GetRegionOk

`func (o *LocationWithRegion) GetRegionOk() (*string, bool)`

GetRegionOk returns a tuple with the Region field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRegion

`func (o *LocationWithRegion) SetRegion(v string)`

SetRegion sets Region field to given value.

### HasRegion

`func (o *LocationWithRegion) HasRegion() bool`

HasRegion returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


