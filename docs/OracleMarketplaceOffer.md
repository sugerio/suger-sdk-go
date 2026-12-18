# OracleMarketplaceOffer

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**BuyerAdditionalContacts** | Pointer to [**[]OracleContact**](OracleContact.md) | BuyerAdditionalContacts are the buyer&#39;s other contacts (buyerInformation.additionalContacts). | [optional] 
**BuyerCompanyName** | Pointer to **string** | BuyerCompanyName is the buyer&#39;s company name (buyerInformation.companyName). | [optional] 
**BuyerPrimaryContact** | Pointer to [**OracleContact**](OracleContact.md) | BuyerPrimaryContact is the buyer&#39;s primary contact (buyerInformation.primaryContact). | [optional] 
**BuyerTenancyOCID** | Pointer to **string** | BuyerTenancyOCID is the buyer&#39;s tenancy OCID (Offer.buyerCompartmentId), the dedup key for the buyer record. | [optional] 
**Description** | Pointer to **string** | Description is the offer description. | [optional] 
**DisplayName** | Pointer to **string** | DisplayName is the offer display name. | [optional] 
**Duration** | Pointer to **string** | Duration is the ISO-8601 contract duration after the start date. On create any ISO-8601 designator is accepted (P1Y, P6M, P30D) and normalized to the day-based form Oracle requires (P365D); offers mirrored from Oracle carry Oracle&#39;s stored value. | [optional] 
**LifecycleDetails** | Pointer to **string** | LifecycleDetails is Oracle&#39;s free-text detail for the current state — on a FAILED_SEND offer it carries the rejection reason (e.g. DURATION_IS_INVALID, TIME_ACCEPT_BY_IS_INVALID, LISTING_IS_INVALID). | [optional] 
**LifecycleState** | Pointer to **string** | LifecycleState is the raw Oracle lifecycle state (e.g. ACTIVE). | [optional] 
**OfferID** | Pointer to **string** | OfferID is the OCID of the private offer (Offer.id). | [optional] 
**OfferStatus** | Pointer to **string** | OfferStatus is the raw Oracle offerStatus, preserved verbatim so a mapping correction is a re-sync, not a migration (e.g. DRAFT, PENDING_BUYER, ACCEPTED). | [optional] 
**Pricing** | Pointer to [**OracleOfferPricing**](OracleOfferPricing.md) | Pricing carries the offer&#39;s currency, total amount, and billing cycle. | [optional] 
**ResolvedProductIDs** | Pointer to **[]string** | ResolvedProductIDs are the Suger product IDs of all bundle listings that resolved to a synced product, so the full product set of a multi-listing deal stays queryable. The offer&#39;s primary ProductID is the first of these. | [optional] 
**ResourceBundles** | Pointer to [**[]OracleOfferResourceBundle**](OracleOfferResourceBundle.md) | ResourceBundles are the offer&#39;s resource bundles, preserved verbatim. A multi-listing deal stays one offer record with the full bundle list. | [optional] 
**SellerAdditionalContacts** | Pointer to [**[]OracleContact**](OracleContact.md) | SellerAdditionalContacts are the seller&#39;s other contacts (sellerInformation.additionalContacts). | [optional] 
**SellerPrimaryContact** | Pointer to [**OracleContact**](OracleContact.md) | SellerPrimaryContact is the seller&#39;s primary contact (sellerInformation.primaryContact). | [optional] 
**SellerTenancyOCID** | Pointer to **string** | SellerTenancyOCID is the seller&#39;s tenancy OCID (Offer.sellerCompartmentId). | [optional] 
**SubscriptionID** | Pointer to **string** | SubscriptionID is the buyer&#39;s Universal Credits subscription reference. Reserved — empty in this engine; populated when billing scope lands. | [optional] 
**TimeAcceptBy** | Pointer to **time.Time** | TimeAcceptBy is the deadline for the buyer to accept the offer. | [optional] 
**TimeAccepted** | Pointer to **time.Time** | TimeAccepted is when the buyer accepted; nil until accepted. | [optional] 
**TimeEndDate** | Pointer to **time.Time** | TimeEndDate is the requested contract end when the seller picks \&quot;end on a specific date\&quot;. Create-time input only: OCI has no end-date field, so it is converted to a day-based Duration relative to TimeStartDate (or to the creation time when billing starts on acceptance). Takes precedence over Duration when both are set. Not populated from Oracle on sync. | [optional] 
**TimeOfferEnd** | Pointer to **time.Time** | TimeOfferEnd is when the accepted offer ends; nil until accepted. | [optional] 
**TimeStartDate** | Pointer to **time.Time** | TimeStartDate is when the accepted offer becomes active. Nil means billing starts on acceptance (the field is omitted from the OCI create request). | [optional] 

## Methods

### NewOracleMarketplaceOffer

`func NewOracleMarketplaceOffer() *OracleMarketplaceOffer`

NewOracleMarketplaceOffer instantiates a new OracleMarketplaceOffer object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewOracleMarketplaceOfferWithDefaults

`func NewOracleMarketplaceOfferWithDefaults() *OracleMarketplaceOffer`

NewOracleMarketplaceOfferWithDefaults instantiates a new OracleMarketplaceOffer object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetBuyerAdditionalContacts

`func (o *OracleMarketplaceOffer) GetBuyerAdditionalContacts() []OracleContact`

GetBuyerAdditionalContacts returns the BuyerAdditionalContacts field if non-nil, zero value otherwise.

### GetBuyerAdditionalContactsOk

`func (o *OracleMarketplaceOffer) GetBuyerAdditionalContactsOk() (*[]OracleContact, bool)`

GetBuyerAdditionalContactsOk returns a tuple with the BuyerAdditionalContacts field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetBuyerAdditionalContacts

`func (o *OracleMarketplaceOffer) SetBuyerAdditionalContacts(v []OracleContact)`

SetBuyerAdditionalContacts sets BuyerAdditionalContacts field to given value.

### HasBuyerAdditionalContacts

`func (o *OracleMarketplaceOffer) HasBuyerAdditionalContacts() bool`

HasBuyerAdditionalContacts returns a boolean if a field has been set.

### GetBuyerCompanyName

`func (o *OracleMarketplaceOffer) GetBuyerCompanyName() string`

GetBuyerCompanyName returns the BuyerCompanyName field if non-nil, zero value otherwise.

### GetBuyerCompanyNameOk

`func (o *OracleMarketplaceOffer) GetBuyerCompanyNameOk() (*string, bool)`

GetBuyerCompanyNameOk returns a tuple with the BuyerCompanyName field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetBuyerCompanyName

`func (o *OracleMarketplaceOffer) SetBuyerCompanyName(v string)`

SetBuyerCompanyName sets BuyerCompanyName field to given value.

### HasBuyerCompanyName

`func (o *OracleMarketplaceOffer) HasBuyerCompanyName() bool`

HasBuyerCompanyName returns a boolean if a field has been set.

### GetBuyerPrimaryContact

`func (o *OracleMarketplaceOffer) GetBuyerPrimaryContact() OracleContact`

GetBuyerPrimaryContact returns the BuyerPrimaryContact field if non-nil, zero value otherwise.

### GetBuyerPrimaryContactOk

`func (o *OracleMarketplaceOffer) GetBuyerPrimaryContactOk() (*OracleContact, bool)`

GetBuyerPrimaryContactOk returns a tuple with the BuyerPrimaryContact field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetBuyerPrimaryContact

`func (o *OracleMarketplaceOffer) SetBuyerPrimaryContact(v OracleContact)`

SetBuyerPrimaryContact sets BuyerPrimaryContact field to given value.

### HasBuyerPrimaryContact

`func (o *OracleMarketplaceOffer) HasBuyerPrimaryContact() bool`

HasBuyerPrimaryContact returns a boolean if a field has been set.

### GetBuyerTenancyOCID

`func (o *OracleMarketplaceOffer) GetBuyerTenancyOCID() string`

GetBuyerTenancyOCID returns the BuyerTenancyOCID field if non-nil, zero value otherwise.

### GetBuyerTenancyOCIDOk

`func (o *OracleMarketplaceOffer) GetBuyerTenancyOCIDOk() (*string, bool)`

GetBuyerTenancyOCIDOk returns a tuple with the BuyerTenancyOCID field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetBuyerTenancyOCID

`func (o *OracleMarketplaceOffer) SetBuyerTenancyOCID(v string)`

SetBuyerTenancyOCID sets BuyerTenancyOCID field to given value.

### HasBuyerTenancyOCID

`func (o *OracleMarketplaceOffer) HasBuyerTenancyOCID() bool`

HasBuyerTenancyOCID returns a boolean if a field has been set.

### GetDescription

`func (o *OracleMarketplaceOffer) GetDescription() string`

GetDescription returns the Description field if non-nil, zero value otherwise.

### GetDescriptionOk

`func (o *OracleMarketplaceOffer) GetDescriptionOk() (*string, bool)`

GetDescriptionOk returns a tuple with the Description field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDescription

`func (o *OracleMarketplaceOffer) SetDescription(v string)`

SetDescription sets Description field to given value.

### HasDescription

`func (o *OracleMarketplaceOffer) HasDescription() bool`

HasDescription returns a boolean if a field has been set.

### GetDisplayName

`func (o *OracleMarketplaceOffer) GetDisplayName() string`

GetDisplayName returns the DisplayName field if non-nil, zero value otherwise.

### GetDisplayNameOk

`func (o *OracleMarketplaceOffer) GetDisplayNameOk() (*string, bool)`

GetDisplayNameOk returns a tuple with the DisplayName field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDisplayName

`func (o *OracleMarketplaceOffer) SetDisplayName(v string)`

SetDisplayName sets DisplayName field to given value.

### HasDisplayName

`func (o *OracleMarketplaceOffer) HasDisplayName() bool`

HasDisplayName returns a boolean if a field has been set.

### GetDuration

`func (o *OracleMarketplaceOffer) GetDuration() string`

GetDuration returns the Duration field if non-nil, zero value otherwise.

### GetDurationOk

`func (o *OracleMarketplaceOffer) GetDurationOk() (*string, bool)`

GetDurationOk returns a tuple with the Duration field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDuration

`func (o *OracleMarketplaceOffer) SetDuration(v string)`

SetDuration sets Duration field to given value.

### HasDuration

`func (o *OracleMarketplaceOffer) HasDuration() bool`

HasDuration returns a boolean if a field has been set.

### GetLifecycleDetails

`func (o *OracleMarketplaceOffer) GetLifecycleDetails() string`

GetLifecycleDetails returns the LifecycleDetails field if non-nil, zero value otherwise.

### GetLifecycleDetailsOk

`func (o *OracleMarketplaceOffer) GetLifecycleDetailsOk() (*string, bool)`

GetLifecycleDetailsOk returns a tuple with the LifecycleDetails field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLifecycleDetails

`func (o *OracleMarketplaceOffer) SetLifecycleDetails(v string)`

SetLifecycleDetails sets LifecycleDetails field to given value.

### HasLifecycleDetails

`func (o *OracleMarketplaceOffer) HasLifecycleDetails() bool`

HasLifecycleDetails returns a boolean if a field has been set.

### GetLifecycleState

`func (o *OracleMarketplaceOffer) GetLifecycleState() string`

GetLifecycleState returns the LifecycleState field if non-nil, zero value otherwise.

### GetLifecycleStateOk

`func (o *OracleMarketplaceOffer) GetLifecycleStateOk() (*string, bool)`

GetLifecycleStateOk returns a tuple with the LifecycleState field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLifecycleState

`func (o *OracleMarketplaceOffer) SetLifecycleState(v string)`

SetLifecycleState sets LifecycleState field to given value.

### HasLifecycleState

`func (o *OracleMarketplaceOffer) HasLifecycleState() bool`

HasLifecycleState returns a boolean if a field has been set.

### GetOfferID

`func (o *OracleMarketplaceOffer) GetOfferID() string`

GetOfferID returns the OfferID field if non-nil, zero value otherwise.

### GetOfferIDOk

`func (o *OracleMarketplaceOffer) GetOfferIDOk() (*string, bool)`

GetOfferIDOk returns a tuple with the OfferID field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetOfferID

`func (o *OracleMarketplaceOffer) SetOfferID(v string)`

SetOfferID sets OfferID field to given value.

### HasOfferID

`func (o *OracleMarketplaceOffer) HasOfferID() bool`

HasOfferID returns a boolean if a field has been set.

### GetOfferStatus

`func (o *OracleMarketplaceOffer) GetOfferStatus() string`

GetOfferStatus returns the OfferStatus field if non-nil, zero value otherwise.

### GetOfferStatusOk

`func (o *OracleMarketplaceOffer) GetOfferStatusOk() (*string, bool)`

GetOfferStatusOk returns a tuple with the OfferStatus field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetOfferStatus

`func (o *OracleMarketplaceOffer) SetOfferStatus(v string)`

SetOfferStatus sets OfferStatus field to given value.

### HasOfferStatus

`func (o *OracleMarketplaceOffer) HasOfferStatus() bool`

HasOfferStatus returns a boolean if a field has been set.

### GetPricing

`func (o *OracleMarketplaceOffer) GetPricing() OracleOfferPricing`

GetPricing returns the Pricing field if non-nil, zero value otherwise.

### GetPricingOk

`func (o *OracleMarketplaceOffer) GetPricingOk() (*OracleOfferPricing, bool)`

GetPricingOk returns a tuple with the Pricing field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPricing

`func (o *OracleMarketplaceOffer) SetPricing(v OracleOfferPricing)`

SetPricing sets Pricing field to given value.

### HasPricing

`func (o *OracleMarketplaceOffer) HasPricing() bool`

HasPricing returns a boolean if a field has been set.

### GetResolvedProductIDs

`func (o *OracleMarketplaceOffer) GetResolvedProductIDs() []string`

GetResolvedProductIDs returns the ResolvedProductIDs field if non-nil, zero value otherwise.

### GetResolvedProductIDsOk

`func (o *OracleMarketplaceOffer) GetResolvedProductIDsOk() (*[]string, bool)`

GetResolvedProductIDsOk returns a tuple with the ResolvedProductIDs field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetResolvedProductIDs

`func (o *OracleMarketplaceOffer) SetResolvedProductIDs(v []string)`

SetResolvedProductIDs sets ResolvedProductIDs field to given value.

### HasResolvedProductIDs

`func (o *OracleMarketplaceOffer) HasResolvedProductIDs() bool`

HasResolvedProductIDs returns a boolean if a field has been set.

### GetResourceBundles

`func (o *OracleMarketplaceOffer) GetResourceBundles() []OracleOfferResourceBundle`

GetResourceBundles returns the ResourceBundles field if non-nil, zero value otherwise.

### GetResourceBundlesOk

`func (o *OracleMarketplaceOffer) GetResourceBundlesOk() (*[]OracleOfferResourceBundle, bool)`

GetResourceBundlesOk returns a tuple with the ResourceBundles field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetResourceBundles

`func (o *OracleMarketplaceOffer) SetResourceBundles(v []OracleOfferResourceBundle)`

SetResourceBundles sets ResourceBundles field to given value.

### HasResourceBundles

`func (o *OracleMarketplaceOffer) HasResourceBundles() bool`

HasResourceBundles returns a boolean if a field has been set.

### GetSellerAdditionalContacts

`func (o *OracleMarketplaceOffer) GetSellerAdditionalContacts() []OracleContact`

GetSellerAdditionalContacts returns the SellerAdditionalContacts field if non-nil, zero value otherwise.

### GetSellerAdditionalContactsOk

`func (o *OracleMarketplaceOffer) GetSellerAdditionalContactsOk() (*[]OracleContact, bool)`

GetSellerAdditionalContactsOk returns a tuple with the SellerAdditionalContacts field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSellerAdditionalContacts

`func (o *OracleMarketplaceOffer) SetSellerAdditionalContacts(v []OracleContact)`

SetSellerAdditionalContacts sets SellerAdditionalContacts field to given value.

### HasSellerAdditionalContacts

`func (o *OracleMarketplaceOffer) HasSellerAdditionalContacts() bool`

HasSellerAdditionalContacts returns a boolean if a field has been set.

### GetSellerPrimaryContact

`func (o *OracleMarketplaceOffer) GetSellerPrimaryContact() OracleContact`

GetSellerPrimaryContact returns the SellerPrimaryContact field if non-nil, zero value otherwise.

### GetSellerPrimaryContactOk

`func (o *OracleMarketplaceOffer) GetSellerPrimaryContactOk() (*OracleContact, bool)`

GetSellerPrimaryContactOk returns a tuple with the SellerPrimaryContact field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSellerPrimaryContact

`func (o *OracleMarketplaceOffer) SetSellerPrimaryContact(v OracleContact)`

SetSellerPrimaryContact sets SellerPrimaryContact field to given value.

### HasSellerPrimaryContact

`func (o *OracleMarketplaceOffer) HasSellerPrimaryContact() bool`

HasSellerPrimaryContact returns a boolean if a field has been set.

### GetSellerTenancyOCID

`func (o *OracleMarketplaceOffer) GetSellerTenancyOCID() string`

GetSellerTenancyOCID returns the SellerTenancyOCID field if non-nil, zero value otherwise.

### GetSellerTenancyOCIDOk

`func (o *OracleMarketplaceOffer) GetSellerTenancyOCIDOk() (*string, bool)`

GetSellerTenancyOCIDOk returns a tuple with the SellerTenancyOCID field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSellerTenancyOCID

`func (o *OracleMarketplaceOffer) SetSellerTenancyOCID(v string)`

SetSellerTenancyOCID sets SellerTenancyOCID field to given value.

### HasSellerTenancyOCID

`func (o *OracleMarketplaceOffer) HasSellerTenancyOCID() bool`

HasSellerTenancyOCID returns a boolean if a field has been set.

### GetSubscriptionID

`func (o *OracleMarketplaceOffer) GetSubscriptionID() string`

GetSubscriptionID returns the SubscriptionID field if non-nil, zero value otherwise.

### GetSubscriptionIDOk

`func (o *OracleMarketplaceOffer) GetSubscriptionIDOk() (*string, bool)`

GetSubscriptionIDOk returns a tuple with the SubscriptionID field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSubscriptionID

`func (o *OracleMarketplaceOffer) SetSubscriptionID(v string)`

SetSubscriptionID sets SubscriptionID field to given value.

### HasSubscriptionID

`func (o *OracleMarketplaceOffer) HasSubscriptionID() bool`

HasSubscriptionID returns a boolean if a field has been set.

### GetTimeAcceptBy

`func (o *OracleMarketplaceOffer) GetTimeAcceptBy() time.Time`

GetTimeAcceptBy returns the TimeAcceptBy field if non-nil, zero value otherwise.

### GetTimeAcceptByOk

`func (o *OracleMarketplaceOffer) GetTimeAcceptByOk() (*time.Time, bool)`

GetTimeAcceptByOk returns a tuple with the TimeAcceptBy field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTimeAcceptBy

`func (o *OracleMarketplaceOffer) SetTimeAcceptBy(v time.Time)`

SetTimeAcceptBy sets TimeAcceptBy field to given value.

### HasTimeAcceptBy

`func (o *OracleMarketplaceOffer) HasTimeAcceptBy() bool`

HasTimeAcceptBy returns a boolean if a field has been set.

### GetTimeAccepted

`func (o *OracleMarketplaceOffer) GetTimeAccepted() time.Time`

GetTimeAccepted returns the TimeAccepted field if non-nil, zero value otherwise.

### GetTimeAcceptedOk

`func (o *OracleMarketplaceOffer) GetTimeAcceptedOk() (*time.Time, bool)`

GetTimeAcceptedOk returns a tuple with the TimeAccepted field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTimeAccepted

`func (o *OracleMarketplaceOffer) SetTimeAccepted(v time.Time)`

SetTimeAccepted sets TimeAccepted field to given value.

### HasTimeAccepted

`func (o *OracleMarketplaceOffer) HasTimeAccepted() bool`

HasTimeAccepted returns a boolean if a field has been set.

### GetTimeEndDate

`func (o *OracleMarketplaceOffer) GetTimeEndDate() time.Time`

GetTimeEndDate returns the TimeEndDate field if non-nil, zero value otherwise.

### GetTimeEndDateOk

`func (o *OracleMarketplaceOffer) GetTimeEndDateOk() (*time.Time, bool)`

GetTimeEndDateOk returns a tuple with the TimeEndDate field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTimeEndDate

`func (o *OracleMarketplaceOffer) SetTimeEndDate(v time.Time)`

SetTimeEndDate sets TimeEndDate field to given value.

### HasTimeEndDate

`func (o *OracleMarketplaceOffer) HasTimeEndDate() bool`

HasTimeEndDate returns a boolean if a field has been set.

### GetTimeOfferEnd

`func (o *OracleMarketplaceOffer) GetTimeOfferEnd() time.Time`

GetTimeOfferEnd returns the TimeOfferEnd field if non-nil, zero value otherwise.

### GetTimeOfferEndOk

`func (o *OracleMarketplaceOffer) GetTimeOfferEndOk() (*time.Time, bool)`

GetTimeOfferEndOk returns a tuple with the TimeOfferEnd field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTimeOfferEnd

`func (o *OracleMarketplaceOffer) SetTimeOfferEnd(v time.Time)`

SetTimeOfferEnd sets TimeOfferEnd field to given value.

### HasTimeOfferEnd

`func (o *OracleMarketplaceOffer) HasTimeOfferEnd() bool`

HasTimeOfferEnd returns a boolean if a field has been set.

### GetTimeStartDate

`func (o *OracleMarketplaceOffer) GetTimeStartDate() time.Time`

GetTimeStartDate returns the TimeStartDate field if non-nil, zero value otherwise.

### GetTimeStartDateOk

`func (o *OracleMarketplaceOffer) GetTimeStartDateOk() (*time.Time, bool)`

GetTimeStartDateOk returns a tuple with the TimeStartDate field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTimeStartDate

`func (o *OracleMarketplaceOffer) SetTimeStartDate(v time.Time)`

SetTimeStartDate sets TimeStartDate field to given value.

### HasTimeStartDate

`func (o *OracleMarketplaceOffer) HasTimeStartDate() bool`

HasTimeStartDate returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


