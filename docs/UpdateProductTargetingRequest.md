# UpdateProductTargetingRequest

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**BuyerAwsAccountIds** | **[]string** | BuyerAwsAccountIds is the complete allowlist of 12-digit AWS account IDs that can view and subscribe to a Limited-visibility AWS listing. It is required, and it replaces the current list: accounts not in it are removed, and an explicit empty array clears every account the seller added (AWS keeps its own operations accounts). Omitting the field is an error rather than a request to clear the list. | 

## Methods

### NewUpdateProductTargetingRequest

`func NewUpdateProductTargetingRequest(buyerAwsAccountIds []string, ) *UpdateProductTargetingRequest`

NewUpdateProductTargetingRequest instantiates a new UpdateProductTargetingRequest object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewUpdateProductTargetingRequestWithDefaults

`func NewUpdateProductTargetingRequestWithDefaults() *UpdateProductTargetingRequest`

NewUpdateProductTargetingRequestWithDefaults instantiates a new UpdateProductTargetingRequest object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetBuyerAwsAccountIds

`func (o *UpdateProductTargetingRequest) GetBuyerAwsAccountIds() []string`

GetBuyerAwsAccountIds returns the BuyerAwsAccountIds field if non-nil, zero value otherwise.

### GetBuyerAwsAccountIdsOk

`func (o *UpdateProductTargetingRequest) GetBuyerAwsAccountIdsOk() (*[]string, bool)`

GetBuyerAwsAccountIdsOk returns a tuple with the BuyerAwsAccountIds field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetBuyerAwsAccountIds

`func (o *UpdateProductTargetingRequest) SetBuyerAwsAccountIds(v []string)`

SetBuyerAwsAccountIds sets BuyerAwsAccountIds field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


