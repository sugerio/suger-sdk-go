# SearchTag

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Key** | Pointer to **string** | API key for programmatic access (e.g., \&quot;partner\&quot;, \&quot;start_date\&quot;) | [optional] 
**Title** | Pointer to **string** | Display title (e.g., \&quot;Partner\&quot;, \&quot;Start Date\&quot;) | [optional] 
**Type** | Pointer to [**SearchTagType**](SearchTagType.md) | Strongly-typed tag type | [optional] 
**Value** | Pointer to **map[string]interface{}** | Actual value (string, number, date, etc.) | [optional] 

## Methods

### NewSearchTag

`func NewSearchTag() *SearchTag`

NewSearchTag instantiates a new SearchTag object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewSearchTagWithDefaults

`func NewSearchTagWithDefaults() *SearchTag`

NewSearchTagWithDefaults instantiates a new SearchTag object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetKey

`func (o *SearchTag) GetKey() string`

GetKey returns the Key field if non-nil, zero value otherwise.

### GetKeyOk

`func (o *SearchTag) GetKeyOk() (*string, bool)`

GetKeyOk returns a tuple with the Key field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetKey

`func (o *SearchTag) SetKey(v string)`

SetKey sets Key field to given value.

### HasKey

`func (o *SearchTag) HasKey() bool`

HasKey returns a boolean if a field has been set.

### GetTitle

`func (o *SearchTag) GetTitle() string`

GetTitle returns the Title field if non-nil, zero value otherwise.

### GetTitleOk

`func (o *SearchTag) GetTitleOk() (*string, bool)`

GetTitleOk returns a tuple with the Title field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTitle

`func (o *SearchTag) SetTitle(v string)`

SetTitle sets Title field to given value.

### HasTitle

`func (o *SearchTag) HasTitle() bool`

HasTitle returns a boolean if a field has been set.

### GetType

`func (o *SearchTag) GetType() SearchTagType`

GetType returns the Type field if non-nil, zero value otherwise.

### GetTypeOk

`func (o *SearchTag) GetTypeOk() (*SearchTagType, bool)`

GetTypeOk returns a tuple with the Type field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetType

`func (o *SearchTag) SetType(v SearchTagType)`

SetType sets Type field to given value.

### HasType

`func (o *SearchTag) HasType() bool`

HasType returns a boolean if a field has been set.

### GetValue

`func (o *SearchTag) GetValue() map[string]interface{}`

GetValue returns the Value field if non-nil, zero value otherwise.

### GetValueOk

`func (o *SearchTag) GetValueOk() (*map[string]interface{}, bool)`

GetValueOk returns a tuple with the Value field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetValue

`func (o *SearchTag) SetValue(v map[string]interface{})`

SetValue sets Value field to given value.

### HasValue

`func (o *SearchTag) HasValue() bool`

HasValue returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


