# OrmWorkloadEntitlement

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**BuyerID** | Pointer to **string** | BuyerID holds the value of the \&quot;buyer_id\&quot; field. | [optional] 
**CreationTime** | Pointer to **time.Time** | CreationTime holds the value of the \&quot;creation_time\&quot; field. | [optional] 
**EndTime** | Pointer to **time.Time** | EndTime holds the value of the \&quot;end_time\&quot; field. | [optional] 
**EntitlementTermID** | Pointer to **string** | EntitlementTermID holds the value of the \&quot;entitlement_term_id\&quot; field. | [optional] 
**ExternalBuyerID** | Pointer to **string** | ExternalBuyerID holds the value of the \&quot;external_buyer_id\&quot; field. | [optional] 
**ExternalID** | Pointer to **string** | ExternalID holds the value of the \&quot;external_id\&quot; field. | [optional] 
**ExternalProductID** | Pointer to **string** | ExternalProductID holds the value of the \&quot;external_product_id\&quot; field. | [optional] 
**ExternalStatus** | Pointer to **string** | ExternalStatus holds the value of the \&quot;external_status\&quot; field. | [optional] 
**Id** | Pointer to **string** | ID of the ent. | [optional] 
**Info** | Pointer to [**EntitlementInfo**](EntitlementInfo.md) | Info holds the value of the \&quot;info\&quot; field. | [optional] 
**LastUpdateTime** | Pointer to **time.Time** | LastUpdateTime holds the value of the \&quot;last_update_time\&quot; field. | [optional] 
**MetaInfo** | Pointer to [**WorkloadMetaInfo**](WorkloadMetaInfo.md) | MetaInfo holds the value of the \&quot;meta_info\&quot; field. | [optional] 
**Name** | Pointer to **string** | Name holds the value of the \&quot;name\&quot; field. | [optional] 
**OfferID** | Pointer to **string** | OfferID holds the value of the \&quot;offer_id\&quot; field. | [optional] 
**OrganizationID** | Pointer to **string** | OrganizationID holds the value of the \&quot;organization_id\&quot; field. | [optional] 
**Partner** | Pointer to **string** | Partner holds the value of the \&quot;partner\&quot; field. | [optional] 
**PartnerID** | Pointer to **string** | PartnerID holds the value of the \&quot;partner_id\&quot; field. | [optional] 
**ProductID** | Pointer to **string** | ProductID holds the value of the \&quot;product_id\&quot; field. | [optional] 
**Service** | Pointer to **string** | Service holds the value of the \&quot;service\&quot; field. | [optional] 
**StartTime** | Pointer to **time.Time** | StartTime holds the value of the \&quot;start_time\&quot; field. | [optional] 
**Status** | Pointer to **string** | Status holds the value of the \&quot;status\&quot; field. | [optional] 
**Tags** | Pointer to **[]string** | Tag names, sorted A to Z. Absent when the record has no tags. | [optional] 
**Type** | Pointer to **string** | Type holds the value of the \&quot;type\&quot; field. | [optional] 

## Methods

### NewOrmWorkloadEntitlement

`func NewOrmWorkloadEntitlement() *OrmWorkloadEntitlement`

NewOrmWorkloadEntitlement instantiates a new OrmWorkloadEntitlement object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewOrmWorkloadEntitlementWithDefaults

`func NewOrmWorkloadEntitlementWithDefaults() *OrmWorkloadEntitlement`

NewOrmWorkloadEntitlementWithDefaults instantiates a new OrmWorkloadEntitlement object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetBuyerID

`func (o *OrmWorkloadEntitlement) GetBuyerID() string`

GetBuyerID returns the BuyerID field if non-nil, zero value otherwise.

### GetBuyerIDOk

`func (o *OrmWorkloadEntitlement) GetBuyerIDOk() (*string, bool)`

GetBuyerIDOk returns a tuple with the BuyerID field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetBuyerID

`func (o *OrmWorkloadEntitlement) SetBuyerID(v string)`

SetBuyerID sets BuyerID field to given value.

### HasBuyerID

`func (o *OrmWorkloadEntitlement) HasBuyerID() bool`

HasBuyerID returns a boolean if a field has been set.

### GetCreationTime

`func (o *OrmWorkloadEntitlement) GetCreationTime() time.Time`

GetCreationTime returns the CreationTime field if non-nil, zero value otherwise.

### GetCreationTimeOk

`func (o *OrmWorkloadEntitlement) GetCreationTimeOk() (*time.Time, bool)`

GetCreationTimeOk returns a tuple with the CreationTime field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCreationTime

`func (o *OrmWorkloadEntitlement) SetCreationTime(v time.Time)`

SetCreationTime sets CreationTime field to given value.

### HasCreationTime

`func (o *OrmWorkloadEntitlement) HasCreationTime() bool`

HasCreationTime returns a boolean if a field has been set.

### GetEndTime

`func (o *OrmWorkloadEntitlement) GetEndTime() time.Time`

GetEndTime returns the EndTime field if non-nil, zero value otherwise.

### GetEndTimeOk

`func (o *OrmWorkloadEntitlement) GetEndTimeOk() (*time.Time, bool)`

GetEndTimeOk returns a tuple with the EndTime field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetEndTime

`func (o *OrmWorkloadEntitlement) SetEndTime(v time.Time)`

SetEndTime sets EndTime field to given value.

### HasEndTime

`func (o *OrmWorkloadEntitlement) HasEndTime() bool`

HasEndTime returns a boolean if a field has been set.

### GetEntitlementTermID

`func (o *OrmWorkloadEntitlement) GetEntitlementTermID() string`

GetEntitlementTermID returns the EntitlementTermID field if non-nil, zero value otherwise.

### GetEntitlementTermIDOk

`func (o *OrmWorkloadEntitlement) GetEntitlementTermIDOk() (*string, bool)`

GetEntitlementTermIDOk returns a tuple with the EntitlementTermID field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetEntitlementTermID

`func (o *OrmWorkloadEntitlement) SetEntitlementTermID(v string)`

SetEntitlementTermID sets EntitlementTermID field to given value.

### HasEntitlementTermID

`func (o *OrmWorkloadEntitlement) HasEntitlementTermID() bool`

HasEntitlementTermID returns a boolean if a field has been set.

### GetExternalBuyerID

`func (o *OrmWorkloadEntitlement) GetExternalBuyerID() string`

GetExternalBuyerID returns the ExternalBuyerID field if non-nil, zero value otherwise.

### GetExternalBuyerIDOk

`func (o *OrmWorkloadEntitlement) GetExternalBuyerIDOk() (*string, bool)`

GetExternalBuyerIDOk returns a tuple with the ExternalBuyerID field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetExternalBuyerID

`func (o *OrmWorkloadEntitlement) SetExternalBuyerID(v string)`

SetExternalBuyerID sets ExternalBuyerID field to given value.

### HasExternalBuyerID

`func (o *OrmWorkloadEntitlement) HasExternalBuyerID() bool`

HasExternalBuyerID returns a boolean if a field has been set.

### GetExternalID

`func (o *OrmWorkloadEntitlement) GetExternalID() string`

GetExternalID returns the ExternalID field if non-nil, zero value otherwise.

### GetExternalIDOk

`func (o *OrmWorkloadEntitlement) GetExternalIDOk() (*string, bool)`

GetExternalIDOk returns a tuple with the ExternalID field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetExternalID

`func (o *OrmWorkloadEntitlement) SetExternalID(v string)`

SetExternalID sets ExternalID field to given value.

### HasExternalID

`func (o *OrmWorkloadEntitlement) HasExternalID() bool`

HasExternalID returns a boolean if a field has been set.

### GetExternalProductID

`func (o *OrmWorkloadEntitlement) GetExternalProductID() string`

GetExternalProductID returns the ExternalProductID field if non-nil, zero value otherwise.

### GetExternalProductIDOk

`func (o *OrmWorkloadEntitlement) GetExternalProductIDOk() (*string, bool)`

GetExternalProductIDOk returns a tuple with the ExternalProductID field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetExternalProductID

`func (o *OrmWorkloadEntitlement) SetExternalProductID(v string)`

SetExternalProductID sets ExternalProductID field to given value.

### HasExternalProductID

`func (o *OrmWorkloadEntitlement) HasExternalProductID() bool`

HasExternalProductID returns a boolean if a field has been set.

### GetExternalStatus

`func (o *OrmWorkloadEntitlement) GetExternalStatus() string`

GetExternalStatus returns the ExternalStatus field if non-nil, zero value otherwise.

### GetExternalStatusOk

`func (o *OrmWorkloadEntitlement) GetExternalStatusOk() (*string, bool)`

GetExternalStatusOk returns a tuple with the ExternalStatus field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetExternalStatus

`func (o *OrmWorkloadEntitlement) SetExternalStatus(v string)`

SetExternalStatus sets ExternalStatus field to given value.

### HasExternalStatus

`func (o *OrmWorkloadEntitlement) HasExternalStatus() bool`

HasExternalStatus returns a boolean if a field has been set.

### GetId

`func (o *OrmWorkloadEntitlement) GetId() string`

GetId returns the Id field if non-nil, zero value otherwise.

### GetIdOk

`func (o *OrmWorkloadEntitlement) GetIdOk() (*string, bool)`

GetIdOk returns a tuple with the Id field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetId

`func (o *OrmWorkloadEntitlement) SetId(v string)`

SetId sets Id field to given value.

### HasId

`func (o *OrmWorkloadEntitlement) HasId() bool`

HasId returns a boolean if a field has been set.

### GetInfo

`func (o *OrmWorkloadEntitlement) GetInfo() EntitlementInfo`

GetInfo returns the Info field if non-nil, zero value otherwise.

### GetInfoOk

`func (o *OrmWorkloadEntitlement) GetInfoOk() (*EntitlementInfo, bool)`

GetInfoOk returns a tuple with the Info field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetInfo

`func (o *OrmWorkloadEntitlement) SetInfo(v EntitlementInfo)`

SetInfo sets Info field to given value.

### HasInfo

`func (o *OrmWorkloadEntitlement) HasInfo() bool`

HasInfo returns a boolean if a field has been set.

### GetLastUpdateTime

`func (o *OrmWorkloadEntitlement) GetLastUpdateTime() time.Time`

GetLastUpdateTime returns the LastUpdateTime field if non-nil, zero value otherwise.

### GetLastUpdateTimeOk

`func (o *OrmWorkloadEntitlement) GetLastUpdateTimeOk() (*time.Time, bool)`

GetLastUpdateTimeOk returns a tuple with the LastUpdateTime field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLastUpdateTime

`func (o *OrmWorkloadEntitlement) SetLastUpdateTime(v time.Time)`

SetLastUpdateTime sets LastUpdateTime field to given value.

### HasLastUpdateTime

`func (o *OrmWorkloadEntitlement) HasLastUpdateTime() bool`

HasLastUpdateTime returns a boolean if a field has been set.

### GetMetaInfo

`func (o *OrmWorkloadEntitlement) GetMetaInfo() WorkloadMetaInfo`

GetMetaInfo returns the MetaInfo field if non-nil, zero value otherwise.

### GetMetaInfoOk

`func (o *OrmWorkloadEntitlement) GetMetaInfoOk() (*WorkloadMetaInfo, bool)`

GetMetaInfoOk returns a tuple with the MetaInfo field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMetaInfo

`func (o *OrmWorkloadEntitlement) SetMetaInfo(v WorkloadMetaInfo)`

SetMetaInfo sets MetaInfo field to given value.

### HasMetaInfo

`func (o *OrmWorkloadEntitlement) HasMetaInfo() bool`

HasMetaInfo returns a boolean if a field has been set.

### GetName

`func (o *OrmWorkloadEntitlement) GetName() string`

GetName returns the Name field if non-nil, zero value otherwise.

### GetNameOk

`func (o *OrmWorkloadEntitlement) GetNameOk() (*string, bool)`

GetNameOk returns a tuple with the Name field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetName

`func (o *OrmWorkloadEntitlement) SetName(v string)`

SetName sets Name field to given value.

### HasName

`func (o *OrmWorkloadEntitlement) HasName() bool`

HasName returns a boolean if a field has been set.

### GetOfferID

`func (o *OrmWorkloadEntitlement) GetOfferID() string`

GetOfferID returns the OfferID field if non-nil, zero value otherwise.

### GetOfferIDOk

`func (o *OrmWorkloadEntitlement) GetOfferIDOk() (*string, bool)`

GetOfferIDOk returns a tuple with the OfferID field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetOfferID

`func (o *OrmWorkloadEntitlement) SetOfferID(v string)`

SetOfferID sets OfferID field to given value.

### HasOfferID

`func (o *OrmWorkloadEntitlement) HasOfferID() bool`

HasOfferID returns a boolean if a field has been set.

### GetOrganizationID

`func (o *OrmWorkloadEntitlement) GetOrganizationID() string`

GetOrganizationID returns the OrganizationID field if non-nil, zero value otherwise.

### GetOrganizationIDOk

`func (o *OrmWorkloadEntitlement) GetOrganizationIDOk() (*string, bool)`

GetOrganizationIDOk returns a tuple with the OrganizationID field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetOrganizationID

`func (o *OrmWorkloadEntitlement) SetOrganizationID(v string)`

SetOrganizationID sets OrganizationID field to given value.

### HasOrganizationID

`func (o *OrmWorkloadEntitlement) HasOrganizationID() bool`

HasOrganizationID returns a boolean if a field has been set.

### GetPartner

`func (o *OrmWorkloadEntitlement) GetPartner() string`

GetPartner returns the Partner field if non-nil, zero value otherwise.

### GetPartnerOk

`func (o *OrmWorkloadEntitlement) GetPartnerOk() (*string, bool)`

GetPartnerOk returns a tuple with the Partner field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPartner

`func (o *OrmWorkloadEntitlement) SetPartner(v string)`

SetPartner sets Partner field to given value.

### HasPartner

`func (o *OrmWorkloadEntitlement) HasPartner() bool`

HasPartner returns a boolean if a field has been set.

### GetPartnerID

`func (o *OrmWorkloadEntitlement) GetPartnerID() string`

GetPartnerID returns the PartnerID field if non-nil, zero value otherwise.

### GetPartnerIDOk

`func (o *OrmWorkloadEntitlement) GetPartnerIDOk() (*string, bool)`

GetPartnerIDOk returns a tuple with the PartnerID field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPartnerID

`func (o *OrmWorkloadEntitlement) SetPartnerID(v string)`

SetPartnerID sets PartnerID field to given value.

### HasPartnerID

`func (o *OrmWorkloadEntitlement) HasPartnerID() bool`

HasPartnerID returns a boolean if a field has been set.

### GetProductID

`func (o *OrmWorkloadEntitlement) GetProductID() string`

GetProductID returns the ProductID field if non-nil, zero value otherwise.

### GetProductIDOk

`func (o *OrmWorkloadEntitlement) GetProductIDOk() (*string, bool)`

GetProductIDOk returns a tuple with the ProductID field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetProductID

`func (o *OrmWorkloadEntitlement) SetProductID(v string)`

SetProductID sets ProductID field to given value.

### HasProductID

`func (o *OrmWorkloadEntitlement) HasProductID() bool`

HasProductID returns a boolean if a field has been set.

### GetService

`func (o *OrmWorkloadEntitlement) GetService() string`

GetService returns the Service field if non-nil, zero value otherwise.

### GetServiceOk

`func (o *OrmWorkloadEntitlement) GetServiceOk() (*string, bool)`

GetServiceOk returns a tuple with the Service field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetService

`func (o *OrmWorkloadEntitlement) SetService(v string)`

SetService sets Service field to given value.

### HasService

`func (o *OrmWorkloadEntitlement) HasService() bool`

HasService returns a boolean if a field has been set.

### GetStartTime

`func (o *OrmWorkloadEntitlement) GetStartTime() time.Time`

GetStartTime returns the StartTime field if non-nil, zero value otherwise.

### GetStartTimeOk

`func (o *OrmWorkloadEntitlement) GetStartTimeOk() (*time.Time, bool)`

GetStartTimeOk returns a tuple with the StartTime field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetStartTime

`func (o *OrmWorkloadEntitlement) SetStartTime(v time.Time)`

SetStartTime sets StartTime field to given value.

### HasStartTime

`func (o *OrmWorkloadEntitlement) HasStartTime() bool`

HasStartTime returns a boolean if a field has been set.

### GetStatus

`func (o *OrmWorkloadEntitlement) GetStatus() string`

GetStatus returns the Status field if non-nil, zero value otherwise.

### GetStatusOk

`func (o *OrmWorkloadEntitlement) GetStatusOk() (*string, bool)`

GetStatusOk returns a tuple with the Status field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetStatus

`func (o *OrmWorkloadEntitlement) SetStatus(v string)`

SetStatus sets Status field to given value.

### HasStatus

`func (o *OrmWorkloadEntitlement) HasStatus() bool`

HasStatus returns a boolean if a field has been set.

### GetTags

`func (o *OrmWorkloadEntitlement) GetTags() []string`

GetTags returns the Tags field if non-nil, zero value otherwise.

### GetTagsOk

`func (o *OrmWorkloadEntitlement) GetTagsOk() (*[]string, bool)`

GetTagsOk returns a tuple with the Tags field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTags

`func (o *OrmWorkloadEntitlement) SetTags(v []string)`

SetTags sets Tags field to given value.

### HasTags

`func (o *OrmWorkloadEntitlement) HasTags() bool`

HasTags returns a boolean if a field has been set.

### GetType

`func (o *OrmWorkloadEntitlement) GetType() string`

GetType returns the Type field if non-nil, zero value otherwise.

### GetTypeOk

`func (o *OrmWorkloadEntitlement) GetTypeOk() (*string, bool)`

GetTypeOk returns a tuple with the Type field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetType

`func (o *OrmWorkloadEntitlement) SetType(v string)`

SetType sets Type field to given value.

### HasType

`func (o *OrmWorkloadEntitlement) HasType() bool`

HasType returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


