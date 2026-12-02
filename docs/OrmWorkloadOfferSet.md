# OrmWorkloadOfferSet

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**BuyerIDs** | Pointer to **[]string** | BuyerIds holds the value of the \&quot;buyer_ids\&quot; field. | [optional] 
**CreatedBy** | Pointer to **string** | CreatedBy holds the value of the \&quot;created_by\&quot; field. | [optional] 
**CreationTime** | Pointer to **time.Time** | CreationTime holds the value of the \&quot;creation_time\&quot; field. | [optional] 
**ExpireTime** | Pointer to **time.Time** | ExpireTime holds the value of the \&quot;expire_time\&quot; field. | [optional] 
**ExternalID** | Pointer to **string** | ExternalID holds the value of the \&quot;external_id\&quot; field. | [optional] 
**Id** | Pointer to **string** | ID of the ent. | [optional] 
**Info** | Pointer to [**OfferSetInfo**](OfferSetInfo.md) | Info holds the value of the \&quot;info\&quot; field. | [optional] 
**LastUpdateTime** | Pointer to **time.Time** | LastUpdateTime holds the value of the \&quot;last_update_time\&quot; field. | [optional] 
**LastUpdatedBy** | Pointer to **string** | LastUpdatedBy holds the value of the \&quot;last_updated_by\&quot; field. | [optional] 
**MetaInfo** | Pointer to [**WorkloadMetaInfo**](WorkloadMetaInfo.md) | MetaInfo holds the value of the \&quot;meta_info\&quot; field. | [optional] 
**Name** | Pointer to **string** | Name holds the value of the \&quot;name\&quot; field. | [optional] 
**OfferIDs** | Pointer to **[]string** | OfferIds holds the value of the \&quot;offer_ids\&quot; field. | [optional] 
**OrganizationID** | Pointer to **string** | OrganizationID holds the value of the \&quot;organization_id\&quot; field. | [optional] 
**Partner** | Pointer to **string** | Partner holds the value of the \&quot;partner\&quot; field. | [optional] 
**PartnerID** | Pointer to **string** | PartnerID holds the value of the \&quot;partner_id\&quot; field. | [optional] 
**Service** | Pointer to **string** | Service holds the value of the \&quot;service\&quot; field. | [optional] 
**Status** | Pointer to **string** | Status holds the value of the \&quot;status\&quot; field. | [optional] 

## Methods

### NewOrmWorkloadOfferSet

`func NewOrmWorkloadOfferSet() *OrmWorkloadOfferSet`

NewOrmWorkloadOfferSet instantiates a new OrmWorkloadOfferSet object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewOrmWorkloadOfferSetWithDefaults

`func NewOrmWorkloadOfferSetWithDefaults() *OrmWorkloadOfferSet`

NewOrmWorkloadOfferSetWithDefaults instantiates a new OrmWorkloadOfferSet object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetBuyerIDs

`func (o *OrmWorkloadOfferSet) GetBuyerIDs() []string`

GetBuyerIDs returns the BuyerIDs field if non-nil, zero value otherwise.

### GetBuyerIDsOk

`func (o *OrmWorkloadOfferSet) GetBuyerIDsOk() (*[]string, bool)`

GetBuyerIDsOk returns a tuple with the BuyerIDs field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetBuyerIDs

`func (o *OrmWorkloadOfferSet) SetBuyerIDs(v []string)`

SetBuyerIDs sets BuyerIDs field to given value.

### HasBuyerIDs

`func (o *OrmWorkloadOfferSet) HasBuyerIDs() bool`

HasBuyerIDs returns a boolean if a field has been set.

### GetCreatedBy

`func (o *OrmWorkloadOfferSet) GetCreatedBy() string`

GetCreatedBy returns the CreatedBy field if non-nil, zero value otherwise.

### GetCreatedByOk

`func (o *OrmWorkloadOfferSet) GetCreatedByOk() (*string, bool)`

GetCreatedByOk returns a tuple with the CreatedBy field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCreatedBy

`func (o *OrmWorkloadOfferSet) SetCreatedBy(v string)`

SetCreatedBy sets CreatedBy field to given value.

### HasCreatedBy

`func (o *OrmWorkloadOfferSet) HasCreatedBy() bool`

HasCreatedBy returns a boolean if a field has been set.

### GetCreationTime

`func (o *OrmWorkloadOfferSet) GetCreationTime() time.Time`

GetCreationTime returns the CreationTime field if non-nil, zero value otherwise.

### GetCreationTimeOk

`func (o *OrmWorkloadOfferSet) GetCreationTimeOk() (*time.Time, bool)`

GetCreationTimeOk returns a tuple with the CreationTime field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCreationTime

`func (o *OrmWorkloadOfferSet) SetCreationTime(v time.Time)`

SetCreationTime sets CreationTime field to given value.

### HasCreationTime

`func (o *OrmWorkloadOfferSet) HasCreationTime() bool`

HasCreationTime returns a boolean if a field has been set.

### GetExpireTime

`func (o *OrmWorkloadOfferSet) GetExpireTime() time.Time`

GetExpireTime returns the ExpireTime field if non-nil, zero value otherwise.

### GetExpireTimeOk

`func (o *OrmWorkloadOfferSet) GetExpireTimeOk() (*time.Time, bool)`

GetExpireTimeOk returns a tuple with the ExpireTime field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetExpireTime

`func (o *OrmWorkloadOfferSet) SetExpireTime(v time.Time)`

SetExpireTime sets ExpireTime field to given value.

### HasExpireTime

`func (o *OrmWorkloadOfferSet) HasExpireTime() bool`

HasExpireTime returns a boolean if a field has been set.

### GetExternalID

`func (o *OrmWorkloadOfferSet) GetExternalID() string`

GetExternalID returns the ExternalID field if non-nil, zero value otherwise.

### GetExternalIDOk

`func (o *OrmWorkloadOfferSet) GetExternalIDOk() (*string, bool)`

GetExternalIDOk returns a tuple with the ExternalID field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetExternalID

`func (o *OrmWorkloadOfferSet) SetExternalID(v string)`

SetExternalID sets ExternalID field to given value.

### HasExternalID

`func (o *OrmWorkloadOfferSet) HasExternalID() bool`

HasExternalID returns a boolean if a field has been set.

### GetId

`func (o *OrmWorkloadOfferSet) GetId() string`

GetId returns the Id field if non-nil, zero value otherwise.

### GetIdOk

`func (o *OrmWorkloadOfferSet) GetIdOk() (*string, bool)`

GetIdOk returns a tuple with the Id field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetId

`func (o *OrmWorkloadOfferSet) SetId(v string)`

SetId sets Id field to given value.

### HasId

`func (o *OrmWorkloadOfferSet) HasId() bool`

HasId returns a boolean if a field has been set.

### GetInfo

`func (o *OrmWorkloadOfferSet) GetInfo() OfferSetInfo`

GetInfo returns the Info field if non-nil, zero value otherwise.

### GetInfoOk

`func (o *OrmWorkloadOfferSet) GetInfoOk() (*OfferSetInfo, bool)`

GetInfoOk returns a tuple with the Info field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetInfo

`func (o *OrmWorkloadOfferSet) SetInfo(v OfferSetInfo)`

SetInfo sets Info field to given value.

### HasInfo

`func (o *OrmWorkloadOfferSet) HasInfo() bool`

HasInfo returns a boolean if a field has been set.

### GetLastUpdateTime

`func (o *OrmWorkloadOfferSet) GetLastUpdateTime() time.Time`

GetLastUpdateTime returns the LastUpdateTime field if non-nil, zero value otherwise.

### GetLastUpdateTimeOk

`func (o *OrmWorkloadOfferSet) GetLastUpdateTimeOk() (*time.Time, bool)`

GetLastUpdateTimeOk returns a tuple with the LastUpdateTime field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLastUpdateTime

`func (o *OrmWorkloadOfferSet) SetLastUpdateTime(v time.Time)`

SetLastUpdateTime sets LastUpdateTime field to given value.

### HasLastUpdateTime

`func (o *OrmWorkloadOfferSet) HasLastUpdateTime() bool`

HasLastUpdateTime returns a boolean if a field has been set.

### GetLastUpdatedBy

`func (o *OrmWorkloadOfferSet) GetLastUpdatedBy() string`

GetLastUpdatedBy returns the LastUpdatedBy field if non-nil, zero value otherwise.

### GetLastUpdatedByOk

`func (o *OrmWorkloadOfferSet) GetLastUpdatedByOk() (*string, bool)`

GetLastUpdatedByOk returns a tuple with the LastUpdatedBy field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLastUpdatedBy

`func (o *OrmWorkloadOfferSet) SetLastUpdatedBy(v string)`

SetLastUpdatedBy sets LastUpdatedBy field to given value.

### HasLastUpdatedBy

`func (o *OrmWorkloadOfferSet) HasLastUpdatedBy() bool`

HasLastUpdatedBy returns a boolean if a field has been set.

### GetMetaInfo

`func (o *OrmWorkloadOfferSet) GetMetaInfo() WorkloadMetaInfo`

GetMetaInfo returns the MetaInfo field if non-nil, zero value otherwise.

### GetMetaInfoOk

`func (o *OrmWorkloadOfferSet) GetMetaInfoOk() (*WorkloadMetaInfo, bool)`

GetMetaInfoOk returns a tuple with the MetaInfo field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMetaInfo

`func (o *OrmWorkloadOfferSet) SetMetaInfo(v WorkloadMetaInfo)`

SetMetaInfo sets MetaInfo field to given value.

### HasMetaInfo

`func (o *OrmWorkloadOfferSet) HasMetaInfo() bool`

HasMetaInfo returns a boolean if a field has been set.

### GetName

`func (o *OrmWorkloadOfferSet) GetName() string`

GetName returns the Name field if non-nil, zero value otherwise.

### GetNameOk

`func (o *OrmWorkloadOfferSet) GetNameOk() (*string, bool)`

GetNameOk returns a tuple with the Name field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetName

`func (o *OrmWorkloadOfferSet) SetName(v string)`

SetName sets Name field to given value.

### HasName

`func (o *OrmWorkloadOfferSet) HasName() bool`

HasName returns a boolean if a field has been set.

### GetOfferIDs

`func (o *OrmWorkloadOfferSet) GetOfferIDs() []string`

GetOfferIDs returns the OfferIDs field if non-nil, zero value otherwise.

### GetOfferIDsOk

`func (o *OrmWorkloadOfferSet) GetOfferIDsOk() (*[]string, bool)`

GetOfferIDsOk returns a tuple with the OfferIDs field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetOfferIDs

`func (o *OrmWorkloadOfferSet) SetOfferIDs(v []string)`

SetOfferIDs sets OfferIDs field to given value.

### HasOfferIDs

`func (o *OrmWorkloadOfferSet) HasOfferIDs() bool`

HasOfferIDs returns a boolean if a field has been set.

### GetOrganizationID

`func (o *OrmWorkloadOfferSet) GetOrganizationID() string`

GetOrganizationID returns the OrganizationID field if non-nil, zero value otherwise.

### GetOrganizationIDOk

`func (o *OrmWorkloadOfferSet) GetOrganizationIDOk() (*string, bool)`

GetOrganizationIDOk returns a tuple with the OrganizationID field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetOrganizationID

`func (o *OrmWorkloadOfferSet) SetOrganizationID(v string)`

SetOrganizationID sets OrganizationID field to given value.

### HasOrganizationID

`func (o *OrmWorkloadOfferSet) HasOrganizationID() bool`

HasOrganizationID returns a boolean if a field has been set.

### GetPartner

`func (o *OrmWorkloadOfferSet) GetPartner() string`

GetPartner returns the Partner field if non-nil, zero value otherwise.

### GetPartnerOk

`func (o *OrmWorkloadOfferSet) GetPartnerOk() (*string, bool)`

GetPartnerOk returns a tuple with the Partner field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPartner

`func (o *OrmWorkloadOfferSet) SetPartner(v string)`

SetPartner sets Partner field to given value.

### HasPartner

`func (o *OrmWorkloadOfferSet) HasPartner() bool`

HasPartner returns a boolean if a field has been set.

### GetPartnerID

`func (o *OrmWorkloadOfferSet) GetPartnerID() string`

GetPartnerID returns the PartnerID field if non-nil, zero value otherwise.

### GetPartnerIDOk

`func (o *OrmWorkloadOfferSet) GetPartnerIDOk() (*string, bool)`

GetPartnerIDOk returns a tuple with the PartnerID field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPartnerID

`func (o *OrmWorkloadOfferSet) SetPartnerID(v string)`

SetPartnerID sets PartnerID field to given value.

### HasPartnerID

`func (o *OrmWorkloadOfferSet) HasPartnerID() bool`

HasPartnerID returns a boolean if a field has been set.

### GetService

`func (o *OrmWorkloadOfferSet) GetService() string`

GetService returns the Service field if non-nil, zero value otherwise.

### GetServiceOk

`func (o *OrmWorkloadOfferSet) GetServiceOk() (*string, bool)`

GetServiceOk returns a tuple with the Service field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetService

`func (o *OrmWorkloadOfferSet) SetService(v string)`

SetService sets Service field to given value.

### HasService

`func (o *OrmWorkloadOfferSet) HasService() bool`

HasService returns a boolean if a field has been set.

### GetStatus

`func (o *OrmWorkloadOfferSet) GetStatus() string`

GetStatus returns the Status field if non-nil, zero value otherwise.

### GetStatusOk

`func (o *OrmWorkloadOfferSet) GetStatusOk() (*string, bool)`

GetStatusOk returns a tuple with the Status field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetStatus

`func (o *OrmWorkloadOfferSet) SetStatus(v string)`

SetStatus sets Status field to given value.

### HasStatus

`func (o *OrmWorkloadOfferSet) HasStatus() bool`

HasStatus returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


