# CrudListBaseResponseAuditingEvent

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Data** | Pointer to [**[]AuditingEvent**](AuditingEvent.md) |  | [optional] 
**PageNumber** | Pointer to **int32** |  | [optional] 
**PageSize** | Pointer to **int32** |  | [optional] 
**TotalCount** | Pointer to **int32** | TotalCount is the number of matching rows, counted up to orm.ListCountCap. When TotalCountCapped is true it is that cap rather than the real total. | [optional] 
**TotalCountCapped** | Pointer to **bool** | TotalCountCapped reports that more rows match than TotalCount says: the count stopped at orm.ListCountCap because an exact total costs a full scan of everything the filter matches. Clients should present TotalCount as a lower bound (\&quot;10,000+\&quot;) when this is set. Omitted when false, so clients that predate the field are unaffected. | [optional] 

## Methods

### NewCrudListBaseResponseAuditingEvent

`func NewCrudListBaseResponseAuditingEvent() *CrudListBaseResponseAuditingEvent`

NewCrudListBaseResponseAuditingEvent instantiates a new CrudListBaseResponseAuditingEvent object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewCrudListBaseResponseAuditingEventWithDefaults

`func NewCrudListBaseResponseAuditingEventWithDefaults() *CrudListBaseResponseAuditingEvent`

NewCrudListBaseResponseAuditingEventWithDefaults instantiates a new CrudListBaseResponseAuditingEvent object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetData

`func (o *CrudListBaseResponseAuditingEvent) GetData() []AuditingEvent`

GetData returns the Data field if non-nil, zero value otherwise.

### GetDataOk

`func (o *CrudListBaseResponseAuditingEvent) GetDataOk() (*[]AuditingEvent, bool)`

GetDataOk returns a tuple with the Data field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetData

`func (o *CrudListBaseResponseAuditingEvent) SetData(v []AuditingEvent)`

SetData sets Data field to given value.

### HasData

`func (o *CrudListBaseResponseAuditingEvent) HasData() bool`

HasData returns a boolean if a field has been set.

### GetPageNumber

`func (o *CrudListBaseResponseAuditingEvent) GetPageNumber() int32`

GetPageNumber returns the PageNumber field if non-nil, zero value otherwise.

### GetPageNumberOk

`func (o *CrudListBaseResponseAuditingEvent) GetPageNumberOk() (*int32, bool)`

GetPageNumberOk returns a tuple with the PageNumber field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPageNumber

`func (o *CrudListBaseResponseAuditingEvent) SetPageNumber(v int32)`

SetPageNumber sets PageNumber field to given value.

### HasPageNumber

`func (o *CrudListBaseResponseAuditingEvent) HasPageNumber() bool`

HasPageNumber returns a boolean if a field has been set.

### GetPageSize

`func (o *CrudListBaseResponseAuditingEvent) GetPageSize() int32`

GetPageSize returns the PageSize field if non-nil, zero value otherwise.

### GetPageSizeOk

`func (o *CrudListBaseResponseAuditingEvent) GetPageSizeOk() (*int32, bool)`

GetPageSizeOk returns a tuple with the PageSize field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPageSize

`func (o *CrudListBaseResponseAuditingEvent) SetPageSize(v int32)`

SetPageSize sets PageSize field to given value.

### HasPageSize

`func (o *CrudListBaseResponseAuditingEvent) HasPageSize() bool`

HasPageSize returns a boolean if a field has been set.

### GetTotalCount

`func (o *CrudListBaseResponseAuditingEvent) GetTotalCount() int32`

GetTotalCount returns the TotalCount field if non-nil, zero value otherwise.

### GetTotalCountOk

`func (o *CrudListBaseResponseAuditingEvent) GetTotalCountOk() (*int32, bool)`

GetTotalCountOk returns a tuple with the TotalCount field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTotalCount

`func (o *CrudListBaseResponseAuditingEvent) SetTotalCount(v int32)`

SetTotalCount sets TotalCount field to given value.

### HasTotalCount

`func (o *CrudListBaseResponseAuditingEvent) HasTotalCount() bool`

HasTotalCount returns a boolean if a field has been set.

### GetTotalCountCapped

`func (o *CrudListBaseResponseAuditingEvent) GetTotalCountCapped() bool`

GetTotalCountCapped returns the TotalCountCapped field if non-nil, zero value otherwise.

### GetTotalCountCappedOk

`func (o *CrudListBaseResponseAuditingEvent) GetTotalCountCappedOk() (*bool, bool)`

GetTotalCountCappedOk returns a tuple with the TotalCountCapped field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTotalCountCapped

`func (o *CrudListBaseResponseAuditingEvent) SetTotalCountCapped(v bool)`

SetTotalCountCapped sets TotalCountCapped field to given value.

### HasTotalCountCapped

`func (o *CrudListBaseResponseAuditingEvent) HasTotalCountCapped() bool`

HasTotalCountCapped returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


