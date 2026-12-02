# OrmWorkloadOffer

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**BuyerID** | Pointer to **string** | BuyerID holds the value of the \&quot;buyer_id\&quot; field. | [optional] 
**ChannelType** | Pointer to **string** | ChannelType holds the value of the \&quot;channel_type\&quot; field. | [optional] 
**ContactIds** | Pointer to **[]string** | ContactIds holds the value of the \&quot;contact_ids\&quot; field. | [optional] 
**CreatedBy** | Pointer to **string** | CreatedBy holds the value of the \&quot;created_by\&quot; field. | [optional] 
**CreationTime** | Pointer to **time.Time** | CreationTime holds the value of the \&quot;creation_time\&quot; field. | [optional] 
**EndTime** | Pointer to **time.Time** | EndTime holds the value of the \&quot;end_time\&quot; field. | [optional] 
**ExpireTime** | Pointer to **time.Time** | ExpireTime holds the value of the \&quot;expire_time\&quot; field. | [optional] 
**ExternalID** | Pointer to **string** | ExternalID holds the value of the \&quot;external_id\&quot; field. | [optional] 
**ExternalStatus** | Pointer to **string** | ExternalStatus holds the value of the \&quot;external_status\&quot; field. | [optional] 
**Id** | Pointer to **string** | ID of the ent. | [optional] 
**Info** | Pointer to [**OfferInfo**](OfferInfo.md) | Info holds the value of the \&quot;info\&quot; field. | [optional] 
**LastUpdateTime** | Pointer to **time.Time** | LastUpdateTime holds the value of the \&quot;last_update_time\&quot; field. | [optional] 
**LastUpdatedBy** | Pointer to **string** | LastUpdatedBy holds the value of the \&quot;last_updated_by\&quot; field. | [optional] 
**MetaInfo** | Pointer to [**WorkloadMetaInfo**](WorkloadMetaInfo.md) | MetaInfo holds the value of the \&quot;meta_info\&quot; field. | [optional] 
**Name** | Pointer to **string** | Name holds the value of the \&quot;name\&quot; field. | [optional] 
**OfferType** | Pointer to **string** | OfferType holds the value of the \&quot;offer_type\&quot; field. | [optional] 
**OrganizationID** | Pointer to **string** | OrganizationID holds the value of the \&quot;organization_id\&quot; field. | [optional] 
**Partner** | Pointer to **string** | Partner holds the value of the \&quot;partner\&quot; field. | [optional] 
**PartnerID** | Pointer to **string** | PartnerID holds the value of the \&quot;partner_id\&quot; field. | [optional] 
**PricingType** | Pointer to **string** | PricingType holds the value of the \&quot;pricing_type\&quot; field. | [optional] 
**ProductID** | Pointer to **string** | ProductID holds the value of the \&quot;product_id\&quot; field. | [optional] 
**ProductType** | Pointer to **string** | ProductType holds the value of the \&quot;product_type\&quot; field. | [optional] 
**Service** | Pointer to **string** | Service holds the value of the \&quot;service\&quot; field. | [optional] 
**Status** | Pointer to **string** | Status holds the value of the \&quot;status\&quot; field. | [optional] 
**SubStatus** | Pointer to **string** | SubStatus holds the value of the \&quot;sub_status\&quot; field. | [optional] 
**Tags** | Pointer to **[]string** | Tag names, sorted A to Z. Absent when the record has no tags. | [optional] 

## Methods

### NewOrmWorkloadOffer

`func NewOrmWorkloadOffer() *OrmWorkloadOffer`

NewOrmWorkloadOffer instantiates a new OrmWorkloadOffer object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewOrmWorkloadOfferWithDefaults

`func NewOrmWorkloadOfferWithDefaults() *OrmWorkloadOffer`

NewOrmWorkloadOfferWithDefaults instantiates a new OrmWorkloadOffer object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetBuyerID

`func (o *OrmWorkloadOffer) GetBuyerID() string`

GetBuyerID returns the BuyerID field if non-nil, zero value otherwise.

### GetBuyerIDOk

`func (o *OrmWorkloadOffer) GetBuyerIDOk() (*string, bool)`

GetBuyerIDOk returns a tuple with the BuyerID field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetBuyerID

`func (o *OrmWorkloadOffer) SetBuyerID(v string)`

SetBuyerID sets BuyerID field to given value.

### HasBuyerID

`func (o *OrmWorkloadOffer) HasBuyerID() bool`

HasBuyerID returns a boolean if a field has been set.

### GetChannelType

`func (o *OrmWorkloadOffer) GetChannelType() string`

GetChannelType returns the ChannelType field if non-nil, zero value otherwise.

### GetChannelTypeOk

`func (o *OrmWorkloadOffer) GetChannelTypeOk() (*string, bool)`

GetChannelTypeOk returns a tuple with the ChannelType field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetChannelType

`func (o *OrmWorkloadOffer) SetChannelType(v string)`

SetChannelType sets ChannelType field to given value.

### HasChannelType

`func (o *OrmWorkloadOffer) HasChannelType() bool`

HasChannelType returns a boolean if a field has been set.

### GetContactIds

`func (o *OrmWorkloadOffer) GetContactIds() []string`

GetContactIds returns the ContactIds field if non-nil, zero value otherwise.

### GetContactIdsOk

`func (o *OrmWorkloadOffer) GetContactIdsOk() (*[]string, bool)`

GetContactIdsOk returns a tuple with the ContactIds field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetContactIds

`func (o *OrmWorkloadOffer) SetContactIds(v []string)`

SetContactIds sets ContactIds field to given value.

### HasContactIds

`func (o *OrmWorkloadOffer) HasContactIds() bool`

HasContactIds returns a boolean if a field has been set.

### GetCreatedBy

`func (o *OrmWorkloadOffer) GetCreatedBy() string`

GetCreatedBy returns the CreatedBy field if non-nil, zero value otherwise.

### GetCreatedByOk

`func (o *OrmWorkloadOffer) GetCreatedByOk() (*string, bool)`

GetCreatedByOk returns a tuple with the CreatedBy field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCreatedBy

`func (o *OrmWorkloadOffer) SetCreatedBy(v string)`

SetCreatedBy sets CreatedBy field to given value.

### HasCreatedBy

`func (o *OrmWorkloadOffer) HasCreatedBy() bool`

HasCreatedBy returns a boolean if a field has been set.

### GetCreationTime

`func (o *OrmWorkloadOffer) GetCreationTime() time.Time`

GetCreationTime returns the CreationTime field if non-nil, zero value otherwise.

### GetCreationTimeOk

`func (o *OrmWorkloadOffer) GetCreationTimeOk() (*time.Time, bool)`

GetCreationTimeOk returns a tuple with the CreationTime field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCreationTime

`func (o *OrmWorkloadOffer) SetCreationTime(v time.Time)`

SetCreationTime sets CreationTime field to given value.

### HasCreationTime

`func (o *OrmWorkloadOffer) HasCreationTime() bool`

HasCreationTime returns a boolean if a field has been set.

### GetEndTime

`func (o *OrmWorkloadOffer) GetEndTime() time.Time`

GetEndTime returns the EndTime field if non-nil, zero value otherwise.

### GetEndTimeOk

`func (o *OrmWorkloadOffer) GetEndTimeOk() (*time.Time, bool)`

GetEndTimeOk returns a tuple with the EndTime field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetEndTime

`func (o *OrmWorkloadOffer) SetEndTime(v time.Time)`

SetEndTime sets EndTime field to given value.

### HasEndTime

`func (o *OrmWorkloadOffer) HasEndTime() bool`

HasEndTime returns a boolean if a field has been set.

### GetExpireTime

`func (o *OrmWorkloadOffer) GetExpireTime() time.Time`

GetExpireTime returns the ExpireTime field if non-nil, zero value otherwise.

### GetExpireTimeOk

`func (o *OrmWorkloadOffer) GetExpireTimeOk() (*time.Time, bool)`

GetExpireTimeOk returns a tuple with the ExpireTime field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetExpireTime

`func (o *OrmWorkloadOffer) SetExpireTime(v time.Time)`

SetExpireTime sets ExpireTime field to given value.

### HasExpireTime

`func (o *OrmWorkloadOffer) HasExpireTime() bool`

HasExpireTime returns a boolean if a field has been set.

### GetExternalID

`func (o *OrmWorkloadOffer) GetExternalID() string`

GetExternalID returns the ExternalID field if non-nil, zero value otherwise.

### GetExternalIDOk

`func (o *OrmWorkloadOffer) GetExternalIDOk() (*string, bool)`

GetExternalIDOk returns a tuple with the ExternalID field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetExternalID

`func (o *OrmWorkloadOffer) SetExternalID(v string)`

SetExternalID sets ExternalID field to given value.

### HasExternalID

`func (o *OrmWorkloadOffer) HasExternalID() bool`

HasExternalID returns a boolean if a field has been set.

### GetExternalStatus

`func (o *OrmWorkloadOffer) GetExternalStatus() string`

GetExternalStatus returns the ExternalStatus field if non-nil, zero value otherwise.

### GetExternalStatusOk

`func (o *OrmWorkloadOffer) GetExternalStatusOk() (*string, bool)`

GetExternalStatusOk returns a tuple with the ExternalStatus field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetExternalStatus

`func (o *OrmWorkloadOffer) SetExternalStatus(v string)`

SetExternalStatus sets ExternalStatus field to given value.

### HasExternalStatus

`func (o *OrmWorkloadOffer) HasExternalStatus() bool`

HasExternalStatus returns a boolean if a field has been set.

### GetId

`func (o *OrmWorkloadOffer) GetId() string`

GetId returns the Id field if non-nil, zero value otherwise.

### GetIdOk

`func (o *OrmWorkloadOffer) GetIdOk() (*string, bool)`

GetIdOk returns a tuple with the Id field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetId

`func (o *OrmWorkloadOffer) SetId(v string)`

SetId sets Id field to given value.

### HasId

`func (o *OrmWorkloadOffer) HasId() bool`

HasId returns a boolean if a field has been set.

### GetInfo

`func (o *OrmWorkloadOffer) GetInfo() OfferInfo`

GetInfo returns the Info field if non-nil, zero value otherwise.

### GetInfoOk

`func (o *OrmWorkloadOffer) GetInfoOk() (*OfferInfo, bool)`

GetInfoOk returns a tuple with the Info field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetInfo

`func (o *OrmWorkloadOffer) SetInfo(v OfferInfo)`

SetInfo sets Info field to given value.

### HasInfo

`func (o *OrmWorkloadOffer) HasInfo() bool`

HasInfo returns a boolean if a field has been set.

### GetLastUpdateTime

`func (o *OrmWorkloadOffer) GetLastUpdateTime() time.Time`

GetLastUpdateTime returns the LastUpdateTime field if non-nil, zero value otherwise.

### GetLastUpdateTimeOk

`func (o *OrmWorkloadOffer) GetLastUpdateTimeOk() (*time.Time, bool)`

GetLastUpdateTimeOk returns a tuple with the LastUpdateTime field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLastUpdateTime

`func (o *OrmWorkloadOffer) SetLastUpdateTime(v time.Time)`

SetLastUpdateTime sets LastUpdateTime field to given value.

### HasLastUpdateTime

`func (o *OrmWorkloadOffer) HasLastUpdateTime() bool`

HasLastUpdateTime returns a boolean if a field has been set.

### GetLastUpdatedBy

`func (o *OrmWorkloadOffer) GetLastUpdatedBy() string`

GetLastUpdatedBy returns the LastUpdatedBy field if non-nil, zero value otherwise.

### GetLastUpdatedByOk

`func (o *OrmWorkloadOffer) GetLastUpdatedByOk() (*string, bool)`

GetLastUpdatedByOk returns a tuple with the LastUpdatedBy field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLastUpdatedBy

`func (o *OrmWorkloadOffer) SetLastUpdatedBy(v string)`

SetLastUpdatedBy sets LastUpdatedBy field to given value.

### HasLastUpdatedBy

`func (o *OrmWorkloadOffer) HasLastUpdatedBy() bool`

HasLastUpdatedBy returns a boolean if a field has been set.

### GetMetaInfo

`func (o *OrmWorkloadOffer) GetMetaInfo() WorkloadMetaInfo`

GetMetaInfo returns the MetaInfo field if non-nil, zero value otherwise.

### GetMetaInfoOk

`func (o *OrmWorkloadOffer) GetMetaInfoOk() (*WorkloadMetaInfo, bool)`

GetMetaInfoOk returns a tuple with the MetaInfo field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMetaInfo

`func (o *OrmWorkloadOffer) SetMetaInfo(v WorkloadMetaInfo)`

SetMetaInfo sets MetaInfo field to given value.

### HasMetaInfo

`func (o *OrmWorkloadOffer) HasMetaInfo() bool`

HasMetaInfo returns a boolean if a field has been set.

### GetName

`func (o *OrmWorkloadOffer) GetName() string`

GetName returns the Name field if non-nil, zero value otherwise.

### GetNameOk

`func (o *OrmWorkloadOffer) GetNameOk() (*string, bool)`

GetNameOk returns a tuple with the Name field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetName

`func (o *OrmWorkloadOffer) SetName(v string)`

SetName sets Name field to given value.

### HasName

`func (o *OrmWorkloadOffer) HasName() bool`

HasName returns a boolean if a field has been set.

### GetOfferType

`func (o *OrmWorkloadOffer) GetOfferType() string`

GetOfferType returns the OfferType field if non-nil, zero value otherwise.

### GetOfferTypeOk

`func (o *OrmWorkloadOffer) GetOfferTypeOk() (*string, bool)`

GetOfferTypeOk returns a tuple with the OfferType field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetOfferType

`func (o *OrmWorkloadOffer) SetOfferType(v string)`

SetOfferType sets OfferType field to given value.

### HasOfferType

`func (o *OrmWorkloadOffer) HasOfferType() bool`

HasOfferType returns a boolean if a field has been set.

### GetOrganizationID

`func (o *OrmWorkloadOffer) GetOrganizationID() string`

GetOrganizationID returns the OrganizationID field if non-nil, zero value otherwise.

### GetOrganizationIDOk

`func (o *OrmWorkloadOffer) GetOrganizationIDOk() (*string, bool)`

GetOrganizationIDOk returns a tuple with the OrganizationID field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetOrganizationID

`func (o *OrmWorkloadOffer) SetOrganizationID(v string)`

SetOrganizationID sets OrganizationID field to given value.

### HasOrganizationID

`func (o *OrmWorkloadOffer) HasOrganizationID() bool`

HasOrganizationID returns a boolean if a field has been set.

### GetPartner

`func (o *OrmWorkloadOffer) GetPartner() string`

GetPartner returns the Partner field if non-nil, zero value otherwise.

### GetPartnerOk

`func (o *OrmWorkloadOffer) GetPartnerOk() (*string, bool)`

GetPartnerOk returns a tuple with the Partner field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPartner

`func (o *OrmWorkloadOffer) SetPartner(v string)`

SetPartner sets Partner field to given value.

### HasPartner

`func (o *OrmWorkloadOffer) HasPartner() bool`

HasPartner returns a boolean if a field has been set.

### GetPartnerID

`func (o *OrmWorkloadOffer) GetPartnerID() string`

GetPartnerID returns the PartnerID field if non-nil, zero value otherwise.

### GetPartnerIDOk

`func (o *OrmWorkloadOffer) GetPartnerIDOk() (*string, bool)`

GetPartnerIDOk returns a tuple with the PartnerID field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPartnerID

`func (o *OrmWorkloadOffer) SetPartnerID(v string)`

SetPartnerID sets PartnerID field to given value.

### HasPartnerID

`func (o *OrmWorkloadOffer) HasPartnerID() bool`

HasPartnerID returns a boolean if a field has been set.

### GetPricingType

`func (o *OrmWorkloadOffer) GetPricingType() string`

GetPricingType returns the PricingType field if non-nil, zero value otherwise.

### GetPricingTypeOk

`func (o *OrmWorkloadOffer) GetPricingTypeOk() (*string, bool)`

GetPricingTypeOk returns a tuple with the PricingType field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPricingType

`func (o *OrmWorkloadOffer) SetPricingType(v string)`

SetPricingType sets PricingType field to given value.

### HasPricingType

`func (o *OrmWorkloadOffer) HasPricingType() bool`

HasPricingType returns a boolean if a field has been set.

### GetProductID

`func (o *OrmWorkloadOffer) GetProductID() string`

GetProductID returns the ProductID field if non-nil, zero value otherwise.

### GetProductIDOk

`func (o *OrmWorkloadOffer) GetProductIDOk() (*string, bool)`

GetProductIDOk returns a tuple with the ProductID field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetProductID

`func (o *OrmWorkloadOffer) SetProductID(v string)`

SetProductID sets ProductID field to given value.

### HasProductID

`func (o *OrmWorkloadOffer) HasProductID() bool`

HasProductID returns a boolean if a field has been set.

### GetProductType

`func (o *OrmWorkloadOffer) GetProductType() string`

GetProductType returns the ProductType field if non-nil, zero value otherwise.

### GetProductTypeOk

`func (o *OrmWorkloadOffer) GetProductTypeOk() (*string, bool)`

GetProductTypeOk returns a tuple with the ProductType field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetProductType

`func (o *OrmWorkloadOffer) SetProductType(v string)`

SetProductType sets ProductType field to given value.

### HasProductType

`func (o *OrmWorkloadOffer) HasProductType() bool`

HasProductType returns a boolean if a field has been set.

### GetService

`func (o *OrmWorkloadOffer) GetService() string`

GetService returns the Service field if non-nil, zero value otherwise.

### GetServiceOk

`func (o *OrmWorkloadOffer) GetServiceOk() (*string, bool)`

GetServiceOk returns a tuple with the Service field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetService

`func (o *OrmWorkloadOffer) SetService(v string)`

SetService sets Service field to given value.

### HasService

`func (o *OrmWorkloadOffer) HasService() bool`

HasService returns a boolean if a field has been set.

### GetStatus

`func (o *OrmWorkloadOffer) GetStatus() string`

GetStatus returns the Status field if non-nil, zero value otherwise.

### GetStatusOk

`func (o *OrmWorkloadOffer) GetStatusOk() (*string, bool)`

GetStatusOk returns a tuple with the Status field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetStatus

`func (o *OrmWorkloadOffer) SetStatus(v string)`

SetStatus sets Status field to given value.

### HasStatus

`func (o *OrmWorkloadOffer) HasStatus() bool`

HasStatus returns a boolean if a field has been set.

### GetSubStatus

`func (o *OrmWorkloadOffer) GetSubStatus() string`

GetSubStatus returns the SubStatus field if non-nil, zero value otherwise.

### GetSubStatusOk

`func (o *OrmWorkloadOffer) GetSubStatusOk() (*string, bool)`

GetSubStatusOk returns a tuple with the SubStatus field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSubStatus

`func (o *OrmWorkloadOffer) SetSubStatus(v string)`

SetSubStatus sets SubStatus field to given value.

### HasSubStatus

`func (o *OrmWorkloadOffer) HasSubStatus() bool`

HasSubStatus returns a boolean if a field has been set.

### GetTags

`func (o *OrmWorkloadOffer) GetTags() []string`

GetTags returns the Tags field if non-nil, zero value otherwise.

### GetTagsOk

`func (o *OrmWorkloadOffer) GetTagsOk() (*[]string, bool)`

GetTagsOk returns a tuple with the Tags field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTags

`func (o *OrmWorkloadOffer) SetTags(v []string)`

SetTags sets Tags field to given value.

### HasTags

`func (o *OrmWorkloadOffer) HasTags() bool`

HasTags returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


