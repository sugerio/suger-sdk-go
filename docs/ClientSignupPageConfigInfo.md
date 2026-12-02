# ClientSignupPageConfigInfo

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**CcEmails** | Pointer to **[]string** | The cc email contacts of the new client signup notification. | [optional] 
**CompanyLogoUrl** | Pointer to **string** | The company logo url of the seller/ISV. | [optional] 
**CompanyName** | Pointer to **string** | The company name of the seller/ISV to show in the client signup page. | [optional] 
**CustomEmailTemplate** | Pointer to **string** | Custom email template used as template | [optional] 
**CustomTemplate** | Pointer to **string** | Custom template used as template | [optional] 
**EnableCustomEmailTemplate** | Pointer to **bool** | If true, custom email template will be used | [optional] 
**EnableCustomTemplate** | Pointer to **bool** | If true, custom template will be used | [optional] 
**EnableHeadlessEntitlementsReport** | Pointer to **bool** | Enable headless entitlements report. Once enabled, the headless entitlements report will be sent as notification events. Each report contains the headless entitlements who are created in the past 3 days, but never have new client signup connected. | [optional] 
**EnableUpdateBuyer** | Pointer to **bool** | Enable to update buyer information with the new client signup info. If true, the buyer information will be updated with the new client signup info. If false, the buyer information will not be updated with the new client signup info. | [optional] 
**HideCloudPartnerLogo** | Pointer to **bool** | If true, the cloud partner logo will no show in the new client signup page. | [optional] 
**LandingImageUrl** | Pointer to **string** | The signup landing image aws url of the organization | [optional] 
**NotificationEmailSubject** | Pointer to **string** | The email subject of the new client signup notification. | [optional] 
**PublicNotes** | Pointer to **string** | The public notes to append in new client signup notification email. | [optional] 
**SignupId** | Pointer to **string** | The signup ID for the new client signup page url. It is populated by Suger service when creating the new client signup page. | [optional] 
**VideoLink** | Pointer to **string** | The video link of the product. Optional. | [optional] 

## Methods

### NewClientSignupPageConfigInfo

`func NewClientSignupPageConfigInfo() *ClientSignupPageConfigInfo`

NewClientSignupPageConfigInfo instantiates a new ClientSignupPageConfigInfo object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewClientSignupPageConfigInfoWithDefaults

`func NewClientSignupPageConfigInfoWithDefaults() *ClientSignupPageConfigInfo`

NewClientSignupPageConfigInfoWithDefaults instantiates a new ClientSignupPageConfigInfo object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetCcEmails

`func (o *ClientSignupPageConfigInfo) GetCcEmails() []string`

GetCcEmails returns the CcEmails field if non-nil, zero value otherwise.

### GetCcEmailsOk

`func (o *ClientSignupPageConfigInfo) GetCcEmailsOk() (*[]string, bool)`

GetCcEmailsOk returns a tuple with the CcEmails field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCcEmails

`func (o *ClientSignupPageConfigInfo) SetCcEmails(v []string)`

SetCcEmails sets CcEmails field to given value.

### HasCcEmails

`func (o *ClientSignupPageConfigInfo) HasCcEmails() bool`

HasCcEmails returns a boolean if a field has been set.

### GetCompanyLogoUrl

`func (o *ClientSignupPageConfigInfo) GetCompanyLogoUrl() string`

GetCompanyLogoUrl returns the CompanyLogoUrl field if non-nil, zero value otherwise.

### GetCompanyLogoUrlOk

`func (o *ClientSignupPageConfigInfo) GetCompanyLogoUrlOk() (*string, bool)`

GetCompanyLogoUrlOk returns a tuple with the CompanyLogoUrl field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCompanyLogoUrl

`func (o *ClientSignupPageConfigInfo) SetCompanyLogoUrl(v string)`

SetCompanyLogoUrl sets CompanyLogoUrl field to given value.

### HasCompanyLogoUrl

`func (o *ClientSignupPageConfigInfo) HasCompanyLogoUrl() bool`

HasCompanyLogoUrl returns a boolean if a field has been set.

### GetCompanyName

`func (o *ClientSignupPageConfigInfo) GetCompanyName() string`

GetCompanyName returns the CompanyName field if non-nil, zero value otherwise.

### GetCompanyNameOk

`func (o *ClientSignupPageConfigInfo) GetCompanyNameOk() (*string, bool)`

GetCompanyNameOk returns a tuple with the CompanyName field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCompanyName

`func (o *ClientSignupPageConfigInfo) SetCompanyName(v string)`

SetCompanyName sets CompanyName field to given value.

### HasCompanyName

`func (o *ClientSignupPageConfigInfo) HasCompanyName() bool`

HasCompanyName returns a boolean if a field has been set.

### GetCustomEmailTemplate

`func (o *ClientSignupPageConfigInfo) GetCustomEmailTemplate() string`

GetCustomEmailTemplate returns the CustomEmailTemplate field if non-nil, zero value otherwise.

### GetCustomEmailTemplateOk

`func (o *ClientSignupPageConfigInfo) GetCustomEmailTemplateOk() (*string, bool)`

GetCustomEmailTemplateOk returns a tuple with the CustomEmailTemplate field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCustomEmailTemplate

`func (o *ClientSignupPageConfigInfo) SetCustomEmailTemplate(v string)`

SetCustomEmailTemplate sets CustomEmailTemplate field to given value.

### HasCustomEmailTemplate

`func (o *ClientSignupPageConfigInfo) HasCustomEmailTemplate() bool`

HasCustomEmailTemplate returns a boolean if a field has been set.

### GetCustomTemplate

`func (o *ClientSignupPageConfigInfo) GetCustomTemplate() string`

GetCustomTemplate returns the CustomTemplate field if non-nil, zero value otherwise.

### GetCustomTemplateOk

`func (o *ClientSignupPageConfigInfo) GetCustomTemplateOk() (*string, bool)`

GetCustomTemplateOk returns a tuple with the CustomTemplate field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCustomTemplate

`func (o *ClientSignupPageConfigInfo) SetCustomTemplate(v string)`

SetCustomTemplate sets CustomTemplate field to given value.

### HasCustomTemplate

`func (o *ClientSignupPageConfigInfo) HasCustomTemplate() bool`

HasCustomTemplate returns a boolean if a field has been set.

### GetEnableCustomEmailTemplate

`func (o *ClientSignupPageConfigInfo) GetEnableCustomEmailTemplate() bool`

GetEnableCustomEmailTemplate returns the EnableCustomEmailTemplate field if non-nil, zero value otherwise.

### GetEnableCustomEmailTemplateOk

`func (o *ClientSignupPageConfigInfo) GetEnableCustomEmailTemplateOk() (*bool, bool)`

GetEnableCustomEmailTemplateOk returns a tuple with the EnableCustomEmailTemplate field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetEnableCustomEmailTemplate

`func (o *ClientSignupPageConfigInfo) SetEnableCustomEmailTemplate(v bool)`

SetEnableCustomEmailTemplate sets EnableCustomEmailTemplate field to given value.

### HasEnableCustomEmailTemplate

`func (o *ClientSignupPageConfigInfo) HasEnableCustomEmailTemplate() bool`

HasEnableCustomEmailTemplate returns a boolean if a field has been set.

### GetEnableCustomTemplate

`func (o *ClientSignupPageConfigInfo) GetEnableCustomTemplate() bool`

GetEnableCustomTemplate returns the EnableCustomTemplate field if non-nil, zero value otherwise.

### GetEnableCustomTemplateOk

`func (o *ClientSignupPageConfigInfo) GetEnableCustomTemplateOk() (*bool, bool)`

GetEnableCustomTemplateOk returns a tuple with the EnableCustomTemplate field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetEnableCustomTemplate

`func (o *ClientSignupPageConfigInfo) SetEnableCustomTemplate(v bool)`

SetEnableCustomTemplate sets EnableCustomTemplate field to given value.

### HasEnableCustomTemplate

`func (o *ClientSignupPageConfigInfo) HasEnableCustomTemplate() bool`

HasEnableCustomTemplate returns a boolean if a field has been set.

### GetEnableHeadlessEntitlementsReport

`func (o *ClientSignupPageConfigInfo) GetEnableHeadlessEntitlementsReport() bool`

GetEnableHeadlessEntitlementsReport returns the EnableHeadlessEntitlementsReport field if non-nil, zero value otherwise.

### GetEnableHeadlessEntitlementsReportOk

`func (o *ClientSignupPageConfigInfo) GetEnableHeadlessEntitlementsReportOk() (*bool, bool)`

GetEnableHeadlessEntitlementsReportOk returns a tuple with the EnableHeadlessEntitlementsReport field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetEnableHeadlessEntitlementsReport

`func (o *ClientSignupPageConfigInfo) SetEnableHeadlessEntitlementsReport(v bool)`

SetEnableHeadlessEntitlementsReport sets EnableHeadlessEntitlementsReport field to given value.

### HasEnableHeadlessEntitlementsReport

`func (o *ClientSignupPageConfigInfo) HasEnableHeadlessEntitlementsReport() bool`

HasEnableHeadlessEntitlementsReport returns a boolean if a field has been set.

### GetEnableUpdateBuyer

`func (o *ClientSignupPageConfigInfo) GetEnableUpdateBuyer() bool`

GetEnableUpdateBuyer returns the EnableUpdateBuyer field if non-nil, zero value otherwise.

### GetEnableUpdateBuyerOk

`func (o *ClientSignupPageConfigInfo) GetEnableUpdateBuyerOk() (*bool, bool)`

GetEnableUpdateBuyerOk returns a tuple with the EnableUpdateBuyer field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetEnableUpdateBuyer

`func (o *ClientSignupPageConfigInfo) SetEnableUpdateBuyer(v bool)`

SetEnableUpdateBuyer sets EnableUpdateBuyer field to given value.

### HasEnableUpdateBuyer

`func (o *ClientSignupPageConfigInfo) HasEnableUpdateBuyer() bool`

HasEnableUpdateBuyer returns a boolean if a field has been set.

### GetHideCloudPartnerLogo

`func (o *ClientSignupPageConfigInfo) GetHideCloudPartnerLogo() bool`

GetHideCloudPartnerLogo returns the HideCloudPartnerLogo field if non-nil, zero value otherwise.

### GetHideCloudPartnerLogoOk

`func (o *ClientSignupPageConfigInfo) GetHideCloudPartnerLogoOk() (*bool, bool)`

GetHideCloudPartnerLogoOk returns a tuple with the HideCloudPartnerLogo field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetHideCloudPartnerLogo

`func (o *ClientSignupPageConfigInfo) SetHideCloudPartnerLogo(v bool)`

SetHideCloudPartnerLogo sets HideCloudPartnerLogo field to given value.

### HasHideCloudPartnerLogo

`func (o *ClientSignupPageConfigInfo) HasHideCloudPartnerLogo() bool`

HasHideCloudPartnerLogo returns a boolean if a field has been set.

### GetLandingImageUrl

`func (o *ClientSignupPageConfigInfo) GetLandingImageUrl() string`

GetLandingImageUrl returns the LandingImageUrl field if non-nil, zero value otherwise.

### GetLandingImageUrlOk

`func (o *ClientSignupPageConfigInfo) GetLandingImageUrlOk() (*string, bool)`

GetLandingImageUrlOk returns a tuple with the LandingImageUrl field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLandingImageUrl

`func (o *ClientSignupPageConfigInfo) SetLandingImageUrl(v string)`

SetLandingImageUrl sets LandingImageUrl field to given value.

### HasLandingImageUrl

`func (o *ClientSignupPageConfigInfo) HasLandingImageUrl() bool`

HasLandingImageUrl returns a boolean if a field has been set.

### GetNotificationEmailSubject

`func (o *ClientSignupPageConfigInfo) GetNotificationEmailSubject() string`

GetNotificationEmailSubject returns the NotificationEmailSubject field if non-nil, zero value otherwise.

### GetNotificationEmailSubjectOk

`func (o *ClientSignupPageConfigInfo) GetNotificationEmailSubjectOk() (*string, bool)`

GetNotificationEmailSubjectOk returns a tuple with the NotificationEmailSubject field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetNotificationEmailSubject

`func (o *ClientSignupPageConfigInfo) SetNotificationEmailSubject(v string)`

SetNotificationEmailSubject sets NotificationEmailSubject field to given value.

### HasNotificationEmailSubject

`func (o *ClientSignupPageConfigInfo) HasNotificationEmailSubject() bool`

HasNotificationEmailSubject returns a boolean if a field has been set.

### GetPublicNotes

`func (o *ClientSignupPageConfigInfo) GetPublicNotes() string`

GetPublicNotes returns the PublicNotes field if non-nil, zero value otherwise.

### GetPublicNotesOk

`func (o *ClientSignupPageConfigInfo) GetPublicNotesOk() (*string, bool)`

GetPublicNotesOk returns a tuple with the PublicNotes field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPublicNotes

`func (o *ClientSignupPageConfigInfo) SetPublicNotes(v string)`

SetPublicNotes sets PublicNotes field to given value.

### HasPublicNotes

`func (o *ClientSignupPageConfigInfo) HasPublicNotes() bool`

HasPublicNotes returns a boolean if a field has been set.

### GetSignupId

`func (o *ClientSignupPageConfigInfo) GetSignupId() string`

GetSignupId returns the SignupId field if non-nil, zero value otherwise.

### GetSignupIdOk

`func (o *ClientSignupPageConfigInfo) GetSignupIdOk() (*string, bool)`

GetSignupIdOk returns a tuple with the SignupId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSignupId

`func (o *ClientSignupPageConfigInfo) SetSignupId(v string)`

SetSignupId sets SignupId field to given value.

### HasSignupId

`func (o *ClientSignupPageConfigInfo) HasSignupId() bool`

HasSignupId returns a boolean if a field has been set.

### GetVideoLink

`func (o *ClientSignupPageConfigInfo) GetVideoLink() string`

GetVideoLink returns the VideoLink field if non-nil, zero value otherwise.

### GetVideoLinkOk

`func (o *ClientSignupPageConfigInfo) GetVideoLinkOk() (*string, bool)`

GetVideoLinkOk returns a tuple with the VideoLink field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetVideoLink

`func (o *ClientSignupPageConfigInfo) SetVideoLink(v string)`

SetVideoLink sets VideoLink field to given value.

### HasVideoLink

`func (o *ClientSignupPageConfigInfo) HasVideoLink() bool`

HasVideoLink returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


