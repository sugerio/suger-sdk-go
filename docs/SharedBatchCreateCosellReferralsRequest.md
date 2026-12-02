# SharedBatchCreateCosellReferralsRequest

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**CosellReferrals** | [**map[string]OrmCosellReferral**](OrmCosellReferral.md) |  | 
**CrmPartner** | [**Partner**](Partner.md) |  | 
**Partner** | [**Partner**](Partner.md) |  | 

## Methods

### NewSharedBatchCreateCosellReferralsRequest

`func NewSharedBatchCreateCosellReferralsRequest(cosellReferrals map[string]OrmCosellReferral, crmPartner Partner, partner Partner, ) *SharedBatchCreateCosellReferralsRequest`

NewSharedBatchCreateCosellReferralsRequest instantiates a new SharedBatchCreateCosellReferralsRequest object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewSharedBatchCreateCosellReferralsRequestWithDefaults

`func NewSharedBatchCreateCosellReferralsRequestWithDefaults() *SharedBatchCreateCosellReferralsRequest`

NewSharedBatchCreateCosellReferralsRequestWithDefaults instantiates a new SharedBatchCreateCosellReferralsRequest object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetCosellReferrals

`func (o *SharedBatchCreateCosellReferralsRequest) GetCosellReferrals() map[string]OrmCosellReferral`

GetCosellReferrals returns the CosellReferrals field if non-nil, zero value otherwise.

### GetCosellReferralsOk

`func (o *SharedBatchCreateCosellReferralsRequest) GetCosellReferralsOk() (*map[string]OrmCosellReferral, bool)`

GetCosellReferralsOk returns a tuple with the CosellReferrals field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCosellReferrals

`func (o *SharedBatchCreateCosellReferralsRequest) SetCosellReferrals(v map[string]OrmCosellReferral)`

SetCosellReferrals sets CosellReferrals field to given value.


### GetCrmPartner

`func (o *SharedBatchCreateCosellReferralsRequest) GetCrmPartner() Partner`

GetCrmPartner returns the CrmPartner field if non-nil, zero value otherwise.

### GetCrmPartnerOk

`func (o *SharedBatchCreateCosellReferralsRequest) GetCrmPartnerOk() (*Partner, bool)`

GetCrmPartnerOk returns a tuple with the CrmPartner field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCrmPartner

`func (o *SharedBatchCreateCosellReferralsRequest) SetCrmPartner(v Partner)`

SetCrmPartner sets CrmPartner field to given value.


### GetPartner

`func (o *SharedBatchCreateCosellReferralsRequest) GetPartner() Partner`

GetPartner returns the Partner field if non-nil, zero value otherwise.

### GetPartnerOk

`func (o *SharedBatchCreateCosellReferralsRequest) GetPartnerOk() (*Partner, bool)`

GetPartnerOk returns a tuple with the Partner field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPartner

`func (o *SharedBatchCreateCosellReferralsRequest) SetPartner(v Partner)`

SetPartner sets Partner field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


