# TypesSalesCycle

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**CloseDate** | Pointer to [**TypesGcpCosellDate**](TypesGcpCosellDate.md) | The date when the Opportunity is closed. | [optional] 
**CloseDatePushCount** | Pointer to **int32** | The number of times the close date has been pushed/changed. | [optional] 
**PartnerReadyToClose** | Pointer to **string** | Partner&#39;s readiness to close stage. This can be edited after the Opportunity is approved. | [optional] 
**PrmSiteDetails** | Pointer to **string** | PRM site details associated with the Opportunity. | [optional] 

## Methods

### NewTypesSalesCycle

`func NewTypesSalesCycle() *TypesSalesCycle`

NewTypesSalesCycle instantiates a new TypesSalesCycle object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewTypesSalesCycleWithDefaults

`func NewTypesSalesCycleWithDefaults() *TypesSalesCycle`

NewTypesSalesCycleWithDefaults instantiates a new TypesSalesCycle object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetCloseDate

`func (o *TypesSalesCycle) GetCloseDate() TypesGcpCosellDate`

GetCloseDate returns the CloseDate field if non-nil, zero value otherwise.

### GetCloseDateOk

`func (o *TypesSalesCycle) GetCloseDateOk() (*TypesGcpCosellDate, bool)`

GetCloseDateOk returns a tuple with the CloseDate field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCloseDate

`func (o *TypesSalesCycle) SetCloseDate(v TypesGcpCosellDate)`

SetCloseDate sets CloseDate field to given value.

### HasCloseDate

`func (o *TypesSalesCycle) HasCloseDate() bool`

HasCloseDate returns a boolean if a field has been set.

### GetCloseDatePushCount

`func (o *TypesSalesCycle) GetCloseDatePushCount() int32`

GetCloseDatePushCount returns the CloseDatePushCount field if non-nil, zero value otherwise.

### GetCloseDatePushCountOk

`func (o *TypesSalesCycle) GetCloseDatePushCountOk() (*int32, bool)`

GetCloseDatePushCountOk returns a tuple with the CloseDatePushCount field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCloseDatePushCount

`func (o *TypesSalesCycle) SetCloseDatePushCount(v int32)`

SetCloseDatePushCount sets CloseDatePushCount field to given value.

### HasCloseDatePushCount

`func (o *TypesSalesCycle) HasCloseDatePushCount() bool`

HasCloseDatePushCount returns a boolean if a field has been set.

### GetPartnerReadyToClose

`func (o *TypesSalesCycle) GetPartnerReadyToClose() string`

GetPartnerReadyToClose returns the PartnerReadyToClose field if non-nil, zero value otherwise.

### GetPartnerReadyToCloseOk

`func (o *TypesSalesCycle) GetPartnerReadyToCloseOk() (*string, bool)`

GetPartnerReadyToCloseOk returns a tuple with the PartnerReadyToClose field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPartnerReadyToClose

`func (o *TypesSalesCycle) SetPartnerReadyToClose(v string)`

SetPartnerReadyToClose sets PartnerReadyToClose field to given value.

### HasPartnerReadyToClose

`func (o *TypesSalesCycle) HasPartnerReadyToClose() bool`

HasPartnerReadyToClose returns a boolean if a field has been set.

### GetPrmSiteDetails

`func (o *TypesSalesCycle) GetPrmSiteDetails() string`

GetPrmSiteDetails returns the PrmSiteDetails field if non-nil, zero value otherwise.

### GetPrmSiteDetailsOk

`func (o *TypesSalesCycle) GetPrmSiteDetailsOk() (*string, bool)`

GetPrmSiteDetailsOk returns a tuple with the PrmSiteDetails field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPrmSiteDetails

`func (o *TypesSalesCycle) SetPrmSiteDetails(v string)`

SetPrmSiteDetails sets PrmSiteDetails field to given value.

### HasPrmSiteDetails

`func (o *TypesSalesCycle) HasPrmSiteDetails() bool`

HasPrmSiteDetails returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


