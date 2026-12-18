# OracleMarketplaceProduct

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Headline** | Pointer to **string** | Headline is the revision&#39;s one-line headline. | [optional] 
**IconURL** | Pointer to **string** | IconURL is the content URL of the revision&#39;s icon. | [optional] 
**Keywords** | Pointer to **string** | Keywords are the revision&#39;s search keywords, as Oracle stores them (a comma-separated string). | [optional] 
**LifecycleState** | Pointer to **string** | LifecycleState is the raw OCI listing lifecycle state, e.g. PUBLISHED. | [optional] 
**ListingID** | Pointer to **string** | ListingID is the ID of the Marketplace Publisher listing. | [optional] 
**ListingRevisionID** | Pointer to **string** | ListingRevisionID is the OCID of the mirrored listing revision. | [optional] 
**ListingRevisionStatus** | Pointer to **string** | ListingRevisionStatus is the raw revision status, e.g. PUBLISHED, PUBLISHED_AS_PRIVATE, NEW. | [optional] 
**ListingType** | Pointer to **string** | ListingType is the listing type, e.g. COMMUNITY, PARTNER, PRIVATE. | [optional] 
**LongDescription** | Pointer to **string** | LongDescription is the revision&#39;s long description. | [optional] 
**Name** | Pointer to **string** | Name is the listing display name. | [optional] 
**PackageType** | Pointer to **string** | PackageType is the listing package type, e.g. CONTAINER_IMAGE, HELM_CHART. | [optional] 
**PricingPlans** | Pointer to [**[]OracleListingPricingPlan**](OracleListingPricingPlan.md) | PricingPlans are the revision&#39;s pricing plans (OCI application listings only). | [optional] 
**PricingType** | Pointer to **string** | PricingType is the raw pricing type of the revision: FREE, BYOL or PAYGO (OCI application listings only). FREE and BYOL listings have no pricing plans. | [optional] 
**ShortDescription** | Pointer to **string** | ShortDescription is the revision&#39;s short description. | [optional] 
**SupportContacts** | Pointer to [**[]OracleSupportContact**](OracleSupportContact.md) | SupportContacts are the revision&#39;s support contacts. | [optional] 
**SupportLinks** | Pointer to [**[]OracleNamedLink**](OracleNamedLink.md) | SupportLinks are the revision&#39;s support links. | [optional] 
**Tagline** | Pointer to **string** | Tagline is the revision&#39;s tagline. | [optional] 
**UsageInformation** | Pointer to **string** | UsageInformation is the revision&#39;s usage instructions. | [optional] 
**Version** | Pointer to [**OracleListingVersion**](OracleListingVersion.md) | Version is the revision&#39;s version details. | [optional] 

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

### GetHeadline

`func (o *OracleMarketplaceProduct) GetHeadline() string`

GetHeadline returns the Headline field if non-nil, zero value otherwise.

### GetHeadlineOk

`func (o *OracleMarketplaceProduct) GetHeadlineOk() (*string, bool)`

GetHeadlineOk returns a tuple with the Headline field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetHeadline

`func (o *OracleMarketplaceProduct) SetHeadline(v string)`

SetHeadline sets Headline field to given value.

### HasHeadline

`func (o *OracleMarketplaceProduct) HasHeadline() bool`

HasHeadline returns a boolean if a field has been set.

### GetIconURL

`func (o *OracleMarketplaceProduct) GetIconURL() string`

GetIconURL returns the IconURL field if non-nil, zero value otherwise.

### GetIconURLOk

`func (o *OracleMarketplaceProduct) GetIconURLOk() (*string, bool)`

GetIconURLOk returns a tuple with the IconURL field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetIconURL

`func (o *OracleMarketplaceProduct) SetIconURL(v string)`

SetIconURL sets IconURL field to given value.

### HasIconURL

`func (o *OracleMarketplaceProduct) HasIconURL() bool`

HasIconURL returns a boolean if a field has been set.

### GetKeywords

`func (o *OracleMarketplaceProduct) GetKeywords() string`

GetKeywords returns the Keywords field if non-nil, zero value otherwise.

### GetKeywordsOk

`func (o *OracleMarketplaceProduct) GetKeywordsOk() (*string, bool)`

GetKeywordsOk returns a tuple with the Keywords field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetKeywords

`func (o *OracleMarketplaceProduct) SetKeywords(v string)`

SetKeywords sets Keywords field to given value.

### HasKeywords

`func (o *OracleMarketplaceProduct) HasKeywords() bool`

HasKeywords returns a boolean if a field has been set.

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

### GetListingRevisionID

`func (o *OracleMarketplaceProduct) GetListingRevisionID() string`

GetListingRevisionID returns the ListingRevisionID field if non-nil, zero value otherwise.

### GetListingRevisionIDOk

`func (o *OracleMarketplaceProduct) GetListingRevisionIDOk() (*string, bool)`

GetListingRevisionIDOk returns a tuple with the ListingRevisionID field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetListingRevisionID

`func (o *OracleMarketplaceProduct) SetListingRevisionID(v string)`

SetListingRevisionID sets ListingRevisionID field to given value.

### HasListingRevisionID

`func (o *OracleMarketplaceProduct) HasListingRevisionID() bool`

HasListingRevisionID returns a boolean if a field has been set.

### GetListingRevisionStatus

`func (o *OracleMarketplaceProduct) GetListingRevisionStatus() string`

GetListingRevisionStatus returns the ListingRevisionStatus field if non-nil, zero value otherwise.

### GetListingRevisionStatusOk

`func (o *OracleMarketplaceProduct) GetListingRevisionStatusOk() (*string, bool)`

GetListingRevisionStatusOk returns a tuple with the ListingRevisionStatus field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetListingRevisionStatus

`func (o *OracleMarketplaceProduct) SetListingRevisionStatus(v string)`

SetListingRevisionStatus sets ListingRevisionStatus field to given value.

### HasListingRevisionStatus

`func (o *OracleMarketplaceProduct) HasListingRevisionStatus() bool`

HasListingRevisionStatus returns a boolean if a field has been set.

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

### GetLongDescription

`func (o *OracleMarketplaceProduct) GetLongDescription() string`

GetLongDescription returns the LongDescription field if non-nil, zero value otherwise.

### GetLongDescriptionOk

`func (o *OracleMarketplaceProduct) GetLongDescriptionOk() (*string, bool)`

GetLongDescriptionOk returns a tuple with the LongDescription field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLongDescription

`func (o *OracleMarketplaceProduct) SetLongDescription(v string)`

SetLongDescription sets LongDescription field to given value.

### HasLongDescription

`func (o *OracleMarketplaceProduct) HasLongDescription() bool`

HasLongDescription returns a boolean if a field has been set.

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

### GetPricingPlans

`func (o *OracleMarketplaceProduct) GetPricingPlans() []OracleListingPricingPlan`

GetPricingPlans returns the PricingPlans field if non-nil, zero value otherwise.

### GetPricingPlansOk

`func (o *OracleMarketplaceProduct) GetPricingPlansOk() (*[]OracleListingPricingPlan, bool)`

GetPricingPlansOk returns a tuple with the PricingPlans field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPricingPlans

`func (o *OracleMarketplaceProduct) SetPricingPlans(v []OracleListingPricingPlan)`

SetPricingPlans sets PricingPlans field to given value.

### HasPricingPlans

`func (o *OracleMarketplaceProduct) HasPricingPlans() bool`

HasPricingPlans returns a boolean if a field has been set.

### GetPricingType

`func (o *OracleMarketplaceProduct) GetPricingType() string`

GetPricingType returns the PricingType field if non-nil, zero value otherwise.

### GetPricingTypeOk

`func (o *OracleMarketplaceProduct) GetPricingTypeOk() (*string, bool)`

GetPricingTypeOk returns a tuple with the PricingType field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPricingType

`func (o *OracleMarketplaceProduct) SetPricingType(v string)`

SetPricingType sets PricingType field to given value.

### HasPricingType

`func (o *OracleMarketplaceProduct) HasPricingType() bool`

HasPricingType returns a boolean if a field has been set.

### GetShortDescription

`func (o *OracleMarketplaceProduct) GetShortDescription() string`

GetShortDescription returns the ShortDescription field if non-nil, zero value otherwise.

### GetShortDescriptionOk

`func (o *OracleMarketplaceProduct) GetShortDescriptionOk() (*string, bool)`

GetShortDescriptionOk returns a tuple with the ShortDescription field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetShortDescription

`func (o *OracleMarketplaceProduct) SetShortDescription(v string)`

SetShortDescription sets ShortDescription field to given value.

### HasShortDescription

`func (o *OracleMarketplaceProduct) HasShortDescription() bool`

HasShortDescription returns a boolean if a field has been set.

### GetSupportContacts

`func (o *OracleMarketplaceProduct) GetSupportContacts() []OracleSupportContact`

GetSupportContacts returns the SupportContacts field if non-nil, zero value otherwise.

### GetSupportContactsOk

`func (o *OracleMarketplaceProduct) GetSupportContactsOk() (*[]OracleSupportContact, bool)`

GetSupportContactsOk returns a tuple with the SupportContacts field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSupportContacts

`func (o *OracleMarketplaceProduct) SetSupportContacts(v []OracleSupportContact)`

SetSupportContacts sets SupportContacts field to given value.

### HasSupportContacts

`func (o *OracleMarketplaceProduct) HasSupportContacts() bool`

HasSupportContacts returns a boolean if a field has been set.

### GetSupportLinks

`func (o *OracleMarketplaceProduct) GetSupportLinks() []OracleNamedLink`

GetSupportLinks returns the SupportLinks field if non-nil, zero value otherwise.

### GetSupportLinksOk

`func (o *OracleMarketplaceProduct) GetSupportLinksOk() (*[]OracleNamedLink, bool)`

GetSupportLinksOk returns a tuple with the SupportLinks field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSupportLinks

`func (o *OracleMarketplaceProduct) SetSupportLinks(v []OracleNamedLink)`

SetSupportLinks sets SupportLinks field to given value.

### HasSupportLinks

`func (o *OracleMarketplaceProduct) HasSupportLinks() bool`

HasSupportLinks returns a boolean if a field has been set.

### GetTagline

`func (o *OracleMarketplaceProduct) GetTagline() string`

GetTagline returns the Tagline field if non-nil, zero value otherwise.

### GetTaglineOk

`func (o *OracleMarketplaceProduct) GetTaglineOk() (*string, bool)`

GetTaglineOk returns a tuple with the Tagline field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTagline

`func (o *OracleMarketplaceProduct) SetTagline(v string)`

SetTagline sets Tagline field to given value.

### HasTagline

`func (o *OracleMarketplaceProduct) HasTagline() bool`

HasTagline returns a boolean if a field has been set.

### GetUsageInformation

`func (o *OracleMarketplaceProduct) GetUsageInformation() string`

GetUsageInformation returns the UsageInformation field if non-nil, zero value otherwise.

### GetUsageInformationOk

`func (o *OracleMarketplaceProduct) GetUsageInformationOk() (*string, bool)`

GetUsageInformationOk returns a tuple with the UsageInformation field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetUsageInformation

`func (o *OracleMarketplaceProduct) SetUsageInformation(v string)`

SetUsageInformation sets UsageInformation field to given value.

### HasUsageInformation

`func (o *OracleMarketplaceProduct) HasUsageInformation() bool`

HasUsageInformation returns a boolean if a field has been set.

### GetVersion

`func (o *OracleMarketplaceProduct) GetVersion() OracleListingVersion`

GetVersion returns the Version field if non-nil, zero value otherwise.

### GetVersionOk

`func (o *OracleMarketplaceProduct) GetVersionOk() (*OracleListingVersion, bool)`

GetVersionOk returns a tuple with the Version field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetVersion

`func (o *OracleMarketplaceProduct) SetVersion(v OracleListingVersion)`

SetVersion sets Version field to given value.

### HasVersion

`func (o *OracleMarketplaceProduct) HasVersion() bool`

HasVersion returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


