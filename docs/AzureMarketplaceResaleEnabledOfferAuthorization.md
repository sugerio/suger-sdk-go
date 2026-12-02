# AzureMarketplaceResaleEnabledOfferAuthorization

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Schema** | Pointer to **string** |  | [optional] 
**AuthorizationStatus** | Pointer to [**AzureMarketplaceResaleEnabledOfferAuthorizationStatus**](AzureMarketplaceResaleEnabledOfferAuthorizationStatus.md) |  | [optional] 
**CustomerMarkets** | Pointer to **[]string** | ISO 3166 country codes, lowercase, 2-3 letters each (price-and-availability-market shape). | [optional] 
**Id** | Pointer to **string** | in format of \&quot;resale-enabled-offer-authorization/&lt;durable-id&gt;\&quot;; assigned by Microsoft on create. | [optional] 
**Product** | Pointer to **string** | in format of \&quot;product/&lt;product-durable-id&gt;\&quot; | [optional] 
**ProductPublisherId** | Pointer to **string** |  | [optional] 
**ResalePartnerId** | Pointer to **string** |  | [optional] 
**ResourceName** | Pointer to **string** |  | [optional] 
**SugerConfigureJobId** | Pointer to **string** | Suger-only (never sent): configure jobId of the in-flight create or revoke. | [optional] 
**Validations** | Pointer to [**[]AzureMarketplaceValidation**](AzureMarketplaceValidation.md) |  | [optional] 

## Methods

### NewAzureMarketplaceResaleEnabledOfferAuthorization

`func NewAzureMarketplaceResaleEnabledOfferAuthorization() *AzureMarketplaceResaleEnabledOfferAuthorization`

NewAzureMarketplaceResaleEnabledOfferAuthorization instantiates a new AzureMarketplaceResaleEnabledOfferAuthorization object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewAzureMarketplaceResaleEnabledOfferAuthorizationWithDefaults

`func NewAzureMarketplaceResaleEnabledOfferAuthorizationWithDefaults() *AzureMarketplaceResaleEnabledOfferAuthorization`

NewAzureMarketplaceResaleEnabledOfferAuthorizationWithDefaults instantiates a new AzureMarketplaceResaleEnabledOfferAuthorization object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetSchema

`func (o *AzureMarketplaceResaleEnabledOfferAuthorization) GetSchema() string`

GetSchema returns the Schema field if non-nil, zero value otherwise.

### GetSchemaOk

`func (o *AzureMarketplaceResaleEnabledOfferAuthorization) GetSchemaOk() (*string, bool)`

GetSchemaOk returns a tuple with the Schema field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSchema

`func (o *AzureMarketplaceResaleEnabledOfferAuthorization) SetSchema(v string)`

SetSchema sets Schema field to given value.

### HasSchema

`func (o *AzureMarketplaceResaleEnabledOfferAuthorization) HasSchema() bool`

HasSchema returns a boolean if a field has been set.

### GetAuthorizationStatus

`func (o *AzureMarketplaceResaleEnabledOfferAuthorization) GetAuthorizationStatus() AzureMarketplaceResaleEnabledOfferAuthorizationStatus`

GetAuthorizationStatus returns the AuthorizationStatus field if non-nil, zero value otherwise.

### GetAuthorizationStatusOk

`func (o *AzureMarketplaceResaleEnabledOfferAuthorization) GetAuthorizationStatusOk() (*AzureMarketplaceResaleEnabledOfferAuthorizationStatus, bool)`

GetAuthorizationStatusOk returns a tuple with the AuthorizationStatus field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAuthorizationStatus

`func (o *AzureMarketplaceResaleEnabledOfferAuthorization) SetAuthorizationStatus(v AzureMarketplaceResaleEnabledOfferAuthorizationStatus)`

SetAuthorizationStatus sets AuthorizationStatus field to given value.

### HasAuthorizationStatus

`func (o *AzureMarketplaceResaleEnabledOfferAuthorization) HasAuthorizationStatus() bool`

HasAuthorizationStatus returns a boolean if a field has been set.

### GetCustomerMarkets

`func (o *AzureMarketplaceResaleEnabledOfferAuthorization) GetCustomerMarkets() []string`

GetCustomerMarkets returns the CustomerMarkets field if non-nil, zero value otherwise.

### GetCustomerMarketsOk

`func (o *AzureMarketplaceResaleEnabledOfferAuthorization) GetCustomerMarketsOk() (*[]string, bool)`

GetCustomerMarketsOk returns a tuple with the CustomerMarkets field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCustomerMarkets

`func (o *AzureMarketplaceResaleEnabledOfferAuthorization) SetCustomerMarkets(v []string)`

SetCustomerMarkets sets CustomerMarkets field to given value.

### HasCustomerMarkets

`func (o *AzureMarketplaceResaleEnabledOfferAuthorization) HasCustomerMarkets() bool`

HasCustomerMarkets returns a boolean if a field has been set.

### GetId

`func (o *AzureMarketplaceResaleEnabledOfferAuthorization) GetId() string`

GetId returns the Id field if non-nil, zero value otherwise.

### GetIdOk

`func (o *AzureMarketplaceResaleEnabledOfferAuthorization) GetIdOk() (*string, bool)`

GetIdOk returns a tuple with the Id field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetId

`func (o *AzureMarketplaceResaleEnabledOfferAuthorization) SetId(v string)`

SetId sets Id field to given value.

### HasId

`func (o *AzureMarketplaceResaleEnabledOfferAuthorization) HasId() bool`

HasId returns a boolean if a field has been set.

### GetProduct

`func (o *AzureMarketplaceResaleEnabledOfferAuthorization) GetProduct() string`

GetProduct returns the Product field if non-nil, zero value otherwise.

### GetProductOk

`func (o *AzureMarketplaceResaleEnabledOfferAuthorization) GetProductOk() (*string, bool)`

GetProductOk returns a tuple with the Product field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetProduct

`func (o *AzureMarketplaceResaleEnabledOfferAuthorization) SetProduct(v string)`

SetProduct sets Product field to given value.

### HasProduct

`func (o *AzureMarketplaceResaleEnabledOfferAuthorization) HasProduct() bool`

HasProduct returns a boolean if a field has been set.

### GetProductPublisherId

`func (o *AzureMarketplaceResaleEnabledOfferAuthorization) GetProductPublisherId() string`

GetProductPublisherId returns the ProductPublisherId field if non-nil, zero value otherwise.

### GetProductPublisherIdOk

`func (o *AzureMarketplaceResaleEnabledOfferAuthorization) GetProductPublisherIdOk() (*string, bool)`

GetProductPublisherIdOk returns a tuple with the ProductPublisherId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetProductPublisherId

`func (o *AzureMarketplaceResaleEnabledOfferAuthorization) SetProductPublisherId(v string)`

SetProductPublisherId sets ProductPublisherId field to given value.

### HasProductPublisherId

`func (o *AzureMarketplaceResaleEnabledOfferAuthorization) HasProductPublisherId() bool`

HasProductPublisherId returns a boolean if a field has been set.

### GetResalePartnerId

`func (o *AzureMarketplaceResaleEnabledOfferAuthorization) GetResalePartnerId() string`

GetResalePartnerId returns the ResalePartnerId field if non-nil, zero value otherwise.

### GetResalePartnerIdOk

`func (o *AzureMarketplaceResaleEnabledOfferAuthorization) GetResalePartnerIdOk() (*string, bool)`

GetResalePartnerIdOk returns a tuple with the ResalePartnerId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetResalePartnerId

`func (o *AzureMarketplaceResaleEnabledOfferAuthorization) SetResalePartnerId(v string)`

SetResalePartnerId sets ResalePartnerId field to given value.

### HasResalePartnerId

`func (o *AzureMarketplaceResaleEnabledOfferAuthorization) HasResalePartnerId() bool`

HasResalePartnerId returns a boolean if a field has been set.

### GetResourceName

`func (o *AzureMarketplaceResaleEnabledOfferAuthorization) GetResourceName() string`

GetResourceName returns the ResourceName field if non-nil, zero value otherwise.

### GetResourceNameOk

`func (o *AzureMarketplaceResaleEnabledOfferAuthorization) GetResourceNameOk() (*string, bool)`

GetResourceNameOk returns a tuple with the ResourceName field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetResourceName

`func (o *AzureMarketplaceResaleEnabledOfferAuthorization) SetResourceName(v string)`

SetResourceName sets ResourceName field to given value.

### HasResourceName

`func (o *AzureMarketplaceResaleEnabledOfferAuthorization) HasResourceName() bool`

HasResourceName returns a boolean if a field has been set.

### GetSugerConfigureJobId

`func (o *AzureMarketplaceResaleEnabledOfferAuthorization) GetSugerConfigureJobId() string`

GetSugerConfigureJobId returns the SugerConfigureJobId field if non-nil, zero value otherwise.

### GetSugerConfigureJobIdOk

`func (o *AzureMarketplaceResaleEnabledOfferAuthorization) GetSugerConfigureJobIdOk() (*string, bool)`

GetSugerConfigureJobIdOk returns a tuple with the SugerConfigureJobId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSugerConfigureJobId

`func (o *AzureMarketplaceResaleEnabledOfferAuthorization) SetSugerConfigureJobId(v string)`

SetSugerConfigureJobId sets SugerConfigureJobId field to given value.

### HasSugerConfigureJobId

`func (o *AzureMarketplaceResaleEnabledOfferAuthorization) HasSugerConfigureJobId() bool`

HasSugerConfigureJobId returns a boolean if a field has been set.

### GetValidations

`func (o *AzureMarketplaceResaleEnabledOfferAuthorization) GetValidations() []AzureMarketplaceValidation`

GetValidations returns the Validations field if non-nil, zero value otherwise.

### GetValidationsOk

`func (o *AzureMarketplaceResaleEnabledOfferAuthorization) GetValidationsOk() (*[]AzureMarketplaceValidation, bool)`

GetValidationsOk returns a tuple with the Validations field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetValidations

`func (o *AzureMarketplaceResaleEnabledOfferAuthorization) SetValidations(v []AzureMarketplaceValidation)`

SetValidations sets Validations field to given value.

### HasValidations

`func (o *AzureMarketplaceResaleEnabledOfferAuthorization) HasValidations() bool`

HasValidations returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


