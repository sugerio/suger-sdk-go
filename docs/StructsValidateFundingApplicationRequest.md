# StructsValidateFundingApplicationRequest

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**ContextKey** | Pointer to [**StructsFundingApplicationFieldMappingPreviewContextKey**](StructsFundingApplicationFieldMappingPreviewContextKey.md) |  | [optional] 
**FundingApplication** | Pointer to **map[string]map[string]interface{}** |  | [optional] 

## Methods

### NewStructsValidateFundingApplicationRequest

`func NewStructsValidateFundingApplicationRequest() *StructsValidateFundingApplicationRequest`

NewStructsValidateFundingApplicationRequest instantiates a new StructsValidateFundingApplicationRequest object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewStructsValidateFundingApplicationRequestWithDefaults

`func NewStructsValidateFundingApplicationRequestWithDefaults() *StructsValidateFundingApplicationRequest`

NewStructsValidateFundingApplicationRequestWithDefaults instantiates a new StructsValidateFundingApplicationRequest object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetContextKey

`func (o *StructsValidateFundingApplicationRequest) GetContextKey() StructsFundingApplicationFieldMappingPreviewContextKey`

GetContextKey returns the ContextKey field if non-nil, zero value otherwise.

### GetContextKeyOk

`func (o *StructsValidateFundingApplicationRequest) GetContextKeyOk() (*StructsFundingApplicationFieldMappingPreviewContextKey, bool)`

GetContextKeyOk returns a tuple with the ContextKey field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetContextKey

`func (o *StructsValidateFundingApplicationRequest) SetContextKey(v StructsFundingApplicationFieldMappingPreviewContextKey)`

SetContextKey sets ContextKey field to given value.

### HasContextKey

`func (o *StructsValidateFundingApplicationRequest) HasContextKey() bool`

HasContextKey returns a boolean if a field has been set.

### GetFundingApplication

`func (o *StructsValidateFundingApplicationRequest) GetFundingApplication() map[string]map[string]interface{}`

GetFundingApplication returns the FundingApplication field if non-nil, zero value otherwise.

### GetFundingApplicationOk

`func (o *StructsValidateFundingApplicationRequest) GetFundingApplicationOk() (*map[string]map[string]interface{}, bool)`

GetFundingApplicationOk returns a tuple with the FundingApplication field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetFundingApplication

`func (o *StructsValidateFundingApplicationRequest) SetFundingApplication(v map[string]map[string]interface{})`

SetFundingApplication sets FundingApplication field to given value.

### HasFundingApplication

`func (o *StructsValidateFundingApplicationRequest) HasFundingApplication() bool`

HasFundingApplication returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


