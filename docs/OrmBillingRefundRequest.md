# OrmBillingRefundRequest

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**CreatedBy** | Pointer to [**LastModifiedBy**](LastModifiedBy.md) | CreatedBy holds the value of the \&quot;created_by\&quot; field. | [optional] 
**CreationTime** | Pointer to **string** | CreationTime holds the value of the \&quot;creation_time\&quot; field. | [optional] 
**EntitlementID** | Pointer to **string** | EntitlementID holds the value of the \&quot;entitlement_id\&quot; field. | [optional] 
**ExternalRequestID** | Pointer to **string** | ExternalRequestID holds the value of the \&quot;external_request_id\&quot; field. | [optional] 
**Id** | Pointer to **string** | ID of the ent. | [optional] 
**Info** | Pointer to [**BillingRefundRequestInfo**](BillingRefundRequestInfo.md) | Info holds the value of the \&quot;info\&quot; field. | [optional] 
**LastUpdateTime** | Pointer to **string** | LastUpdateTime holds the value of the \&quot;last_update_time\&quot; field. | [optional] 
**OrganizationID** | Pointer to **string** | OrganizationID holds the value of the \&quot;organization_id\&quot; field. | [optional] 
**Partner** | Pointer to **string** | Partner holds the value of the \&quot;partner\&quot; field. | [optional] 
**Status** | Pointer to **string** | Status holds the value of the \&quot;status\&quot; field. | [optional] 
**StatusMessage** | Pointer to **string** | StatusMessage holds the value of the \&quot;status_message\&quot; field. | [optional] 

## Methods

### NewOrmBillingRefundRequest

`func NewOrmBillingRefundRequest() *OrmBillingRefundRequest`

NewOrmBillingRefundRequest instantiates a new OrmBillingRefundRequest object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewOrmBillingRefundRequestWithDefaults

`func NewOrmBillingRefundRequestWithDefaults() *OrmBillingRefundRequest`

NewOrmBillingRefundRequestWithDefaults instantiates a new OrmBillingRefundRequest object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetCreatedBy

`func (o *OrmBillingRefundRequest) GetCreatedBy() LastModifiedBy`

GetCreatedBy returns the CreatedBy field if non-nil, zero value otherwise.

### GetCreatedByOk

`func (o *OrmBillingRefundRequest) GetCreatedByOk() (*LastModifiedBy, bool)`

GetCreatedByOk returns a tuple with the CreatedBy field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCreatedBy

`func (o *OrmBillingRefundRequest) SetCreatedBy(v LastModifiedBy)`

SetCreatedBy sets CreatedBy field to given value.

### HasCreatedBy

`func (o *OrmBillingRefundRequest) HasCreatedBy() bool`

HasCreatedBy returns a boolean if a field has been set.

### GetCreationTime

`func (o *OrmBillingRefundRequest) GetCreationTime() string`

GetCreationTime returns the CreationTime field if non-nil, zero value otherwise.

### GetCreationTimeOk

`func (o *OrmBillingRefundRequest) GetCreationTimeOk() (*string, bool)`

GetCreationTimeOk returns a tuple with the CreationTime field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCreationTime

`func (o *OrmBillingRefundRequest) SetCreationTime(v string)`

SetCreationTime sets CreationTime field to given value.

### HasCreationTime

`func (o *OrmBillingRefundRequest) HasCreationTime() bool`

HasCreationTime returns a boolean if a field has been set.

### GetEntitlementID

`func (o *OrmBillingRefundRequest) GetEntitlementID() string`

GetEntitlementID returns the EntitlementID field if non-nil, zero value otherwise.

### GetEntitlementIDOk

`func (o *OrmBillingRefundRequest) GetEntitlementIDOk() (*string, bool)`

GetEntitlementIDOk returns a tuple with the EntitlementID field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetEntitlementID

`func (o *OrmBillingRefundRequest) SetEntitlementID(v string)`

SetEntitlementID sets EntitlementID field to given value.

### HasEntitlementID

`func (o *OrmBillingRefundRequest) HasEntitlementID() bool`

HasEntitlementID returns a boolean if a field has been set.

### GetExternalRequestID

`func (o *OrmBillingRefundRequest) GetExternalRequestID() string`

GetExternalRequestID returns the ExternalRequestID field if non-nil, zero value otherwise.

### GetExternalRequestIDOk

`func (o *OrmBillingRefundRequest) GetExternalRequestIDOk() (*string, bool)`

GetExternalRequestIDOk returns a tuple with the ExternalRequestID field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetExternalRequestID

`func (o *OrmBillingRefundRequest) SetExternalRequestID(v string)`

SetExternalRequestID sets ExternalRequestID field to given value.

### HasExternalRequestID

`func (o *OrmBillingRefundRequest) HasExternalRequestID() bool`

HasExternalRequestID returns a boolean if a field has been set.

### GetId

`func (o *OrmBillingRefundRequest) GetId() string`

GetId returns the Id field if non-nil, zero value otherwise.

### GetIdOk

`func (o *OrmBillingRefundRequest) GetIdOk() (*string, bool)`

GetIdOk returns a tuple with the Id field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetId

`func (o *OrmBillingRefundRequest) SetId(v string)`

SetId sets Id field to given value.

### HasId

`func (o *OrmBillingRefundRequest) HasId() bool`

HasId returns a boolean if a field has been set.

### GetInfo

`func (o *OrmBillingRefundRequest) GetInfo() BillingRefundRequestInfo`

GetInfo returns the Info field if non-nil, zero value otherwise.

### GetInfoOk

`func (o *OrmBillingRefundRequest) GetInfoOk() (*BillingRefundRequestInfo, bool)`

GetInfoOk returns a tuple with the Info field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetInfo

`func (o *OrmBillingRefundRequest) SetInfo(v BillingRefundRequestInfo)`

SetInfo sets Info field to given value.

### HasInfo

`func (o *OrmBillingRefundRequest) HasInfo() bool`

HasInfo returns a boolean if a field has been set.

### GetLastUpdateTime

`func (o *OrmBillingRefundRequest) GetLastUpdateTime() string`

GetLastUpdateTime returns the LastUpdateTime field if non-nil, zero value otherwise.

### GetLastUpdateTimeOk

`func (o *OrmBillingRefundRequest) GetLastUpdateTimeOk() (*string, bool)`

GetLastUpdateTimeOk returns a tuple with the LastUpdateTime field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLastUpdateTime

`func (o *OrmBillingRefundRequest) SetLastUpdateTime(v string)`

SetLastUpdateTime sets LastUpdateTime field to given value.

### HasLastUpdateTime

`func (o *OrmBillingRefundRequest) HasLastUpdateTime() bool`

HasLastUpdateTime returns a boolean if a field has been set.

### GetOrganizationID

`func (o *OrmBillingRefundRequest) GetOrganizationID() string`

GetOrganizationID returns the OrganizationID field if non-nil, zero value otherwise.

### GetOrganizationIDOk

`func (o *OrmBillingRefundRequest) GetOrganizationIDOk() (*string, bool)`

GetOrganizationIDOk returns a tuple with the OrganizationID field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetOrganizationID

`func (o *OrmBillingRefundRequest) SetOrganizationID(v string)`

SetOrganizationID sets OrganizationID field to given value.

### HasOrganizationID

`func (o *OrmBillingRefundRequest) HasOrganizationID() bool`

HasOrganizationID returns a boolean if a field has been set.

### GetPartner

`func (o *OrmBillingRefundRequest) GetPartner() string`

GetPartner returns the Partner field if non-nil, zero value otherwise.

### GetPartnerOk

`func (o *OrmBillingRefundRequest) GetPartnerOk() (*string, bool)`

GetPartnerOk returns a tuple with the Partner field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPartner

`func (o *OrmBillingRefundRequest) SetPartner(v string)`

SetPartner sets Partner field to given value.

### HasPartner

`func (o *OrmBillingRefundRequest) HasPartner() bool`

HasPartner returns a boolean if a field has been set.

### GetStatus

`func (o *OrmBillingRefundRequest) GetStatus() string`

GetStatus returns the Status field if non-nil, zero value otherwise.

### GetStatusOk

`func (o *OrmBillingRefundRequest) GetStatusOk() (*string, bool)`

GetStatusOk returns a tuple with the Status field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetStatus

`func (o *OrmBillingRefundRequest) SetStatus(v string)`

SetStatus sets Status field to given value.

### HasStatus

`func (o *OrmBillingRefundRequest) HasStatus() bool`

HasStatus returns a boolean if a field has been set.

### GetStatusMessage

`func (o *OrmBillingRefundRequest) GetStatusMessage() string`

GetStatusMessage returns the StatusMessage field if non-nil, zero value otherwise.

### GetStatusMessageOk

`func (o *OrmBillingRefundRequest) GetStatusMessageOk() (*string, bool)`

GetStatusMessageOk returns a tuple with the StatusMessage field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetStatusMessage

`func (o *OrmBillingRefundRequest) SetStatusMessage(v string)`

SetStatusMessage sets StatusMessage field to given value.

### HasStatusMessage

`func (o *OrmBillingRefundRequest) HasStatusMessage() bool`

HasStatusMessage returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


