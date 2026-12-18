# RevenueRecordDetail

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**AwsRevenueRecordDetail** | Pointer to [**LibBillingAwsBillingEvent**](LibBillingAwsBillingEvent.md) | For AWS Marketplace | [optional] 
**AzureRevenueRecordDetail** | Pointer to [**LibBillingAzureCmaRevenue**](LibBillingAzureCmaRevenue.md) | For Azure Marketplace | [optional] 
**GcpRevenueRecordDetail** | Pointer to [**LibBillingGcpChargeUsage**](LibBillingGcpChargeUsage.md) | For GCP Marketplace | [optional] 
**OracleRevenueRecordDetail** | Pointer to [**OracleRevenueRecordDetail**](OracleRevenueRecordDetail.md) | For Oracle Cloud Marketplace | [optional] 
**SnowflakeRevenueRecordDetail** | Pointer to [**SnowflakeInvoiceDetail**](SnowflakeInvoiceDetail.md) | For Snowflake Marketplace | [optional] 

## Methods

### NewRevenueRecordDetail

`func NewRevenueRecordDetail() *RevenueRecordDetail`

NewRevenueRecordDetail instantiates a new RevenueRecordDetail object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewRevenueRecordDetailWithDefaults

`func NewRevenueRecordDetailWithDefaults() *RevenueRecordDetail`

NewRevenueRecordDetailWithDefaults instantiates a new RevenueRecordDetail object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetAwsRevenueRecordDetail

`func (o *RevenueRecordDetail) GetAwsRevenueRecordDetail() LibBillingAwsBillingEvent`

GetAwsRevenueRecordDetail returns the AwsRevenueRecordDetail field if non-nil, zero value otherwise.

### GetAwsRevenueRecordDetailOk

`func (o *RevenueRecordDetail) GetAwsRevenueRecordDetailOk() (*LibBillingAwsBillingEvent, bool)`

GetAwsRevenueRecordDetailOk returns a tuple with the AwsRevenueRecordDetail field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAwsRevenueRecordDetail

`func (o *RevenueRecordDetail) SetAwsRevenueRecordDetail(v LibBillingAwsBillingEvent)`

SetAwsRevenueRecordDetail sets AwsRevenueRecordDetail field to given value.

### HasAwsRevenueRecordDetail

`func (o *RevenueRecordDetail) HasAwsRevenueRecordDetail() bool`

HasAwsRevenueRecordDetail returns a boolean if a field has been set.

### GetAzureRevenueRecordDetail

`func (o *RevenueRecordDetail) GetAzureRevenueRecordDetail() LibBillingAzureCmaRevenue`

GetAzureRevenueRecordDetail returns the AzureRevenueRecordDetail field if non-nil, zero value otherwise.

### GetAzureRevenueRecordDetailOk

`func (o *RevenueRecordDetail) GetAzureRevenueRecordDetailOk() (*LibBillingAzureCmaRevenue, bool)`

GetAzureRevenueRecordDetailOk returns a tuple with the AzureRevenueRecordDetail field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAzureRevenueRecordDetail

`func (o *RevenueRecordDetail) SetAzureRevenueRecordDetail(v LibBillingAzureCmaRevenue)`

SetAzureRevenueRecordDetail sets AzureRevenueRecordDetail field to given value.

### HasAzureRevenueRecordDetail

`func (o *RevenueRecordDetail) HasAzureRevenueRecordDetail() bool`

HasAzureRevenueRecordDetail returns a boolean if a field has been set.

### GetGcpRevenueRecordDetail

`func (o *RevenueRecordDetail) GetGcpRevenueRecordDetail() LibBillingGcpChargeUsage`

GetGcpRevenueRecordDetail returns the GcpRevenueRecordDetail field if non-nil, zero value otherwise.

### GetGcpRevenueRecordDetailOk

`func (o *RevenueRecordDetail) GetGcpRevenueRecordDetailOk() (*LibBillingGcpChargeUsage, bool)`

GetGcpRevenueRecordDetailOk returns a tuple with the GcpRevenueRecordDetail field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetGcpRevenueRecordDetail

`func (o *RevenueRecordDetail) SetGcpRevenueRecordDetail(v LibBillingGcpChargeUsage)`

SetGcpRevenueRecordDetail sets GcpRevenueRecordDetail field to given value.

### HasGcpRevenueRecordDetail

`func (o *RevenueRecordDetail) HasGcpRevenueRecordDetail() bool`

HasGcpRevenueRecordDetail returns a boolean if a field has been set.

### GetOracleRevenueRecordDetail

`func (o *RevenueRecordDetail) GetOracleRevenueRecordDetail() OracleRevenueRecordDetail`

GetOracleRevenueRecordDetail returns the OracleRevenueRecordDetail field if non-nil, zero value otherwise.

### GetOracleRevenueRecordDetailOk

`func (o *RevenueRecordDetail) GetOracleRevenueRecordDetailOk() (*OracleRevenueRecordDetail, bool)`

GetOracleRevenueRecordDetailOk returns a tuple with the OracleRevenueRecordDetail field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetOracleRevenueRecordDetail

`func (o *RevenueRecordDetail) SetOracleRevenueRecordDetail(v OracleRevenueRecordDetail)`

SetOracleRevenueRecordDetail sets OracleRevenueRecordDetail field to given value.

### HasOracleRevenueRecordDetail

`func (o *RevenueRecordDetail) HasOracleRevenueRecordDetail() bool`

HasOracleRevenueRecordDetail returns a boolean if a field has been set.

### GetSnowflakeRevenueRecordDetail

`func (o *RevenueRecordDetail) GetSnowflakeRevenueRecordDetail() SnowflakeInvoiceDetail`

GetSnowflakeRevenueRecordDetail returns the SnowflakeRevenueRecordDetail field if non-nil, zero value otherwise.

### GetSnowflakeRevenueRecordDetailOk

`func (o *RevenueRecordDetail) GetSnowflakeRevenueRecordDetailOk() (*SnowflakeInvoiceDetail, bool)`

GetSnowflakeRevenueRecordDetailOk returns a tuple with the SnowflakeRevenueRecordDetail field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSnowflakeRevenueRecordDetail

`func (o *RevenueRecordDetail) SetSnowflakeRevenueRecordDetail(v SnowflakeInvoiceDetail)`

SetSnowflakeRevenueRecordDetail sets SnowflakeRevenueRecordDetail field to given value.

### HasSnowflakeRevenueRecordDetail

`func (o *RevenueRecordDetail) HasSnowflakeRevenueRecordDetail() bool`

HasSnowflakeRevenueRecordDetail returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


