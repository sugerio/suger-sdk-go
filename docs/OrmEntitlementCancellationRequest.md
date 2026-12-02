# OrmEntitlementCancellationRequest

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**CreatedAt** | Pointer to **time.Time** | CreatedAt holds the value of the \&quot;created_at\&quot; field. | [optional] 
**CreatedBy** | Pointer to [**LastModifiedBy**](LastModifiedBy.md) | CreatedBy holds the value of the \&quot;created_by\&quot; field. | [optional] 
**EntitlementID** | Pointer to **string** | EntitlementID holds the value of the \&quot;entitlement_id\&quot; field. | [optional] 
**ExternalRequestID** | Pointer to **string** | ExternalRequestID holds the value of the \&quot;external_request_id\&quot; field. | [optional] 
**Id** | Pointer to **string** | ID of the ent. | [optional] 
**Info** | Pointer to [**EntitlementCancellationRequestInfo**](EntitlementCancellationRequestInfo.md) | Info holds the value of the \&quot;info\&quot; field. | [optional] 
**LastUpdatedAt** | Pointer to **time.Time** | LastUpdatedAt holds the value of the \&quot;last_updated_at\&quot; field. | [optional] 
**OrganizationID** | Pointer to **string** | OrganizationID holds the value of the \&quot;organization_id\&quot; field. | [optional] 
**Partner** | Pointer to **string** | Partner holds the value of the \&quot;partner\&quot; field. | [optional] 
**Status** | Pointer to **string** | Status holds the value of the \&quot;status\&quot; field. | [optional] 
**StatusMessage** | Pointer to **string** | StatusMessage holds the value of the \&quot;status_message\&quot; field. | [optional] 

## Methods

### NewOrmEntitlementCancellationRequest

`func NewOrmEntitlementCancellationRequest() *OrmEntitlementCancellationRequest`

NewOrmEntitlementCancellationRequest instantiates a new OrmEntitlementCancellationRequest object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewOrmEntitlementCancellationRequestWithDefaults

`func NewOrmEntitlementCancellationRequestWithDefaults() *OrmEntitlementCancellationRequest`

NewOrmEntitlementCancellationRequestWithDefaults instantiates a new OrmEntitlementCancellationRequest object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetCreatedAt

`func (o *OrmEntitlementCancellationRequest) GetCreatedAt() time.Time`

GetCreatedAt returns the CreatedAt field if non-nil, zero value otherwise.

### GetCreatedAtOk

`func (o *OrmEntitlementCancellationRequest) GetCreatedAtOk() (*time.Time, bool)`

GetCreatedAtOk returns a tuple with the CreatedAt field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCreatedAt

`func (o *OrmEntitlementCancellationRequest) SetCreatedAt(v time.Time)`

SetCreatedAt sets CreatedAt field to given value.

### HasCreatedAt

`func (o *OrmEntitlementCancellationRequest) HasCreatedAt() bool`

HasCreatedAt returns a boolean if a field has been set.

### GetCreatedBy

`func (o *OrmEntitlementCancellationRequest) GetCreatedBy() LastModifiedBy`

GetCreatedBy returns the CreatedBy field if non-nil, zero value otherwise.

### GetCreatedByOk

`func (o *OrmEntitlementCancellationRequest) GetCreatedByOk() (*LastModifiedBy, bool)`

GetCreatedByOk returns a tuple with the CreatedBy field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCreatedBy

`func (o *OrmEntitlementCancellationRequest) SetCreatedBy(v LastModifiedBy)`

SetCreatedBy sets CreatedBy field to given value.

### HasCreatedBy

`func (o *OrmEntitlementCancellationRequest) HasCreatedBy() bool`

HasCreatedBy returns a boolean if a field has been set.

### GetEntitlementID

`func (o *OrmEntitlementCancellationRequest) GetEntitlementID() string`

GetEntitlementID returns the EntitlementID field if non-nil, zero value otherwise.

### GetEntitlementIDOk

`func (o *OrmEntitlementCancellationRequest) GetEntitlementIDOk() (*string, bool)`

GetEntitlementIDOk returns a tuple with the EntitlementID field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetEntitlementID

`func (o *OrmEntitlementCancellationRequest) SetEntitlementID(v string)`

SetEntitlementID sets EntitlementID field to given value.

### HasEntitlementID

`func (o *OrmEntitlementCancellationRequest) HasEntitlementID() bool`

HasEntitlementID returns a boolean if a field has been set.

### GetExternalRequestID

`func (o *OrmEntitlementCancellationRequest) GetExternalRequestID() string`

GetExternalRequestID returns the ExternalRequestID field if non-nil, zero value otherwise.

### GetExternalRequestIDOk

`func (o *OrmEntitlementCancellationRequest) GetExternalRequestIDOk() (*string, bool)`

GetExternalRequestIDOk returns a tuple with the ExternalRequestID field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetExternalRequestID

`func (o *OrmEntitlementCancellationRequest) SetExternalRequestID(v string)`

SetExternalRequestID sets ExternalRequestID field to given value.

### HasExternalRequestID

`func (o *OrmEntitlementCancellationRequest) HasExternalRequestID() bool`

HasExternalRequestID returns a boolean if a field has been set.

### GetId

`func (o *OrmEntitlementCancellationRequest) GetId() string`

GetId returns the Id field if non-nil, zero value otherwise.

### GetIdOk

`func (o *OrmEntitlementCancellationRequest) GetIdOk() (*string, bool)`

GetIdOk returns a tuple with the Id field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetId

`func (o *OrmEntitlementCancellationRequest) SetId(v string)`

SetId sets Id field to given value.

### HasId

`func (o *OrmEntitlementCancellationRequest) HasId() bool`

HasId returns a boolean if a field has been set.

### GetInfo

`func (o *OrmEntitlementCancellationRequest) GetInfo() EntitlementCancellationRequestInfo`

GetInfo returns the Info field if non-nil, zero value otherwise.

### GetInfoOk

`func (o *OrmEntitlementCancellationRequest) GetInfoOk() (*EntitlementCancellationRequestInfo, bool)`

GetInfoOk returns a tuple with the Info field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetInfo

`func (o *OrmEntitlementCancellationRequest) SetInfo(v EntitlementCancellationRequestInfo)`

SetInfo sets Info field to given value.

### HasInfo

`func (o *OrmEntitlementCancellationRequest) HasInfo() bool`

HasInfo returns a boolean if a field has been set.

### GetLastUpdatedAt

`func (o *OrmEntitlementCancellationRequest) GetLastUpdatedAt() time.Time`

GetLastUpdatedAt returns the LastUpdatedAt field if non-nil, zero value otherwise.

### GetLastUpdatedAtOk

`func (o *OrmEntitlementCancellationRequest) GetLastUpdatedAtOk() (*time.Time, bool)`

GetLastUpdatedAtOk returns a tuple with the LastUpdatedAt field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLastUpdatedAt

`func (o *OrmEntitlementCancellationRequest) SetLastUpdatedAt(v time.Time)`

SetLastUpdatedAt sets LastUpdatedAt field to given value.

### HasLastUpdatedAt

`func (o *OrmEntitlementCancellationRequest) HasLastUpdatedAt() bool`

HasLastUpdatedAt returns a boolean if a field has been set.

### GetOrganizationID

`func (o *OrmEntitlementCancellationRequest) GetOrganizationID() string`

GetOrganizationID returns the OrganizationID field if non-nil, zero value otherwise.

### GetOrganizationIDOk

`func (o *OrmEntitlementCancellationRequest) GetOrganizationIDOk() (*string, bool)`

GetOrganizationIDOk returns a tuple with the OrganizationID field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetOrganizationID

`func (o *OrmEntitlementCancellationRequest) SetOrganizationID(v string)`

SetOrganizationID sets OrganizationID field to given value.

### HasOrganizationID

`func (o *OrmEntitlementCancellationRequest) HasOrganizationID() bool`

HasOrganizationID returns a boolean if a field has been set.

### GetPartner

`func (o *OrmEntitlementCancellationRequest) GetPartner() string`

GetPartner returns the Partner field if non-nil, zero value otherwise.

### GetPartnerOk

`func (o *OrmEntitlementCancellationRequest) GetPartnerOk() (*string, bool)`

GetPartnerOk returns a tuple with the Partner field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPartner

`func (o *OrmEntitlementCancellationRequest) SetPartner(v string)`

SetPartner sets Partner field to given value.

### HasPartner

`func (o *OrmEntitlementCancellationRequest) HasPartner() bool`

HasPartner returns a boolean if a field has been set.

### GetStatus

`func (o *OrmEntitlementCancellationRequest) GetStatus() string`

GetStatus returns the Status field if non-nil, zero value otherwise.

### GetStatusOk

`func (o *OrmEntitlementCancellationRequest) GetStatusOk() (*string, bool)`

GetStatusOk returns a tuple with the Status field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetStatus

`func (o *OrmEntitlementCancellationRequest) SetStatus(v string)`

SetStatus sets Status field to given value.

### HasStatus

`func (o *OrmEntitlementCancellationRequest) HasStatus() bool`

HasStatus returns a boolean if a field has been set.

### GetStatusMessage

`func (o *OrmEntitlementCancellationRequest) GetStatusMessage() string`

GetStatusMessage returns the StatusMessage field if non-nil, zero value otherwise.

### GetStatusMessageOk

`func (o *OrmEntitlementCancellationRequest) GetStatusMessageOk() (*string, bool)`

GetStatusMessageOk returns a tuple with the StatusMessage field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetStatusMessage

`func (o *OrmEntitlementCancellationRequest) SetStatusMessage(v string)`

SetStatusMessage sets StatusMessage field to given value.

### HasStatusMessage

`func (o *OrmEntitlementCancellationRequest) HasStatusMessage() bool`

HasStatusMessage returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


