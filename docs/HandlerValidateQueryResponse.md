# HandlerValidateQueryResponse

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Error** | Pointer to **string** |  | [optional] 
**ErrorType** | Pointer to **string** |  | [optional] 
**MatchedRecordCount** | Pointer to **int32** |  | [optional] 
**Valid** | Pointer to **bool** |  | [optional] 

## Methods

### NewHandlerValidateQueryResponse

`func NewHandlerValidateQueryResponse() *HandlerValidateQueryResponse`

NewHandlerValidateQueryResponse instantiates a new HandlerValidateQueryResponse object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewHandlerValidateQueryResponseWithDefaults

`func NewHandlerValidateQueryResponseWithDefaults() *HandlerValidateQueryResponse`

NewHandlerValidateQueryResponseWithDefaults instantiates a new HandlerValidateQueryResponse object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetError

`func (o *HandlerValidateQueryResponse) GetError() string`

GetError returns the Error field if non-nil, zero value otherwise.

### GetErrorOk

`func (o *HandlerValidateQueryResponse) GetErrorOk() (*string, bool)`

GetErrorOk returns a tuple with the Error field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetError

`func (o *HandlerValidateQueryResponse) SetError(v string)`

SetError sets Error field to given value.

### HasError

`func (o *HandlerValidateQueryResponse) HasError() bool`

HasError returns a boolean if a field has been set.

### GetErrorType

`func (o *HandlerValidateQueryResponse) GetErrorType() string`

GetErrorType returns the ErrorType field if non-nil, zero value otherwise.

### GetErrorTypeOk

`func (o *HandlerValidateQueryResponse) GetErrorTypeOk() (*string, bool)`

GetErrorTypeOk returns a tuple with the ErrorType field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetErrorType

`func (o *HandlerValidateQueryResponse) SetErrorType(v string)`

SetErrorType sets ErrorType field to given value.

### HasErrorType

`func (o *HandlerValidateQueryResponse) HasErrorType() bool`

HasErrorType returns a boolean if a field has been set.

### GetMatchedRecordCount

`func (o *HandlerValidateQueryResponse) GetMatchedRecordCount() int32`

GetMatchedRecordCount returns the MatchedRecordCount field if non-nil, zero value otherwise.

### GetMatchedRecordCountOk

`func (o *HandlerValidateQueryResponse) GetMatchedRecordCountOk() (*int32, bool)`

GetMatchedRecordCountOk returns a tuple with the MatchedRecordCount field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMatchedRecordCount

`func (o *HandlerValidateQueryResponse) SetMatchedRecordCount(v int32)`

SetMatchedRecordCount sets MatchedRecordCount field to given value.

### HasMatchedRecordCount

`func (o *HandlerValidateQueryResponse) HasMatchedRecordCount() bool`

HasMatchedRecordCount returns a boolean if a field has been set.

### GetValid

`func (o *HandlerValidateQueryResponse) GetValid() bool`

GetValid returns the Valid field if non-nil, zero value otherwise.

### GetValidOk

`func (o *HandlerValidateQueryResponse) GetValidOk() (*bool, bool)`

GetValidOk returns a tuple with the Valid field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetValid

`func (o *HandlerValidateQueryResponse) SetValid(v bool)`

SetValid sets Valid field to given value.

### HasValid

`func (o *HandlerValidateQueryResponse) HasValid() bool`

HasValid returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


