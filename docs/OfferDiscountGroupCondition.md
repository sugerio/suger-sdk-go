# OfferDiscountGroupCondition

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Category** | Pointer to **string** | Category scopes the condition to a tag category (free-form, e.g. region/keyword/model). | [optional] 
**Operator** | Pointer to [**DiscountGroupOperator**](DiscountGroupOperator.md) | Operator is one of IS_ALL (all-of), IS_NOT_ALL (not-all), IS_IN (any-of), IS_NOT_IN (none-of). | [optional] 
**Tags** | Pointer to **[]string** | Tags are the tag names this condition tests against. | [optional] 

## Methods

### NewOfferDiscountGroupCondition

`func NewOfferDiscountGroupCondition() *OfferDiscountGroupCondition`

NewOfferDiscountGroupCondition instantiates a new OfferDiscountGroupCondition object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewOfferDiscountGroupConditionWithDefaults

`func NewOfferDiscountGroupConditionWithDefaults() *OfferDiscountGroupCondition`

NewOfferDiscountGroupConditionWithDefaults instantiates a new OfferDiscountGroupCondition object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetCategory

`func (o *OfferDiscountGroupCondition) GetCategory() string`

GetCategory returns the Category field if non-nil, zero value otherwise.

### GetCategoryOk

`func (o *OfferDiscountGroupCondition) GetCategoryOk() (*string, bool)`

GetCategoryOk returns a tuple with the Category field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCategory

`func (o *OfferDiscountGroupCondition) SetCategory(v string)`

SetCategory sets Category field to given value.

### HasCategory

`func (o *OfferDiscountGroupCondition) HasCategory() bool`

HasCategory returns a boolean if a field has been set.

### GetOperator

`func (o *OfferDiscountGroupCondition) GetOperator() DiscountGroupOperator`

GetOperator returns the Operator field if non-nil, zero value otherwise.

### GetOperatorOk

`func (o *OfferDiscountGroupCondition) GetOperatorOk() (*DiscountGroupOperator, bool)`

GetOperatorOk returns a tuple with the Operator field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetOperator

`func (o *OfferDiscountGroupCondition) SetOperator(v DiscountGroupOperator)`

SetOperator sets Operator field to given value.

### HasOperator

`func (o *OfferDiscountGroupCondition) HasOperator() bool`

HasOperator returns a boolean if a field has been set.

### GetTags

`func (o *OfferDiscountGroupCondition) GetTags() []string`

GetTags returns the Tags field if non-nil, zero value otherwise.

### GetTagsOk

`func (o *OfferDiscountGroupCondition) GetTagsOk() (*[]string, bool)`

GetTagsOk returns a tuple with the Tags field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTags

`func (o *OfferDiscountGroupCondition) SetTags(v []string)`

SetTags sets Tags field to given value.

### HasTags

`func (o *OfferDiscountGroupCondition) HasTags() bool`

HasTags returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


