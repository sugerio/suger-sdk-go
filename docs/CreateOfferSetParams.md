# CreateOfferSetParams

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**BuyerIDs** | Pointer to **[]string** |  | [optional] 
**CreatedBy** | Pointer to **string** |  | [optional] 
**CreationTime** | Pointer to **time.Time** | Optional | [optional] 
**ExpireTime** | Pointer to **time.Time** | Optional | [optional] 
**ExternalID** | Pointer to **string** | Leave it empty when creating offer set. | [optional] 
**Id** | Pointer to **string** | Leave it empty when creating offer set. | [optional] 
**Info** | [**OfferSetInfo**](OfferSetInfo.md) |  | 
**LastUpdatedBy** | Pointer to **string** |  | [optional] 
**MetaInfo** | Pointer to [**WorkloadMetaInfo**](WorkloadMetaInfo.md) |  | [optional] 
**Name** | **string** | OfferSet name | 
**Offers** | Pointer to [**[]WorkloadOffer**](WorkloadOffer.md) |  | [optional] 
**OrganizationID** | **string** |  | 
**Partner** | Pointer to [**Partner**](Partner.md) |  | [optional] 
**PartnerID** | Pointer to **string** |  | [optional] 
**Service** | Pointer to [**PartnerService**](PartnerService.md) |  | [optional] 
**Status** | Pointer to [**OfferSetStatus**](OfferSetStatus.md) |  | [optional] 

## Methods

### NewCreateOfferSetParams

`func NewCreateOfferSetParams(info OfferSetInfo, name string, organizationID string, ) *CreateOfferSetParams`

NewCreateOfferSetParams instantiates a new CreateOfferSetParams object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewCreateOfferSetParamsWithDefaults

`func NewCreateOfferSetParamsWithDefaults() *CreateOfferSetParams`

NewCreateOfferSetParamsWithDefaults instantiates a new CreateOfferSetParams object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetBuyerIDs

`func (o *CreateOfferSetParams) GetBuyerIDs() []string`

GetBuyerIDs returns the BuyerIDs field if non-nil, zero value otherwise.

### GetBuyerIDsOk

`func (o *CreateOfferSetParams) GetBuyerIDsOk() (*[]string, bool)`

GetBuyerIDsOk returns a tuple with the BuyerIDs field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetBuyerIDs

`func (o *CreateOfferSetParams) SetBuyerIDs(v []string)`

SetBuyerIDs sets BuyerIDs field to given value.

### HasBuyerIDs

`func (o *CreateOfferSetParams) HasBuyerIDs() bool`

HasBuyerIDs returns a boolean if a field has been set.

### GetCreatedBy

`func (o *CreateOfferSetParams) GetCreatedBy() string`

GetCreatedBy returns the CreatedBy field if non-nil, zero value otherwise.

### GetCreatedByOk

`func (o *CreateOfferSetParams) GetCreatedByOk() (*string, bool)`

GetCreatedByOk returns a tuple with the CreatedBy field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCreatedBy

`func (o *CreateOfferSetParams) SetCreatedBy(v string)`

SetCreatedBy sets CreatedBy field to given value.

### HasCreatedBy

`func (o *CreateOfferSetParams) HasCreatedBy() bool`

HasCreatedBy returns a boolean if a field has been set.

### GetCreationTime

`func (o *CreateOfferSetParams) GetCreationTime() time.Time`

GetCreationTime returns the CreationTime field if non-nil, zero value otherwise.

### GetCreationTimeOk

`func (o *CreateOfferSetParams) GetCreationTimeOk() (*time.Time, bool)`

GetCreationTimeOk returns a tuple with the CreationTime field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCreationTime

`func (o *CreateOfferSetParams) SetCreationTime(v time.Time)`

SetCreationTime sets CreationTime field to given value.

### HasCreationTime

`func (o *CreateOfferSetParams) HasCreationTime() bool`

HasCreationTime returns a boolean if a field has been set.

### GetExpireTime

`func (o *CreateOfferSetParams) GetExpireTime() time.Time`

GetExpireTime returns the ExpireTime field if non-nil, zero value otherwise.

### GetExpireTimeOk

`func (o *CreateOfferSetParams) GetExpireTimeOk() (*time.Time, bool)`

GetExpireTimeOk returns a tuple with the ExpireTime field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetExpireTime

`func (o *CreateOfferSetParams) SetExpireTime(v time.Time)`

SetExpireTime sets ExpireTime field to given value.

### HasExpireTime

`func (o *CreateOfferSetParams) HasExpireTime() bool`

HasExpireTime returns a boolean if a field has been set.

### GetExternalID

`func (o *CreateOfferSetParams) GetExternalID() string`

GetExternalID returns the ExternalID field if non-nil, zero value otherwise.

### GetExternalIDOk

`func (o *CreateOfferSetParams) GetExternalIDOk() (*string, bool)`

GetExternalIDOk returns a tuple with the ExternalID field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetExternalID

`func (o *CreateOfferSetParams) SetExternalID(v string)`

SetExternalID sets ExternalID field to given value.

### HasExternalID

`func (o *CreateOfferSetParams) HasExternalID() bool`

HasExternalID returns a boolean if a field has been set.

### GetId

`func (o *CreateOfferSetParams) GetId() string`

GetId returns the Id field if non-nil, zero value otherwise.

### GetIdOk

`func (o *CreateOfferSetParams) GetIdOk() (*string, bool)`

GetIdOk returns a tuple with the Id field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetId

`func (o *CreateOfferSetParams) SetId(v string)`

SetId sets Id field to given value.

### HasId

`func (o *CreateOfferSetParams) HasId() bool`

HasId returns a boolean if a field has been set.

### GetInfo

`func (o *CreateOfferSetParams) GetInfo() OfferSetInfo`

GetInfo returns the Info field if non-nil, zero value otherwise.

### GetInfoOk

`func (o *CreateOfferSetParams) GetInfoOk() (*OfferSetInfo, bool)`

GetInfoOk returns a tuple with the Info field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetInfo

`func (o *CreateOfferSetParams) SetInfo(v OfferSetInfo)`

SetInfo sets Info field to given value.


### GetLastUpdatedBy

`func (o *CreateOfferSetParams) GetLastUpdatedBy() string`

GetLastUpdatedBy returns the LastUpdatedBy field if non-nil, zero value otherwise.

### GetLastUpdatedByOk

`func (o *CreateOfferSetParams) GetLastUpdatedByOk() (*string, bool)`

GetLastUpdatedByOk returns a tuple with the LastUpdatedBy field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLastUpdatedBy

`func (o *CreateOfferSetParams) SetLastUpdatedBy(v string)`

SetLastUpdatedBy sets LastUpdatedBy field to given value.

### HasLastUpdatedBy

`func (o *CreateOfferSetParams) HasLastUpdatedBy() bool`

HasLastUpdatedBy returns a boolean if a field has been set.

### GetMetaInfo

`func (o *CreateOfferSetParams) GetMetaInfo() WorkloadMetaInfo`

GetMetaInfo returns the MetaInfo field if non-nil, zero value otherwise.

### GetMetaInfoOk

`func (o *CreateOfferSetParams) GetMetaInfoOk() (*WorkloadMetaInfo, bool)`

GetMetaInfoOk returns a tuple with the MetaInfo field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMetaInfo

`func (o *CreateOfferSetParams) SetMetaInfo(v WorkloadMetaInfo)`

SetMetaInfo sets MetaInfo field to given value.

### HasMetaInfo

`func (o *CreateOfferSetParams) HasMetaInfo() bool`

HasMetaInfo returns a boolean if a field has been set.

### GetName

`func (o *CreateOfferSetParams) GetName() string`

GetName returns the Name field if non-nil, zero value otherwise.

### GetNameOk

`func (o *CreateOfferSetParams) GetNameOk() (*string, bool)`

GetNameOk returns a tuple with the Name field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetName

`func (o *CreateOfferSetParams) SetName(v string)`

SetName sets Name field to given value.


### GetOffers

`func (o *CreateOfferSetParams) GetOffers() []WorkloadOffer`

GetOffers returns the Offers field if non-nil, zero value otherwise.

### GetOffersOk

`func (o *CreateOfferSetParams) GetOffersOk() (*[]WorkloadOffer, bool)`

GetOffersOk returns a tuple with the Offers field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetOffers

`func (o *CreateOfferSetParams) SetOffers(v []WorkloadOffer)`

SetOffers sets Offers field to given value.

### HasOffers

`func (o *CreateOfferSetParams) HasOffers() bool`

HasOffers returns a boolean if a field has been set.

### GetOrganizationID

`func (o *CreateOfferSetParams) GetOrganizationID() string`

GetOrganizationID returns the OrganizationID field if non-nil, zero value otherwise.

### GetOrganizationIDOk

`func (o *CreateOfferSetParams) GetOrganizationIDOk() (*string, bool)`

GetOrganizationIDOk returns a tuple with the OrganizationID field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetOrganizationID

`func (o *CreateOfferSetParams) SetOrganizationID(v string)`

SetOrganizationID sets OrganizationID field to given value.


### GetPartner

`func (o *CreateOfferSetParams) GetPartner() Partner`

GetPartner returns the Partner field if non-nil, zero value otherwise.

### GetPartnerOk

`func (o *CreateOfferSetParams) GetPartnerOk() (*Partner, bool)`

GetPartnerOk returns a tuple with the Partner field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPartner

`func (o *CreateOfferSetParams) SetPartner(v Partner)`

SetPartner sets Partner field to given value.

### HasPartner

`func (o *CreateOfferSetParams) HasPartner() bool`

HasPartner returns a boolean if a field has been set.

### GetPartnerID

`func (o *CreateOfferSetParams) GetPartnerID() string`

GetPartnerID returns the PartnerID field if non-nil, zero value otherwise.

### GetPartnerIDOk

`func (o *CreateOfferSetParams) GetPartnerIDOk() (*string, bool)`

GetPartnerIDOk returns a tuple with the PartnerID field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPartnerID

`func (o *CreateOfferSetParams) SetPartnerID(v string)`

SetPartnerID sets PartnerID field to given value.

### HasPartnerID

`func (o *CreateOfferSetParams) HasPartnerID() bool`

HasPartnerID returns a boolean if a field has been set.

### GetService

`func (o *CreateOfferSetParams) GetService() PartnerService`

GetService returns the Service field if non-nil, zero value otherwise.

### GetServiceOk

`func (o *CreateOfferSetParams) GetServiceOk() (*PartnerService, bool)`

GetServiceOk returns a tuple with the Service field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetService

`func (o *CreateOfferSetParams) SetService(v PartnerService)`

SetService sets Service field to given value.

### HasService

`func (o *CreateOfferSetParams) HasService() bool`

HasService returns a boolean if a field has been set.

### GetStatus

`func (o *CreateOfferSetParams) GetStatus() OfferSetStatus`

GetStatus returns the Status field if non-nil, zero value otherwise.

### GetStatusOk

`func (o *CreateOfferSetParams) GetStatusOk() (*OfferSetStatus, bool)`

GetStatusOk returns a tuple with the Status field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetStatus

`func (o *CreateOfferSetParams) SetStatus(v OfferSetStatus)`

SetStatus sets Status field to given value.

### HasStatus

`func (o *CreateOfferSetParams) HasStatus() bool`

HasStatus returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


