# OracleMeteringRequest

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**CompartmentId** | Pointer to **string** |  | [optional] 
**IdempotencyToken** | Pointer to **string** |  | [optional] 
**Records** | Pointer to [**[]OracleUsageRecordSubmission**](OracleUsageRecordSubmission.md) |  | [optional] 

## Methods

### NewOracleMeteringRequest

`func NewOracleMeteringRequest() *OracleMeteringRequest`

NewOracleMeteringRequest instantiates a new OracleMeteringRequest object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewOracleMeteringRequestWithDefaults

`func NewOracleMeteringRequestWithDefaults() *OracleMeteringRequest`

NewOracleMeteringRequestWithDefaults instantiates a new OracleMeteringRequest object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetCompartmentId

`func (o *OracleMeteringRequest) GetCompartmentId() string`

GetCompartmentId returns the CompartmentId field if non-nil, zero value otherwise.

### GetCompartmentIdOk

`func (o *OracleMeteringRequest) GetCompartmentIdOk() (*string, bool)`

GetCompartmentIdOk returns a tuple with the CompartmentId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCompartmentId

`func (o *OracleMeteringRequest) SetCompartmentId(v string)`

SetCompartmentId sets CompartmentId field to given value.

### HasCompartmentId

`func (o *OracleMeteringRequest) HasCompartmentId() bool`

HasCompartmentId returns a boolean if a field has been set.

### GetIdempotencyToken

`func (o *OracleMeteringRequest) GetIdempotencyToken() string`

GetIdempotencyToken returns the IdempotencyToken field if non-nil, zero value otherwise.

### GetIdempotencyTokenOk

`func (o *OracleMeteringRequest) GetIdempotencyTokenOk() (*string, bool)`

GetIdempotencyTokenOk returns a tuple with the IdempotencyToken field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetIdempotencyToken

`func (o *OracleMeteringRequest) SetIdempotencyToken(v string)`

SetIdempotencyToken sets IdempotencyToken field to given value.

### HasIdempotencyToken

`func (o *OracleMeteringRequest) HasIdempotencyToken() bool`

HasIdempotencyToken returns a boolean if a field has been set.

### GetRecords

`func (o *OracleMeteringRequest) GetRecords() []OracleUsageRecordSubmission`

GetRecords returns the Records field if non-nil, zero value otherwise.

### GetRecordsOk

`func (o *OracleMeteringRequest) GetRecordsOk() (*[]OracleUsageRecordSubmission, bool)`

GetRecordsOk returns a tuple with the Records field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRecords

`func (o *OracleMeteringRequest) SetRecords(v []OracleUsageRecordSubmission)`

SetRecords sets Records field to given value.

### HasRecords

`func (o *OracleMeteringRequest) HasRecords() bool`

HasRecords returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


