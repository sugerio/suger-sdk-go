# GithubComSugerioMarketplaceServicePkgIntegrationAceTypesExpectedCustomerSpend

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Amount** | Pointer to **string** | Represents the estimated monthly revenue that the partner expects to earn from the opportunity. This helps in forecasting financial returns. Type: String Pattern: ^(0|([1-9][0-9]{0,30}))(\\.[0-9]{0,2})?$ Required: Yes | [optional] 
**CurrencyCode** | Pointer to **string** | Indicates the currency in which the revenue estimate is provided. This helps in understanding the financial impact across different markets. Type: String Pattern: ^USD$ Valid Values: USD | EUR | GBP | AUD | CAD | CNY | NZD | INR | JPY | CHF | SEK | AED | AFN | ALL | AMD | ANG | AOA | ARS | AWG | AZN | BAM | BBD | BDT | BGN | BHD | BIF | BMD | BND | BOB | BOV | BRL | BSD | BTN | BWP | BYN | BZD | CDF | CHE | CHW | CLF | CLP | COP | COU | CRC | CUC | CUP | CVE | CZK | DJF | DKK | DOP | DZD | EGP | ERN | ETB | FJD | FKP | GEL | GHS | GIP | GMD | GNF | GTQ | GYD | HKD | HNL | HRK | HTG | HUF | IDR | ILS | IQD | IRR | ISK | JMD | JOD | KES | KGS | KHR | KMF | KPW | KRW | KWD | KYD | KZT | LAK | LBP | LKR | LRD | LSL | LYD | MAD | MDL | MGA | MKD | MMK | MNT | MOP | MRU | MUR | MVR | MWK | MXN | MXV | MYR | MZN | NAD | NGN | NIO | NOK | NPR | OMR | PAB | PEN | PGK | PHP | PKR | PLN | PYG | QAR | RON | RSD | RUB | RWF | SAR | SBD | SCR | SDG | SGD | SHP | SLL | SOS | SRD | SSP | STN | SVC | SYP | SZL | THB | TJS | TMT | TND | TOP | TRY | TTD | TWD | TZS | UAH | UGX | USN | UYI | UYU | UZS | VEF | VND | VUV | WST | XAF | XCD | XDR | XOF | XPF | XSU | XUA | YER | ZAR | ZMW | ZWL Required: Yes | [optional] 
**EstimationUrl** | Pointer to **string** | EstimationUrl A URL providing additional information or context about the spend estimation. Type: String Length Constraints: Minimum length of 4. Maximum length of 255. Required: No | [optional] 
**Frequency** | Pointer to **string** | Indicates how frequently the customer is expected to spend the projected amount. This can include values such as Monthly, Quarterly, or Annually. The default value is Monthly, representing recurring monthly spend. Type: String Valid Values: Monthly Required: Yes | [optional] 
**TargetCompany** | Pointer to **string** | Specifies the name of the partner company that is expected to generate revenue from the opportunity. This field helps track the partner’s involvement in the opportunity. Type: String Length Constraints: Minimum length of 0. Maximum length of 80. Required: Yes | [optional] 

## Methods

### NewGithubComSugerioMarketplaceServicePkgIntegrationAceTypesExpectedCustomerSpend

`func NewGithubComSugerioMarketplaceServicePkgIntegrationAceTypesExpectedCustomerSpend() *GithubComSugerioMarketplaceServicePkgIntegrationAceTypesExpectedCustomerSpend`

NewGithubComSugerioMarketplaceServicePkgIntegrationAceTypesExpectedCustomerSpend instantiates a new GithubComSugerioMarketplaceServicePkgIntegrationAceTypesExpectedCustomerSpend object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewGithubComSugerioMarketplaceServicePkgIntegrationAceTypesExpectedCustomerSpendWithDefaults

`func NewGithubComSugerioMarketplaceServicePkgIntegrationAceTypesExpectedCustomerSpendWithDefaults() *GithubComSugerioMarketplaceServicePkgIntegrationAceTypesExpectedCustomerSpend`

NewGithubComSugerioMarketplaceServicePkgIntegrationAceTypesExpectedCustomerSpendWithDefaults instantiates a new GithubComSugerioMarketplaceServicePkgIntegrationAceTypesExpectedCustomerSpend object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetAmount

`func (o *GithubComSugerioMarketplaceServicePkgIntegrationAceTypesExpectedCustomerSpend) GetAmount() string`

GetAmount returns the Amount field if non-nil, zero value otherwise.

### GetAmountOk

`func (o *GithubComSugerioMarketplaceServicePkgIntegrationAceTypesExpectedCustomerSpend) GetAmountOk() (*string, bool)`

GetAmountOk returns a tuple with the Amount field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAmount

`func (o *GithubComSugerioMarketplaceServicePkgIntegrationAceTypesExpectedCustomerSpend) SetAmount(v string)`

SetAmount sets Amount field to given value.

### HasAmount

`func (o *GithubComSugerioMarketplaceServicePkgIntegrationAceTypesExpectedCustomerSpend) HasAmount() bool`

HasAmount returns a boolean if a field has been set.

### GetCurrencyCode

`func (o *GithubComSugerioMarketplaceServicePkgIntegrationAceTypesExpectedCustomerSpend) GetCurrencyCode() string`

GetCurrencyCode returns the CurrencyCode field if non-nil, zero value otherwise.

### GetCurrencyCodeOk

`func (o *GithubComSugerioMarketplaceServicePkgIntegrationAceTypesExpectedCustomerSpend) GetCurrencyCodeOk() (*string, bool)`

GetCurrencyCodeOk returns a tuple with the CurrencyCode field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCurrencyCode

`func (o *GithubComSugerioMarketplaceServicePkgIntegrationAceTypesExpectedCustomerSpend) SetCurrencyCode(v string)`

SetCurrencyCode sets CurrencyCode field to given value.

### HasCurrencyCode

`func (o *GithubComSugerioMarketplaceServicePkgIntegrationAceTypesExpectedCustomerSpend) HasCurrencyCode() bool`

HasCurrencyCode returns a boolean if a field has been set.

### GetEstimationUrl

`func (o *GithubComSugerioMarketplaceServicePkgIntegrationAceTypesExpectedCustomerSpend) GetEstimationUrl() string`

GetEstimationUrl returns the EstimationUrl field if non-nil, zero value otherwise.

### GetEstimationUrlOk

`func (o *GithubComSugerioMarketplaceServicePkgIntegrationAceTypesExpectedCustomerSpend) GetEstimationUrlOk() (*string, bool)`

GetEstimationUrlOk returns a tuple with the EstimationUrl field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetEstimationUrl

`func (o *GithubComSugerioMarketplaceServicePkgIntegrationAceTypesExpectedCustomerSpend) SetEstimationUrl(v string)`

SetEstimationUrl sets EstimationUrl field to given value.

### HasEstimationUrl

`func (o *GithubComSugerioMarketplaceServicePkgIntegrationAceTypesExpectedCustomerSpend) HasEstimationUrl() bool`

HasEstimationUrl returns a boolean if a field has been set.

### GetFrequency

`func (o *GithubComSugerioMarketplaceServicePkgIntegrationAceTypesExpectedCustomerSpend) GetFrequency() string`

GetFrequency returns the Frequency field if non-nil, zero value otherwise.

### GetFrequencyOk

`func (o *GithubComSugerioMarketplaceServicePkgIntegrationAceTypesExpectedCustomerSpend) GetFrequencyOk() (*string, bool)`

GetFrequencyOk returns a tuple with the Frequency field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetFrequency

`func (o *GithubComSugerioMarketplaceServicePkgIntegrationAceTypesExpectedCustomerSpend) SetFrequency(v string)`

SetFrequency sets Frequency field to given value.

### HasFrequency

`func (o *GithubComSugerioMarketplaceServicePkgIntegrationAceTypesExpectedCustomerSpend) HasFrequency() bool`

HasFrequency returns a boolean if a field has been set.

### GetTargetCompany

`func (o *GithubComSugerioMarketplaceServicePkgIntegrationAceTypesExpectedCustomerSpend) GetTargetCompany() string`

GetTargetCompany returns the TargetCompany field if non-nil, zero value otherwise.

### GetTargetCompanyOk

`func (o *GithubComSugerioMarketplaceServicePkgIntegrationAceTypesExpectedCustomerSpend) GetTargetCompanyOk() (*string, bool)`

GetTargetCompanyOk returns a tuple with the TargetCompany field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTargetCompany

`func (o *GithubComSugerioMarketplaceServicePkgIntegrationAceTypesExpectedCustomerSpend) SetTargetCompany(v string)`

SetTargetCompany sets TargetCompany field to given value.

### HasTargetCompany

`func (o *GithubComSugerioMarketplaceServicePkgIntegrationAceTypesExpectedCustomerSpend) HasTargetCompany() bool`

HasTargetCompany returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


