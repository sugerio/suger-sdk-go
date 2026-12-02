# GithubComSugerioMarketplaceServicePkgIntegrationAceTypesEngagementCustomer

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**CompanyName** | Pointer to **string** | Represents the name of the customer’s company associated with the Engagement Invitation. This field is used to identify the customer. Type: String Length Constraints: Minimum length of 1. Maximum length of 80. Pattern: ^[\\p{L}\\p{N}\\p{P}\\p{Z}]+$ Required: Yes | [optional] 
**CountryCode** | Pointer to **string** | Indicates the country in which the customer’s company operates. This field is useful for understanding regional requirements or compliance needs. Type: String Valid Values: US | AF | AX | AL | DZ | AS | AD | AO | AI | AQ | AG | AR | AM | AW | AU | AT | AZ | BS | BH | BD | BB | BY | BE | BZ | BJ | BM | BT | BO | BQ | BA | BW | BV | BR | IO | BN | BG | BF | BI | KH | CM | CA | CV | KY | CF | TD | CL | CN | CX | CC | CO | KM | CG | CK | CR | CI | HR | CU | CW | CY | CZ | CD | DK | DJ | DM | DO | EC | EG | SV | GQ | ER | EE | ET | FK | FO | FJ | FI | FR | GF | PF | TF | GA | GM | GE | DE | GH | GI | GR | GL | GD | GP | GU | GT | GG | GN | GW | GY | HT | HM | VA | HN | HK | HU | IS | IN | ID | IR | IQ | IE | IM | IL | IT | JM | JP | JE | JO | KZ | KE | KI | KR | KW | KG | LA | LV | LB | LS | LR | LY | LI | LT | LU | MO | MK | MG | MW | MY | MV | ML | MT | MH | MQ | MR | MU | YT | MX | FM | MD | MC | MN | ME | MS | MA | MZ | MM | NA | NR | NP | NL | AN | NC | NZ | NI | NE | NG | NU | NF | MP | NO | OM | PK | PW | PS | PA | PG | PY | PE | PH | PN | PL | PT | PR | QA | RE | RO | RU | RW | BL | SH | KN | LC | MF | PM | VC | WS | SM | ST | SA | SN | RS | SC | SL | SG | SX | SK | SI | SB | SO | ZA | GS | SS | ES | LK | SD | SR | SJ | SZ | SE | CH | SY | TW | TJ | TZ | TH | TL | TG | TK | TO | TT | TN | TR | TM | TC | TV | UG | UA | AE | GB | UM | UY | UZ | VU | VE | VN | VG | VI | WF | EH | YE | ZM | ZW Required: Yes | [optional] 
**Industry** | Pointer to **string** | Specifies the industry to which the customer’s company belongs. This field helps categorize the opportunity based on the customer’s business sector. Type: String Valid Values: Aerospace | Agriculture | Automotive | Computers and Electronics | Consumer Goods | Education | Energy - Oil and Gas | Energy - Power and Utilities | Financial Services | Gaming | Government | Healthcare | Hospitality | Life Sciences | Manufacturing | Marketing and Advertising | Media and Entertainment | Mining | Non-Profit Organization | Professional Services | Real Estate and Construction | Retail | Software and Internet | Telecommunications | Transportation and Logistics | Travel | Wholesale and Distribution | Other Required: Yes | [optional] 
**WebsiteUrl** | Pointer to **string** | Provides the website URL of the customer’s company. This field helps partners verify the legitimacy and size of the customer organization. Type: String Length Constraints: Minimum length of 4. Maximum length of 255. Pattern: ^((http|https)://)??(www[.])??([a-zA-Z0-9]|-)+?([.][a-zA-Z0-9(-|/|&#x3D;|?)??]+?)+?$ Required: Yes | [optional] 

## Methods

### NewGithubComSugerioMarketplaceServicePkgIntegrationAceTypesEngagementCustomer

`func NewGithubComSugerioMarketplaceServicePkgIntegrationAceTypesEngagementCustomer() *GithubComSugerioMarketplaceServicePkgIntegrationAceTypesEngagementCustomer`

NewGithubComSugerioMarketplaceServicePkgIntegrationAceTypesEngagementCustomer instantiates a new GithubComSugerioMarketplaceServicePkgIntegrationAceTypesEngagementCustomer object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewGithubComSugerioMarketplaceServicePkgIntegrationAceTypesEngagementCustomerWithDefaults

`func NewGithubComSugerioMarketplaceServicePkgIntegrationAceTypesEngagementCustomerWithDefaults() *GithubComSugerioMarketplaceServicePkgIntegrationAceTypesEngagementCustomer`

NewGithubComSugerioMarketplaceServicePkgIntegrationAceTypesEngagementCustomerWithDefaults instantiates a new GithubComSugerioMarketplaceServicePkgIntegrationAceTypesEngagementCustomer object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetCompanyName

`func (o *GithubComSugerioMarketplaceServicePkgIntegrationAceTypesEngagementCustomer) GetCompanyName() string`

GetCompanyName returns the CompanyName field if non-nil, zero value otherwise.

### GetCompanyNameOk

`func (o *GithubComSugerioMarketplaceServicePkgIntegrationAceTypesEngagementCustomer) GetCompanyNameOk() (*string, bool)`

GetCompanyNameOk returns a tuple with the CompanyName field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCompanyName

`func (o *GithubComSugerioMarketplaceServicePkgIntegrationAceTypesEngagementCustomer) SetCompanyName(v string)`

SetCompanyName sets CompanyName field to given value.

### HasCompanyName

`func (o *GithubComSugerioMarketplaceServicePkgIntegrationAceTypesEngagementCustomer) HasCompanyName() bool`

HasCompanyName returns a boolean if a field has been set.

### GetCountryCode

`func (o *GithubComSugerioMarketplaceServicePkgIntegrationAceTypesEngagementCustomer) GetCountryCode() string`

GetCountryCode returns the CountryCode field if non-nil, zero value otherwise.

### GetCountryCodeOk

`func (o *GithubComSugerioMarketplaceServicePkgIntegrationAceTypesEngagementCustomer) GetCountryCodeOk() (*string, bool)`

GetCountryCodeOk returns a tuple with the CountryCode field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCountryCode

`func (o *GithubComSugerioMarketplaceServicePkgIntegrationAceTypesEngagementCustomer) SetCountryCode(v string)`

SetCountryCode sets CountryCode field to given value.

### HasCountryCode

`func (o *GithubComSugerioMarketplaceServicePkgIntegrationAceTypesEngagementCustomer) HasCountryCode() bool`

HasCountryCode returns a boolean if a field has been set.

### GetIndustry

`func (o *GithubComSugerioMarketplaceServicePkgIntegrationAceTypesEngagementCustomer) GetIndustry() string`

GetIndustry returns the Industry field if non-nil, zero value otherwise.

### GetIndustryOk

`func (o *GithubComSugerioMarketplaceServicePkgIntegrationAceTypesEngagementCustomer) GetIndustryOk() (*string, bool)`

GetIndustryOk returns a tuple with the Industry field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetIndustry

`func (o *GithubComSugerioMarketplaceServicePkgIntegrationAceTypesEngagementCustomer) SetIndustry(v string)`

SetIndustry sets Industry field to given value.

### HasIndustry

`func (o *GithubComSugerioMarketplaceServicePkgIntegrationAceTypesEngagementCustomer) HasIndustry() bool`

HasIndustry returns a boolean if a field has been set.

### GetWebsiteUrl

`func (o *GithubComSugerioMarketplaceServicePkgIntegrationAceTypesEngagementCustomer) GetWebsiteUrl() string`

GetWebsiteUrl returns the WebsiteUrl field if non-nil, zero value otherwise.

### GetWebsiteUrlOk

`func (o *GithubComSugerioMarketplaceServicePkgIntegrationAceTypesEngagementCustomer) GetWebsiteUrlOk() (*string, bool)`

GetWebsiteUrlOk returns a tuple with the WebsiteUrl field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetWebsiteUrl

`func (o *GithubComSugerioMarketplaceServicePkgIntegrationAceTypesEngagementCustomer) SetWebsiteUrl(v string)`

SetWebsiteUrl sets WebsiteUrl field to given value.

### HasWebsiteUrl

`func (o *GithubComSugerioMarketplaceServicePkgIntegrationAceTypesEngagementCustomer) HasWebsiteUrl() bool`

HasWebsiteUrl returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


