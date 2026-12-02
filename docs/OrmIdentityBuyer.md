# OrmIdentityBuyer

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**CompanyID** | Pointer to **string** | CompanyID holds the value of the \&quot;company_id\&quot; field. | [optional] 
**ContactIds** | Pointer to **[]string** | ContactIds holds the value of the \&quot;contact_ids\&quot; field. | [optional] 
**CreationTime** | Pointer to **time.Time** | CreationTime holds the value of the \&quot;creation_time\&quot; field. | [optional] 
**Description** | Pointer to **string** | Description holds the value of the \&quot;description\&quot; field. | [optional] 
**ExternalID** | Pointer to **string** | ExternalID holds the value of the \&quot;external_id\&quot; field. | [optional] 
**Id** | Pointer to **string** | ID of the ent. | [optional] 
**Info** | Pointer to [**BuyerInfo**](BuyerInfo.md) | Info holds the value of the \&quot;info\&quot; field. | [optional] 
**LastUpdateTime** | Pointer to **time.Time** | LastUpdateTime holds the value of the \&quot;last_update_time\&quot; field. | [optional] 
**Name** | Pointer to **string** | Name holds the value of the \&quot;name\&quot; field. | [optional] 
**OrganizationID** | Pointer to **string** | OrganizationID holds the value of the \&quot;organization_id\&quot; field. | [optional] 
**Partner** | Pointer to **string** | Partner holds the value of the \&quot;partner\&quot; field. | [optional] 
**S3KeyLogo** | Pointer to **string** | S3KeyLogo holds the value of the \&quot;s3_key_logo\&quot; field. | [optional] 
**Tags** | Pointer to **[]string** | Tags holds the value of the \&quot;tags\&quot; field. | [optional] 

## Methods

### NewOrmIdentityBuyer

`func NewOrmIdentityBuyer() *OrmIdentityBuyer`

NewOrmIdentityBuyer instantiates a new OrmIdentityBuyer object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewOrmIdentityBuyerWithDefaults

`func NewOrmIdentityBuyerWithDefaults() *OrmIdentityBuyer`

NewOrmIdentityBuyerWithDefaults instantiates a new OrmIdentityBuyer object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetCompanyID

`func (o *OrmIdentityBuyer) GetCompanyID() string`

GetCompanyID returns the CompanyID field if non-nil, zero value otherwise.

### GetCompanyIDOk

`func (o *OrmIdentityBuyer) GetCompanyIDOk() (*string, bool)`

GetCompanyIDOk returns a tuple with the CompanyID field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCompanyID

`func (o *OrmIdentityBuyer) SetCompanyID(v string)`

SetCompanyID sets CompanyID field to given value.

### HasCompanyID

`func (o *OrmIdentityBuyer) HasCompanyID() bool`

HasCompanyID returns a boolean if a field has been set.

### GetContactIds

`func (o *OrmIdentityBuyer) GetContactIds() []string`

GetContactIds returns the ContactIds field if non-nil, zero value otherwise.

### GetContactIdsOk

`func (o *OrmIdentityBuyer) GetContactIdsOk() (*[]string, bool)`

GetContactIdsOk returns a tuple with the ContactIds field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetContactIds

`func (o *OrmIdentityBuyer) SetContactIds(v []string)`

SetContactIds sets ContactIds field to given value.

### HasContactIds

`func (o *OrmIdentityBuyer) HasContactIds() bool`

HasContactIds returns a boolean if a field has been set.

### GetCreationTime

`func (o *OrmIdentityBuyer) GetCreationTime() time.Time`

GetCreationTime returns the CreationTime field if non-nil, zero value otherwise.

### GetCreationTimeOk

`func (o *OrmIdentityBuyer) GetCreationTimeOk() (*time.Time, bool)`

GetCreationTimeOk returns a tuple with the CreationTime field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCreationTime

`func (o *OrmIdentityBuyer) SetCreationTime(v time.Time)`

SetCreationTime sets CreationTime field to given value.

### HasCreationTime

`func (o *OrmIdentityBuyer) HasCreationTime() bool`

HasCreationTime returns a boolean if a field has been set.

### GetDescription

`func (o *OrmIdentityBuyer) GetDescription() string`

GetDescription returns the Description field if non-nil, zero value otherwise.

### GetDescriptionOk

`func (o *OrmIdentityBuyer) GetDescriptionOk() (*string, bool)`

GetDescriptionOk returns a tuple with the Description field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDescription

`func (o *OrmIdentityBuyer) SetDescription(v string)`

SetDescription sets Description field to given value.

### HasDescription

`func (o *OrmIdentityBuyer) HasDescription() bool`

HasDescription returns a boolean if a field has been set.

### GetExternalID

`func (o *OrmIdentityBuyer) GetExternalID() string`

GetExternalID returns the ExternalID field if non-nil, zero value otherwise.

### GetExternalIDOk

`func (o *OrmIdentityBuyer) GetExternalIDOk() (*string, bool)`

GetExternalIDOk returns a tuple with the ExternalID field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetExternalID

`func (o *OrmIdentityBuyer) SetExternalID(v string)`

SetExternalID sets ExternalID field to given value.

### HasExternalID

`func (o *OrmIdentityBuyer) HasExternalID() bool`

HasExternalID returns a boolean if a field has been set.

### GetId

`func (o *OrmIdentityBuyer) GetId() string`

GetId returns the Id field if non-nil, zero value otherwise.

### GetIdOk

`func (o *OrmIdentityBuyer) GetIdOk() (*string, bool)`

GetIdOk returns a tuple with the Id field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetId

`func (o *OrmIdentityBuyer) SetId(v string)`

SetId sets Id field to given value.

### HasId

`func (o *OrmIdentityBuyer) HasId() bool`

HasId returns a boolean if a field has been set.

### GetInfo

`func (o *OrmIdentityBuyer) GetInfo() BuyerInfo`

GetInfo returns the Info field if non-nil, zero value otherwise.

### GetInfoOk

`func (o *OrmIdentityBuyer) GetInfoOk() (*BuyerInfo, bool)`

GetInfoOk returns a tuple with the Info field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetInfo

`func (o *OrmIdentityBuyer) SetInfo(v BuyerInfo)`

SetInfo sets Info field to given value.

### HasInfo

`func (o *OrmIdentityBuyer) HasInfo() bool`

HasInfo returns a boolean if a field has been set.

### GetLastUpdateTime

`func (o *OrmIdentityBuyer) GetLastUpdateTime() time.Time`

GetLastUpdateTime returns the LastUpdateTime field if non-nil, zero value otherwise.

### GetLastUpdateTimeOk

`func (o *OrmIdentityBuyer) GetLastUpdateTimeOk() (*time.Time, bool)`

GetLastUpdateTimeOk returns a tuple with the LastUpdateTime field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLastUpdateTime

`func (o *OrmIdentityBuyer) SetLastUpdateTime(v time.Time)`

SetLastUpdateTime sets LastUpdateTime field to given value.

### HasLastUpdateTime

`func (o *OrmIdentityBuyer) HasLastUpdateTime() bool`

HasLastUpdateTime returns a boolean if a field has been set.

### GetName

`func (o *OrmIdentityBuyer) GetName() string`

GetName returns the Name field if non-nil, zero value otherwise.

### GetNameOk

`func (o *OrmIdentityBuyer) GetNameOk() (*string, bool)`

GetNameOk returns a tuple with the Name field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetName

`func (o *OrmIdentityBuyer) SetName(v string)`

SetName sets Name field to given value.

### HasName

`func (o *OrmIdentityBuyer) HasName() bool`

HasName returns a boolean if a field has been set.

### GetOrganizationID

`func (o *OrmIdentityBuyer) GetOrganizationID() string`

GetOrganizationID returns the OrganizationID field if non-nil, zero value otherwise.

### GetOrganizationIDOk

`func (o *OrmIdentityBuyer) GetOrganizationIDOk() (*string, bool)`

GetOrganizationIDOk returns a tuple with the OrganizationID field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetOrganizationID

`func (o *OrmIdentityBuyer) SetOrganizationID(v string)`

SetOrganizationID sets OrganizationID field to given value.

### HasOrganizationID

`func (o *OrmIdentityBuyer) HasOrganizationID() bool`

HasOrganizationID returns a boolean if a field has been set.

### GetPartner

`func (o *OrmIdentityBuyer) GetPartner() string`

GetPartner returns the Partner field if non-nil, zero value otherwise.

### GetPartnerOk

`func (o *OrmIdentityBuyer) GetPartnerOk() (*string, bool)`

GetPartnerOk returns a tuple with the Partner field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPartner

`func (o *OrmIdentityBuyer) SetPartner(v string)`

SetPartner sets Partner field to given value.

### HasPartner

`func (o *OrmIdentityBuyer) HasPartner() bool`

HasPartner returns a boolean if a field has been set.

### GetS3KeyLogo

`func (o *OrmIdentityBuyer) GetS3KeyLogo() string`

GetS3KeyLogo returns the S3KeyLogo field if non-nil, zero value otherwise.

### GetS3KeyLogoOk

`func (o *OrmIdentityBuyer) GetS3KeyLogoOk() (*string, bool)`

GetS3KeyLogoOk returns a tuple with the S3KeyLogo field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetS3KeyLogo

`func (o *OrmIdentityBuyer) SetS3KeyLogo(v string)`

SetS3KeyLogo sets S3KeyLogo field to given value.

### HasS3KeyLogo

`func (o *OrmIdentityBuyer) HasS3KeyLogo() bool`

HasS3KeyLogo returns a boolean if a field has been set.

### GetTags

`func (o *OrmIdentityBuyer) GetTags() []string`

GetTags returns the Tags field if non-nil, zero value otherwise.

### GetTagsOk

`func (o *OrmIdentityBuyer) GetTagsOk() (*[]string, bool)`

GetTagsOk returns a tuple with the Tags field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTags

`func (o *OrmIdentityBuyer) SetTags(v []string)`

SetTags sets Tags field to given value.

### HasTags

`func (o *OrmIdentityBuyer) HasTags() bool`

HasTags returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


