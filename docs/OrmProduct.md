# OrmProduct

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**CreatedBy** | Pointer to **string** | CreatedBy holds the value of the \&quot;created_by\&quot; field. | [optional] 
**CreationTime** | Pointer to **time.Time** | CreationTime holds the value of the \&quot;creation_time\&quot; field. | [optional] 
**ExternalID** | Pointer to **string** | ExternalID holds the value of the \&quot;external_id\&quot; field. | [optional] 
**FulfillmentUrl** | Pointer to **string** | FulfillmentURL holds the value of the \&quot;fulfillment_url\&quot; field. | [optional] 
**Id** | Pointer to **string** | ID of the ent. | [optional] 
**Info** | Pointer to [**ProductInfo**](ProductInfo.md) | Info holds the value of the \&quot;info\&quot; field. | [optional] 
**LastUpdateTime** | Pointer to **time.Time** | LastUpdateTime holds the value of the \&quot;last_update_time\&quot; field. | [optional] 
**LastUpdatedBy** | Pointer to **string** | LastUpdatedBy holds the value of the \&quot;last_updated_by\&quot; field. | [optional] 
**MetaInfo** | Pointer to [**WorkloadMetaInfo**](WorkloadMetaInfo.md) | MetaInfo holds the value of the \&quot;meta_info\&quot; field. | [optional] 
**Name** | Pointer to **string** | Name holds the value of the \&quot;name\&quot; field. | [optional] 
**OrganizationID** | Pointer to **string** | OrganizationID holds the value of the \&quot;organization_id\&quot; field. | [optional] 
**Partner** | Pointer to **string** | Partner holds the value of the \&quot;partner\&quot; field. | [optional] 
**PartnerID** | Pointer to **string** | PartnerID holds the value of the \&quot;partner_id\&quot; field. | [optional] 
**ProductType** | Pointer to [**ProductProductType**](ProductProductType.md) | ProductType holds the value of the \&quot;product_type\&quot; field. | [optional] 
**SellerID** | Pointer to **string** | SellerID holds the value of the \&quot;seller_id\&quot; field. | [optional] 
**Service** | Pointer to **string** | Service holds the value of the \&quot;service\&quot; field. | [optional] 
**Status** | Pointer to **string** | Status holds the value of the \&quot;status\&quot; field. | [optional] 

## Methods

### NewOrmProduct

`func NewOrmProduct() *OrmProduct`

NewOrmProduct instantiates a new OrmProduct object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewOrmProductWithDefaults

`func NewOrmProductWithDefaults() *OrmProduct`

NewOrmProductWithDefaults instantiates a new OrmProduct object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetCreatedBy

`func (o *OrmProduct) GetCreatedBy() string`

GetCreatedBy returns the CreatedBy field if non-nil, zero value otherwise.

### GetCreatedByOk

`func (o *OrmProduct) GetCreatedByOk() (*string, bool)`

GetCreatedByOk returns a tuple with the CreatedBy field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCreatedBy

`func (o *OrmProduct) SetCreatedBy(v string)`

SetCreatedBy sets CreatedBy field to given value.

### HasCreatedBy

`func (o *OrmProduct) HasCreatedBy() bool`

HasCreatedBy returns a boolean if a field has been set.

### GetCreationTime

`func (o *OrmProduct) GetCreationTime() time.Time`

GetCreationTime returns the CreationTime field if non-nil, zero value otherwise.

### GetCreationTimeOk

`func (o *OrmProduct) GetCreationTimeOk() (*time.Time, bool)`

GetCreationTimeOk returns a tuple with the CreationTime field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCreationTime

`func (o *OrmProduct) SetCreationTime(v time.Time)`

SetCreationTime sets CreationTime field to given value.

### HasCreationTime

`func (o *OrmProduct) HasCreationTime() bool`

HasCreationTime returns a boolean if a field has been set.

### GetExternalID

`func (o *OrmProduct) GetExternalID() string`

GetExternalID returns the ExternalID field if non-nil, zero value otherwise.

### GetExternalIDOk

`func (o *OrmProduct) GetExternalIDOk() (*string, bool)`

GetExternalIDOk returns a tuple with the ExternalID field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetExternalID

`func (o *OrmProduct) SetExternalID(v string)`

SetExternalID sets ExternalID field to given value.

### HasExternalID

`func (o *OrmProduct) HasExternalID() bool`

HasExternalID returns a boolean if a field has been set.

### GetFulfillmentUrl

`func (o *OrmProduct) GetFulfillmentUrl() string`

GetFulfillmentUrl returns the FulfillmentUrl field if non-nil, zero value otherwise.

### GetFulfillmentUrlOk

`func (o *OrmProduct) GetFulfillmentUrlOk() (*string, bool)`

GetFulfillmentUrlOk returns a tuple with the FulfillmentUrl field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetFulfillmentUrl

`func (o *OrmProduct) SetFulfillmentUrl(v string)`

SetFulfillmentUrl sets FulfillmentUrl field to given value.

### HasFulfillmentUrl

`func (o *OrmProduct) HasFulfillmentUrl() bool`

HasFulfillmentUrl returns a boolean if a field has been set.

### GetId

`func (o *OrmProduct) GetId() string`

GetId returns the Id field if non-nil, zero value otherwise.

### GetIdOk

`func (o *OrmProduct) GetIdOk() (*string, bool)`

GetIdOk returns a tuple with the Id field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetId

`func (o *OrmProduct) SetId(v string)`

SetId sets Id field to given value.

### HasId

`func (o *OrmProduct) HasId() bool`

HasId returns a boolean if a field has been set.

### GetInfo

`func (o *OrmProduct) GetInfo() ProductInfo`

GetInfo returns the Info field if non-nil, zero value otherwise.

### GetInfoOk

`func (o *OrmProduct) GetInfoOk() (*ProductInfo, bool)`

GetInfoOk returns a tuple with the Info field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetInfo

`func (o *OrmProduct) SetInfo(v ProductInfo)`

SetInfo sets Info field to given value.

### HasInfo

`func (o *OrmProduct) HasInfo() bool`

HasInfo returns a boolean if a field has been set.

### GetLastUpdateTime

`func (o *OrmProduct) GetLastUpdateTime() time.Time`

GetLastUpdateTime returns the LastUpdateTime field if non-nil, zero value otherwise.

### GetLastUpdateTimeOk

`func (o *OrmProduct) GetLastUpdateTimeOk() (*time.Time, bool)`

GetLastUpdateTimeOk returns a tuple with the LastUpdateTime field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLastUpdateTime

`func (o *OrmProduct) SetLastUpdateTime(v time.Time)`

SetLastUpdateTime sets LastUpdateTime field to given value.

### HasLastUpdateTime

`func (o *OrmProduct) HasLastUpdateTime() bool`

HasLastUpdateTime returns a boolean if a field has been set.

### GetLastUpdatedBy

`func (o *OrmProduct) GetLastUpdatedBy() string`

GetLastUpdatedBy returns the LastUpdatedBy field if non-nil, zero value otherwise.

### GetLastUpdatedByOk

`func (o *OrmProduct) GetLastUpdatedByOk() (*string, bool)`

GetLastUpdatedByOk returns a tuple with the LastUpdatedBy field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLastUpdatedBy

`func (o *OrmProduct) SetLastUpdatedBy(v string)`

SetLastUpdatedBy sets LastUpdatedBy field to given value.

### HasLastUpdatedBy

`func (o *OrmProduct) HasLastUpdatedBy() bool`

HasLastUpdatedBy returns a boolean if a field has been set.

### GetMetaInfo

`func (o *OrmProduct) GetMetaInfo() WorkloadMetaInfo`

GetMetaInfo returns the MetaInfo field if non-nil, zero value otherwise.

### GetMetaInfoOk

`func (o *OrmProduct) GetMetaInfoOk() (*WorkloadMetaInfo, bool)`

GetMetaInfoOk returns a tuple with the MetaInfo field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMetaInfo

`func (o *OrmProduct) SetMetaInfo(v WorkloadMetaInfo)`

SetMetaInfo sets MetaInfo field to given value.

### HasMetaInfo

`func (o *OrmProduct) HasMetaInfo() bool`

HasMetaInfo returns a boolean if a field has been set.

### GetName

`func (o *OrmProduct) GetName() string`

GetName returns the Name field if non-nil, zero value otherwise.

### GetNameOk

`func (o *OrmProduct) GetNameOk() (*string, bool)`

GetNameOk returns a tuple with the Name field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetName

`func (o *OrmProduct) SetName(v string)`

SetName sets Name field to given value.

### HasName

`func (o *OrmProduct) HasName() bool`

HasName returns a boolean if a field has been set.

### GetOrganizationID

`func (o *OrmProduct) GetOrganizationID() string`

GetOrganizationID returns the OrganizationID field if non-nil, zero value otherwise.

### GetOrganizationIDOk

`func (o *OrmProduct) GetOrganizationIDOk() (*string, bool)`

GetOrganizationIDOk returns a tuple with the OrganizationID field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetOrganizationID

`func (o *OrmProduct) SetOrganizationID(v string)`

SetOrganizationID sets OrganizationID field to given value.

### HasOrganizationID

`func (o *OrmProduct) HasOrganizationID() bool`

HasOrganizationID returns a boolean if a field has been set.

### GetPartner

`func (o *OrmProduct) GetPartner() string`

GetPartner returns the Partner field if non-nil, zero value otherwise.

### GetPartnerOk

`func (o *OrmProduct) GetPartnerOk() (*string, bool)`

GetPartnerOk returns a tuple with the Partner field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPartner

`func (o *OrmProduct) SetPartner(v string)`

SetPartner sets Partner field to given value.

### HasPartner

`func (o *OrmProduct) HasPartner() bool`

HasPartner returns a boolean if a field has been set.

### GetPartnerID

`func (o *OrmProduct) GetPartnerID() string`

GetPartnerID returns the PartnerID field if non-nil, zero value otherwise.

### GetPartnerIDOk

`func (o *OrmProduct) GetPartnerIDOk() (*string, bool)`

GetPartnerIDOk returns a tuple with the PartnerID field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPartnerID

`func (o *OrmProduct) SetPartnerID(v string)`

SetPartnerID sets PartnerID field to given value.

### HasPartnerID

`func (o *OrmProduct) HasPartnerID() bool`

HasPartnerID returns a boolean if a field has been set.

### GetProductType

`func (o *OrmProduct) GetProductType() ProductProductType`

GetProductType returns the ProductType field if non-nil, zero value otherwise.

### GetProductTypeOk

`func (o *OrmProduct) GetProductTypeOk() (*ProductProductType, bool)`

GetProductTypeOk returns a tuple with the ProductType field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetProductType

`func (o *OrmProduct) SetProductType(v ProductProductType)`

SetProductType sets ProductType field to given value.

### HasProductType

`func (o *OrmProduct) HasProductType() bool`

HasProductType returns a boolean if a field has been set.

### GetSellerID

`func (o *OrmProduct) GetSellerID() string`

GetSellerID returns the SellerID field if non-nil, zero value otherwise.

### GetSellerIDOk

`func (o *OrmProduct) GetSellerIDOk() (*string, bool)`

GetSellerIDOk returns a tuple with the SellerID field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSellerID

`func (o *OrmProduct) SetSellerID(v string)`

SetSellerID sets SellerID field to given value.

### HasSellerID

`func (o *OrmProduct) HasSellerID() bool`

HasSellerID returns a boolean if a field has been set.

### GetService

`func (o *OrmProduct) GetService() string`

GetService returns the Service field if non-nil, zero value otherwise.

### GetServiceOk

`func (o *OrmProduct) GetServiceOk() (*string, bool)`

GetServiceOk returns a tuple with the Service field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetService

`func (o *OrmProduct) SetService(v string)`

SetService sets Service field to given value.

### HasService

`func (o *OrmProduct) HasService() bool`

HasService returns a boolean if a field has been set.

### GetStatus

`func (o *OrmProduct) GetStatus() string`

GetStatus returns the Status field if non-nil, zero value otherwise.

### GetStatusOk

`func (o *OrmProduct) GetStatusOk() (*string, bool)`

GetStatusOk returns a tuple with the Status field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetStatus

`func (o *OrmProduct) SetStatus(v string)`

SetStatus sets Status field to given value.

### HasStatus

`func (o *OrmProduct) HasStatus() bool`

HasStatus returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


