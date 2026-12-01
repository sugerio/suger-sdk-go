# TypesReceiverAccount

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Alias** | Pointer to **string** | Represents the alias of the partner account receiving the Engagement Invitation, making it easier to identify and track the recipient in reports or logs. Type: String Length Constraints: Minimum length of 0. Maximum length of 80. Pattern: ^[\\p{L}\\p{N}\\p{P}\\p{Z}]+$ Required: No | [optional] 
**AwsAccountId** | Pointer to **string** | Indicates the AWS account ID of the partner who received the Engagement Invitation. This is a unique identifier for managing engagements with specific AWS accounts. Type: String Pattern: ^[0-9]{12}$ Required: Yes | [optional] 

## Methods

### NewTypesReceiverAccount

`func NewTypesReceiverAccount() *TypesReceiverAccount`

NewTypesReceiverAccount instantiates a new TypesReceiverAccount object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewTypesReceiverAccountWithDefaults

`func NewTypesReceiverAccountWithDefaults() *TypesReceiverAccount`

NewTypesReceiverAccountWithDefaults instantiates a new TypesReceiverAccount object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetAlias

`func (o *TypesReceiverAccount) GetAlias() string`

GetAlias returns the Alias field if non-nil, zero value otherwise.

### GetAliasOk

`func (o *TypesReceiverAccount) GetAliasOk() (*string, bool)`

GetAliasOk returns a tuple with the Alias field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAlias

`func (o *TypesReceiverAccount) SetAlias(v string)`

SetAlias sets Alias field to given value.

### HasAlias

`func (o *TypesReceiverAccount) HasAlias() bool`

HasAlias returns a boolean if a field has been set.

### GetAwsAccountId

`func (o *TypesReceiverAccount) GetAwsAccountId() string`

GetAwsAccountId returns the AwsAccountId field if non-nil, zero value otherwise.

### GetAwsAccountIdOk

`func (o *TypesReceiverAccount) GetAwsAccountIdOk() (*string, bool)`

GetAwsAccountIdOk returns a tuple with the AwsAccountId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAwsAccountId

`func (o *TypesReceiverAccount) SetAwsAccountId(v string)`

SetAwsAccountId sets AwsAccountId field to given value.

### HasAwsAccountId

`func (o *TypesReceiverAccount) HasAwsAccountId() bool`

HasAwsAccountId returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


