# OracleMarketplaceProduct

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**LifecycleState** | Pointer to **string** | LifecycleState is the raw OCI listing lifecycle state, e.g. PUBLISHED. | [optional] 
**ListingID** | Pointer to **string** | ListingID is the ID of the Marketplace Publisher listing. | [optional] 
**ListingType** | Pointer to **string** | ListingType is the listing type, e.g. COMMUNITY, PARTNER, PRIVATE. | [optional] 
**Name** | Pointer to **string** | Name is the listing display name. | [optional] 
**PackageType** | Pointer to **string** | PackageType is the listing package type, e.g. CONTAINER_IMAGE, HELM_CHART. | [optional] 

## Methods

### NewOracleMarketplaceProduct

`func NewOracleMarketplaceProduct() *OracleMarketplaceProduct`

NewOracleMarketplaceProduct instantiates a new OracleMarketplaceProduct object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewOracleMarketplaceProductWithDefaults

`func NewOracleMarketplaceProductWithDefaults() *OracleMarketplaceProduct`

NewOracleMarketplaceProductWithDefaults instantiates a new OracleMarketplaceProduct object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetLifecycleState

`func (o *OracleMarketplaceProduct) GetLifecycleState() string`

GetLifecycleState returns the LifecycleState field if non-nil, zero value otherwise.

### GetLifecycleStateOk

`func (o *OracleMarketplaceProduct) GetLifecycleStateOk() (*string, bool)`

GetLifecycleStateOk returns a tuple with the LifecycleState field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLifecycleState

`func (o *OracleMarketplaceProduct) SetLifecycleState(v string)`

SetLifecycleState sets LifecycleState field to given value.

### HasLifecycleState

`func (o *OracleMarketplaceProduct) HasLifecycleState() bool`

HasLifecycleState returns a boolean if a field has been set.

### GetListingID

`func (o *OracleMarketplaceProduct) GetListingID() string`

GetListingID returns the ListingID field if non-nil, zero value otherwise.

### GetListingIDOk

`func (o *OracleMarketplaceProduct) GetListingIDOk() (*string, bool)`

GetListingIDOk returns a tuple with the ListingID field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetListingID

`func (o *OracleMarketplaceProduct) SetListingID(v string)`

SetListingID sets ListingID field to given value.

### HasListingID

`func (o *OracleMarketplaceProduct) HasListingID() bool`

HasListingID returns a boolean if a field has been set.

### GetListingType

`func (o *OracleMarketplaceProduct) GetListingType() string`

GetListingType returns the ListingType field if non-nil, zero value otherwise.

### GetListingTypeOk

`func (o *OracleMarketplaceProduct) GetListingTypeOk() (*string, bool)`

GetListingTypeOk returns a tuple with the ListingType field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetListingType

`func (o *OracleMarketplaceProduct) SetListingType(v string)`

SetListingType sets ListingType field to given value.

### HasListingType

`func (o *OracleMarketplaceProduct) HasListingType() bool`

HasListingType returns a boolean if a field has been set.

### GetName

`func (o *OracleMarketplaceProduct) GetName() string`

GetName returns the Name field if non-nil, zero value otherwise.

### GetNameOk

`func (o *OracleMarketplaceProduct) GetNameOk() (*string, bool)`

GetNameOk returns a tuple with the Name field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetName

`func (o *OracleMarketplaceProduct) SetName(v string)`

SetName sets Name field to given value.

### HasName

`func (o *OracleMarketplaceProduct) HasName() bool`

HasName returns a boolean if a field has been set.

### GetPackageType

`func (o *OracleMarketplaceProduct) GetPackageType() string`

GetPackageType returns the PackageType field if non-nil, zero value otherwise.

### GetPackageTypeOk

`func (o *OracleMarketplaceProduct) GetPackageTypeOk() (*string, bool)`

GetPackageTypeOk returns a tuple with the PackageType field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPackageType

`func (o *OracleMarketplaceProduct) SetPackageType(v string)`

SetPackageType sets PackageType field to given value.

### HasPackageType

`func (o *OracleMarketplaceProduct) HasPackageType() bool`

HasPackageType returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


