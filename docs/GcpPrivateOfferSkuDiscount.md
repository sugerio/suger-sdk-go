# GcpPrivateOfferSkuDiscount

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Discount** | Pointer to [**GcpMarketplacePrivateOfferPriceModelDiscount**](GcpMarketplacePrivateOfferPriceModelDiscount.md) | Discount contains the discount percentage for this SKU. | [optional] 
**Sku** | Pointer to **string** | Sku is the full GCP SKU resource name. Format: projects/{project}/services/{service}/skus/{sku_id} Example: projects/389988413652/services/suger-test-product.endpoints.suger-private.cloud.goog/skus/6433-8887-7596 | [optional] 

## Methods

### NewGcpPrivateOfferSkuDiscount

`func NewGcpPrivateOfferSkuDiscount() *GcpPrivateOfferSkuDiscount`

NewGcpPrivateOfferSkuDiscount instantiates a new GcpPrivateOfferSkuDiscount object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewGcpPrivateOfferSkuDiscountWithDefaults

`func NewGcpPrivateOfferSkuDiscountWithDefaults() *GcpPrivateOfferSkuDiscount`

NewGcpPrivateOfferSkuDiscountWithDefaults instantiates a new GcpPrivateOfferSkuDiscount object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetDiscount

`func (o *GcpPrivateOfferSkuDiscount) GetDiscount() GcpMarketplacePrivateOfferPriceModelDiscount`

GetDiscount returns the Discount field if non-nil, zero value otherwise.

### GetDiscountOk

`func (o *GcpPrivateOfferSkuDiscount) GetDiscountOk() (*GcpMarketplacePrivateOfferPriceModelDiscount, bool)`

GetDiscountOk returns a tuple with the Discount field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDiscount

`func (o *GcpPrivateOfferSkuDiscount) SetDiscount(v GcpMarketplacePrivateOfferPriceModelDiscount)`

SetDiscount sets Discount field to given value.

### HasDiscount

`func (o *GcpPrivateOfferSkuDiscount) HasDiscount() bool`

HasDiscount returns a boolean if a field has been set.

### GetSku

`func (o *GcpPrivateOfferSkuDiscount) GetSku() string`

GetSku returns the Sku field if non-nil, zero value otherwise.

### GetSkuOk

`func (o *GcpPrivateOfferSkuDiscount) GetSkuOk() (*string, bool)`

GetSkuOk returns a tuple with the Sku field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSku

`func (o *GcpPrivateOfferSkuDiscount) SetSku(v string)`

SetSku sets Sku field to given value.

### HasSku

`func (o *GcpPrivateOfferSkuDiscount) HasSku() bool`

HasSku returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


