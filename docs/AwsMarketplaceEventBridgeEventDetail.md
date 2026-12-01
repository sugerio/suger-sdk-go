# AwsMarketplaceEventBridgeEventDetail

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**ChangeSetId** | Pointer to **string** | The ID of the change set the event announces. | [optional] 
**ChangeSetName** | Pointer to **string** | The name the submitter gave the change set. | [optional] 
**EndTime** | Pointer to **time.Time** | When the change set finished. | [optional] 
**Acceptor** | Pointer to [**AwsMarketplaceEventBridgeEventAccount**](AwsMarketplaceEventBridgeEventAccount.md) |  | [optional] 
**Agreement** | Pointer to [**AwsMarketplaceEventBridgeEventAgreement**](AwsMarketplaceEventBridgeEventAgreement.md) |  | [optional] 
**Catalog** | Pointer to **string** |  | [optional] 
**EndTimeBehavior** | Pointer to [**AwsMarketplaceEventBridgeEndTimeBehavior**](AwsMarketplaceEventBridgeEndTimeBehavior.md) |  | [optional] 
**EventCategory** | Pointer to **string** |  | [optional] 
**EventID** | Pointer to **string** |  | [optional] 
**EventName** | Pointer to **string** |  | [optional] 
**EventSource** | Pointer to **string** |  | [optional] 
**EventType** | Pointer to **string** |  | [optional] 
**EventVersion** | Pointer to **string** |  | [optional] 
**License** | Pointer to [**AwsMarketplaceEventBridgeEventLicense**](AwsMarketplaceEventBridgeEventLicense.md) |  | [optional] 
**ManagementEvent** | Pointer to **bool** |  | [optional] 
**Manufacturer** | Pointer to [**AwsMarketplaceEventBridgeEventAccount**](AwsMarketplaceEventBridgeEventAccount.md) | The seller/ISV&#39;s AWS Account Id. | [optional] 
**Offer** | Pointer to [**AwsMarketplaceEventBridgeEventOffer**](AwsMarketplaceEventBridgeEventOffer.md) |  | [optional] 
**Product** | Pointer to [**AwsMarketplaceEventBridgeEventProduct**](AwsMarketplaceEventBridgeEventProduct.md) |  | [optional] 
**Proposer** | Pointer to [**AwsMarketplaceEventBridgeEventAccount**](AwsMarketplaceEventBridgeEventAccount.md) |  | [optional] 
**RenewalSummary** | Pointer to [**AwsMarketplaceEventBridgeEventRenewalSummary**](AwsMarketplaceEventBridgeEventRenewalSummary.md) |  | [optional] 
**RequestID** | Pointer to **string** |  | [optional] 
**RequestParameters** | Pointer to **map[string]interface{}** |  | [optional] 
**ResaleAuthorization** | Pointer to [**AwsMarketplaceEventBridgeEventResaleAuthorization**](AwsMarketplaceEventBridgeEventResaleAuthorization.md) |  | [optional] 
**ResponseElements** | Pointer to **map[string]interface{}** |  | [optional] 
**SellerOfRecord** | Pointer to [**AwsMarketplaceEventBridgeEventAccount**](AwsMarketplaceEventBridgeEventAccount.md) | For private offer created by a channel partner, this is the channel partner&#39;s AWS Account Id. For private offer created by a seller/ISV, this is the seller/ISV&#39;s AWS Account Id. | [optional] 
**TargetedBuyerAccountIds** | Pointer to **[]string** |  | [optional] 

## Methods

### NewAwsMarketplaceEventBridgeEventDetail

`func NewAwsMarketplaceEventBridgeEventDetail() *AwsMarketplaceEventBridgeEventDetail`

NewAwsMarketplaceEventBridgeEventDetail instantiates a new AwsMarketplaceEventBridgeEventDetail object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewAwsMarketplaceEventBridgeEventDetailWithDefaults

`func NewAwsMarketplaceEventBridgeEventDetailWithDefaults() *AwsMarketplaceEventBridgeEventDetail`

NewAwsMarketplaceEventBridgeEventDetailWithDefaults instantiates a new AwsMarketplaceEventBridgeEventDetail object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetChangeSetId

`func (o *AwsMarketplaceEventBridgeEventDetail) GetChangeSetId() string`

GetChangeSetId returns the ChangeSetId field if non-nil, zero value otherwise.

### GetChangeSetIdOk

`func (o *AwsMarketplaceEventBridgeEventDetail) GetChangeSetIdOk() (*string, bool)`

GetChangeSetIdOk returns a tuple with the ChangeSetId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetChangeSetId

`func (o *AwsMarketplaceEventBridgeEventDetail) SetChangeSetId(v string)`

SetChangeSetId sets ChangeSetId field to given value.

### HasChangeSetId

`func (o *AwsMarketplaceEventBridgeEventDetail) HasChangeSetId() bool`

HasChangeSetId returns a boolean if a field has been set.

### GetChangeSetName

`func (o *AwsMarketplaceEventBridgeEventDetail) GetChangeSetName() string`

GetChangeSetName returns the ChangeSetName field if non-nil, zero value otherwise.

### GetChangeSetNameOk

`func (o *AwsMarketplaceEventBridgeEventDetail) GetChangeSetNameOk() (*string, bool)`

GetChangeSetNameOk returns a tuple with the ChangeSetName field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetChangeSetName

`func (o *AwsMarketplaceEventBridgeEventDetail) SetChangeSetName(v string)`

SetChangeSetName sets ChangeSetName field to given value.

### HasChangeSetName

`func (o *AwsMarketplaceEventBridgeEventDetail) HasChangeSetName() bool`

HasChangeSetName returns a boolean if a field has been set.

### GetEndTime

`func (o *AwsMarketplaceEventBridgeEventDetail) GetEndTime() time.Time`

GetEndTime returns the EndTime field if non-nil, zero value otherwise.

### GetEndTimeOk

`func (o *AwsMarketplaceEventBridgeEventDetail) GetEndTimeOk() (*time.Time, bool)`

GetEndTimeOk returns a tuple with the EndTime field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetEndTime

`func (o *AwsMarketplaceEventBridgeEventDetail) SetEndTime(v time.Time)`

SetEndTime sets EndTime field to given value.

### HasEndTime

`func (o *AwsMarketplaceEventBridgeEventDetail) HasEndTime() bool`

HasEndTime returns a boolean if a field has been set.

### GetAcceptor

`func (o *AwsMarketplaceEventBridgeEventDetail) GetAcceptor() AwsMarketplaceEventBridgeEventAccount`

GetAcceptor returns the Acceptor field if non-nil, zero value otherwise.

### GetAcceptorOk

`func (o *AwsMarketplaceEventBridgeEventDetail) GetAcceptorOk() (*AwsMarketplaceEventBridgeEventAccount, bool)`

GetAcceptorOk returns a tuple with the Acceptor field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAcceptor

`func (o *AwsMarketplaceEventBridgeEventDetail) SetAcceptor(v AwsMarketplaceEventBridgeEventAccount)`

SetAcceptor sets Acceptor field to given value.

### HasAcceptor

`func (o *AwsMarketplaceEventBridgeEventDetail) HasAcceptor() bool`

HasAcceptor returns a boolean if a field has been set.

### GetAgreement

`func (o *AwsMarketplaceEventBridgeEventDetail) GetAgreement() AwsMarketplaceEventBridgeEventAgreement`

GetAgreement returns the Agreement field if non-nil, zero value otherwise.

### GetAgreementOk

`func (o *AwsMarketplaceEventBridgeEventDetail) GetAgreementOk() (*AwsMarketplaceEventBridgeEventAgreement, bool)`

GetAgreementOk returns a tuple with the Agreement field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAgreement

`func (o *AwsMarketplaceEventBridgeEventDetail) SetAgreement(v AwsMarketplaceEventBridgeEventAgreement)`

SetAgreement sets Agreement field to given value.

### HasAgreement

`func (o *AwsMarketplaceEventBridgeEventDetail) HasAgreement() bool`

HasAgreement returns a boolean if a field has been set.

### GetCatalog

`func (o *AwsMarketplaceEventBridgeEventDetail) GetCatalog() string`

GetCatalog returns the Catalog field if non-nil, zero value otherwise.

### GetCatalogOk

`func (o *AwsMarketplaceEventBridgeEventDetail) GetCatalogOk() (*string, bool)`

GetCatalogOk returns a tuple with the Catalog field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCatalog

`func (o *AwsMarketplaceEventBridgeEventDetail) SetCatalog(v string)`

SetCatalog sets Catalog field to given value.

### HasCatalog

`func (o *AwsMarketplaceEventBridgeEventDetail) HasCatalog() bool`

HasCatalog returns a boolean if a field has been set.

### GetEndTimeBehavior

`func (o *AwsMarketplaceEventBridgeEventDetail) GetEndTimeBehavior() AwsMarketplaceEventBridgeEndTimeBehavior`

GetEndTimeBehavior returns the EndTimeBehavior field if non-nil, zero value otherwise.

### GetEndTimeBehaviorOk

`func (o *AwsMarketplaceEventBridgeEventDetail) GetEndTimeBehaviorOk() (*AwsMarketplaceEventBridgeEndTimeBehavior, bool)`

GetEndTimeBehaviorOk returns a tuple with the EndTimeBehavior field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetEndTimeBehavior

`func (o *AwsMarketplaceEventBridgeEventDetail) SetEndTimeBehavior(v AwsMarketplaceEventBridgeEndTimeBehavior)`

SetEndTimeBehavior sets EndTimeBehavior field to given value.

### HasEndTimeBehavior

`func (o *AwsMarketplaceEventBridgeEventDetail) HasEndTimeBehavior() bool`

HasEndTimeBehavior returns a boolean if a field has been set.

### GetEventCategory

`func (o *AwsMarketplaceEventBridgeEventDetail) GetEventCategory() string`

GetEventCategory returns the EventCategory field if non-nil, zero value otherwise.

### GetEventCategoryOk

`func (o *AwsMarketplaceEventBridgeEventDetail) GetEventCategoryOk() (*string, bool)`

GetEventCategoryOk returns a tuple with the EventCategory field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetEventCategory

`func (o *AwsMarketplaceEventBridgeEventDetail) SetEventCategory(v string)`

SetEventCategory sets EventCategory field to given value.

### HasEventCategory

`func (o *AwsMarketplaceEventBridgeEventDetail) HasEventCategory() bool`

HasEventCategory returns a boolean if a field has been set.

### GetEventID

`func (o *AwsMarketplaceEventBridgeEventDetail) GetEventID() string`

GetEventID returns the EventID field if non-nil, zero value otherwise.

### GetEventIDOk

`func (o *AwsMarketplaceEventBridgeEventDetail) GetEventIDOk() (*string, bool)`

GetEventIDOk returns a tuple with the EventID field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetEventID

`func (o *AwsMarketplaceEventBridgeEventDetail) SetEventID(v string)`

SetEventID sets EventID field to given value.

### HasEventID

`func (o *AwsMarketplaceEventBridgeEventDetail) HasEventID() bool`

HasEventID returns a boolean if a field has been set.

### GetEventName

`func (o *AwsMarketplaceEventBridgeEventDetail) GetEventName() string`

GetEventName returns the EventName field if non-nil, zero value otherwise.

### GetEventNameOk

`func (o *AwsMarketplaceEventBridgeEventDetail) GetEventNameOk() (*string, bool)`

GetEventNameOk returns a tuple with the EventName field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetEventName

`func (o *AwsMarketplaceEventBridgeEventDetail) SetEventName(v string)`

SetEventName sets EventName field to given value.

### HasEventName

`func (o *AwsMarketplaceEventBridgeEventDetail) HasEventName() bool`

HasEventName returns a boolean if a field has been set.

### GetEventSource

`func (o *AwsMarketplaceEventBridgeEventDetail) GetEventSource() string`

GetEventSource returns the EventSource field if non-nil, zero value otherwise.

### GetEventSourceOk

`func (o *AwsMarketplaceEventBridgeEventDetail) GetEventSourceOk() (*string, bool)`

GetEventSourceOk returns a tuple with the EventSource field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetEventSource

`func (o *AwsMarketplaceEventBridgeEventDetail) SetEventSource(v string)`

SetEventSource sets EventSource field to given value.

### HasEventSource

`func (o *AwsMarketplaceEventBridgeEventDetail) HasEventSource() bool`

HasEventSource returns a boolean if a field has been set.

### GetEventType

`func (o *AwsMarketplaceEventBridgeEventDetail) GetEventType() string`

GetEventType returns the EventType field if non-nil, zero value otherwise.

### GetEventTypeOk

`func (o *AwsMarketplaceEventBridgeEventDetail) GetEventTypeOk() (*string, bool)`

GetEventTypeOk returns a tuple with the EventType field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetEventType

`func (o *AwsMarketplaceEventBridgeEventDetail) SetEventType(v string)`

SetEventType sets EventType field to given value.

### HasEventType

`func (o *AwsMarketplaceEventBridgeEventDetail) HasEventType() bool`

HasEventType returns a boolean if a field has been set.

### GetEventVersion

`func (o *AwsMarketplaceEventBridgeEventDetail) GetEventVersion() string`

GetEventVersion returns the EventVersion field if non-nil, zero value otherwise.

### GetEventVersionOk

`func (o *AwsMarketplaceEventBridgeEventDetail) GetEventVersionOk() (*string, bool)`

GetEventVersionOk returns a tuple with the EventVersion field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetEventVersion

`func (o *AwsMarketplaceEventBridgeEventDetail) SetEventVersion(v string)`

SetEventVersion sets EventVersion field to given value.

### HasEventVersion

`func (o *AwsMarketplaceEventBridgeEventDetail) HasEventVersion() bool`

HasEventVersion returns a boolean if a field has been set.

### GetLicense

`func (o *AwsMarketplaceEventBridgeEventDetail) GetLicense() AwsMarketplaceEventBridgeEventLicense`

GetLicense returns the License field if non-nil, zero value otherwise.

### GetLicenseOk

`func (o *AwsMarketplaceEventBridgeEventDetail) GetLicenseOk() (*AwsMarketplaceEventBridgeEventLicense, bool)`

GetLicenseOk returns a tuple with the License field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLicense

`func (o *AwsMarketplaceEventBridgeEventDetail) SetLicense(v AwsMarketplaceEventBridgeEventLicense)`

SetLicense sets License field to given value.

### HasLicense

`func (o *AwsMarketplaceEventBridgeEventDetail) HasLicense() bool`

HasLicense returns a boolean if a field has been set.

### GetManagementEvent

`func (o *AwsMarketplaceEventBridgeEventDetail) GetManagementEvent() bool`

GetManagementEvent returns the ManagementEvent field if non-nil, zero value otherwise.

### GetManagementEventOk

`func (o *AwsMarketplaceEventBridgeEventDetail) GetManagementEventOk() (*bool, bool)`

GetManagementEventOk returns a tuple with the ManagementEvent field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetManagementEvent

`func (o *AwsMarketplaceEventBridgeEventDetail) SetManagementEvent(v bool)`

SetManagementEvent sets ManagementEvent field to given value.

### HasManagementEvent

`func (o *AwsMarketplaceEventBridgeEventDetail) HasManagementEvent() bool`

HasManagementEvent returns a boolean if a field has been set.

### GetManufacturer

`func (o *AwsMarketplaceEventBridgeEventDetail) GetManufacturer() AwsMarketplaceEventBridgeEventAccount`

GetManufacturer returns the Manufacturer field if non-nil, zero value otherwise.

### GetManufacturerOk

`func (o *AwsMarketplaceEventBridgeEventDetail) GetManufacturerOk() (*AwsMarketplaceEventBridgeEventAccount, bool)`

GetManufacturerOk returns a tuple with the Manufacturer field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetManufacturer

`func (o *AwsMarketplaceEventBridgeEventDetail) SetManufacturer(v AwsMarketplaceEventBridgeEventAccount)`

SetManufacturer sets Manufacturer field to given value.

### HasManufacturer

`func (o *AwsMarketplaceEventBridgeEventDetail) HasManufacturer() bool`

HasManufacturer returns a boolean if a field has been set.

### GetOffer

`func (o *AwsMarketplaceEventBridgeEventDetail) GetOffer() AwsMarketplaceEventBridgeEventOffer`

GetOffer returns the Offer field if non-nil, zero value otherwise.

### GetOfferOk

`func (o *AwsMarketplaceEventBridgeEventDetail) GetOfferOk() (*AwsMarketplaceEventBridgeEventOffer, bool)`

GetOfferOk returns a tuple with the Offer field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetOffer

`func (o *AwsMarketplaceEventBridgeEventDetail) SetOffer(v AwsMarketplaceEventBridgeEventOffer)`

SetOffer sets Offer field to given value.

### HasOffer

`func (o *AwsMarketplaceEventBridgeEventDetail) HasOffer() bool`

HasOffer returns a boolean if a field has been set.

### GetProduct

`func (o *AwsMarketplaceEventBridgeEventDetail) GetProduct() AwsMarketplaceEventBridgeEventProduct`

GetProduct returns the Product field if non-nil, zero value otherwise.

### GetProductOk

`func (o *AwsMarketplaceEventBridgeEventDetail) GetProductOk() (*AwsMarketplaceEventBridgeEventProduct, bool)`

GetProductOk returns a tuple with the Product field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetProduct

`func (o *AwsMarketplaceEventBridgeEventDetail) SetProduct(v AwsMarketplaceEventBridgeEventProduct)`

SetProduct sets Product field to given value.

### HasProduct

`func (o *AwsMarketplaceEventBridgeEventDetail) HasProduct() bool`

HasProduct returns a boolean if a field has been set.

### GetProposer

`func (o *AwsMarketplaceEventBridgeEventDetail) GetProposer() AwsMarketplaceEventBridgeEventAccount`

GetProposer returns the Proposer field if non-nil, zero value otherwise.

### GetProposerOk

`func (o *AwsMarketplaceEventBridgeEventDetail) GetProposerOk() (*AwsMarketplaceEventBridgeEventAccount, bool)`

GetProposerOk returns a tuple with the Proposer field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetProposer

`func (o *AwsMarketplaceEventBridgeEventDetail) SetProposer(v AwsMarketplaceEventBridgeEventAccount)`

SetProposer sets Proposer field to given value.

### HasProposer

`func (o *AwsMarketplaceEventBridgeEventDetail) HasProposer() bool`

HasProposer returns a boolean if a field has been set.

### GetRenewalSummary

`func (o *AwsMarketplaceEventBridgeEventDetail) GetRenewalSummary() AwsMarketplaceEventBridgeEventRenewalSummary`

GetRenewalSummary returns the RenewalSummary field if non-nil, zero value otherwise.

### GetRenewalSummaryOk

`func (o *AwsMarketplaceEventBridgeEventDetail) GetRenewalSummaryOk() (*AwsMarketplaceEventBridgeEventRenewalSummary, bool)`

GetRenewalSummaryOk returns a tuple with the RenewalSummary field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRenewalSummary

`func (o *AwsMarketplaceEventBridgeEventDetail) SetRenewalSummary(v AwsMarketplaceEventBridgeEventRenewalSummary)`

SetRenewalSummary sets RenewalSummary field to given value.

### HasRenewalSummary

`func (o *AwsMarketplaceEventBridgeEventDetail) HasRenewalSummary() bool`

HasRenewalSummary returns a boolean if a field has been set.

### GetRequestID

`func (o *AwsMarketplaceEventBridgeEventDetail) GetRequestID() string`

GetRequestID returns the RequestID field if non-nil, zero value otherwise.

### GetRequestIDOk

`func (o *AwsMarketplaceEventBridgeEventDetail) GetRequestIDOk() (*string, bool)`

GetRequestIDOk returns a tuple with the RequestID field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRequestID

`func (o *AwsMarketplaceEventBridgeEventDetail) SetRequestID(v string)`

SetRequestID sets RequestID field to given value.

### HasRequestID

`func (o *AwsMarketplaceEventBridgeEventDetail) HasRequestID() bool`

HasRequestID returns a boolean if a field has been set.

### GetRequestParameters

`func (o *AwsMarketplaceEventBridgeEventDetail) GetRequestParameters() map[string]interface{}`

GetRequestParameters returns the RequestParameters field if non-nil, zero value otherwise.

### GetRequestParametersOk

`func (o *AwsMarketplaceEventBridgeEventDetail) GetRequestParametersOk() (*map[string]interface{}, bool)`

GetRequestParametersOk returns a tuple with the RequestParameters field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRequestParameters

`func (o *AwsMarketplaceEventBridgeEventDetail) SetRequestParameters(v map[string]interface{})`

SetRequestParameters sets RequestParameters field to given value.

### HasRequestParameters

`func (o *AwsMarketplaceEventBridgeEventDetail) HasRequestParameters() bool`

HasRequestParameters returns a boolean if a field has been set.

### GetResaleAuthorization

`func (o *AwsMarketplaceEventBridgeEventDetail) GetResaleAuthorization() AwsMarketplaceEventBridgeEventResaleAuthorization`

GetResaleAuthorization returns the ResaleAuthorization field if non-nil, zero value otherwise.

### GetResaleAuthorizationOk

`func (o *AwsMarketplaceEventBridgeEventDetail) GetResaleAuthorizationOk() (*AwsMarketplaceEventBridgeEventResaleAuthorization, bool)`

GetResaleAuthorizationOk returns a tuple with the ResaleAuthorization field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetResaleAuthorization

`func (o *AwsMarketplaceEventBridgeEventDetail) SetResaleAuthorization(v AwsMarketplaceEventBridgeEventResaleAuthorization)`

SetResaleAuthorization sets ResaleAuthorization field to given value.

### HasResaleAuthorization

`func (o *AwsMarketplaceEventBridgeEventDetail) HasResaleAuthorization() bool`

HasResaleAuthorization returns a boolean if a field has been set.

### GetResponseElements

`func (o *AwsMarketplaceEventBridgeEventDetail) GetResponseElements() map[string]interface{}`

GetResponseElements returns the ResponseElements field if non-nil, zero value otherwise.

### GetResponseElementsOk

`func (o *AwsMarketplaceEventBridgeEventDetail) GetResponseElementsOk() (*map[string]interface{}, bool)`

GetResponseElementsOk returns a tuple with the ResponseElements field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetResponseElements

`func (o *AwsMarketplaceEventBridgeEventDetail) SetResponseElements(v map[string]interface{})`

SetResponseElements sets ResponseElements field to given value.

### HasResponseElements

`func (o *AwsMarketplaceEventBridgeEventDetail) HasResponseElements() bool`

HasResponseElements returns a boolean if a field has been set.

### GetSellerOfRecord

`func (o *AwsMarketplaceEventBridgeEventDetail) GetSellerOfRecord() AwsMarketplaceEventBridgeEventAccount`

GetSellerOfRecord returns the SellerOfRecord field if non-nil, zero value otherwise.

### GetSellerOfRecordOk

`func (o *AwsMarketplaceEventBridgeEventDetail) GetSellerOfRecordOk() (*AwsMarketplaceEventBridgeEventAccount, bool)`

GetSellerOfRecordOk returns a tuple with the SellerOfRecord field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSellerOfRecord

`func (o *AwsMarketplaceEventBridgeEventDetail) SetSellerOfRecord(v AwsMarketplaceEventBridgeEventAccount)`

SetSellerOfRecord sets SellerOfRecord field to given value.

### HasSellerOfRecord

`func (o *AwsMarketplaceEventBridgeEventDetail) HasSellerOfRecord() bool`

HasSellerOfRecord returns a boolean if a field has been set.

### GetTargetedBuyerAccountIds

`func (o *AwsMarketplaceEventBridgeEventDetail) GetTargetedBuyerAccountIds() []string`

GetTargetedBuyerAccountIds returns the TargetedBuyerAccountIds field if non-nil, zero value otherwise.

### GetTargetedBuyerAccountIdsOk

`func (o *AwsMarketplaceEventBridgeEventDetail) GetTargetedBuyerAccountIdsOk() (*[]string, bool)`

GetTargetedBuyerAccountIdsOk returns a tuple with the TargetedBuyerAccountIds field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTargetedBuyerAccountIds

`func (o *AwsMarketplaceEventBridgeEventDetail) SetTargetedBuyerAccountIds(v []string)`

SetTargetedBuyerAccountIds sets TargetedBuyerAccountIds field to given value.

### HasTargetedBuyerAccountIds

`func (o *AwsMarketplaceEventBridgeEventDetail) HasTargetedBuyerAccountIds() bool`

HasTargetedBuyerAccountIds returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


