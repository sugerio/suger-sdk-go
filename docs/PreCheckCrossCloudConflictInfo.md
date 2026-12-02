# PreCheckCrossCloudConflictInfo

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**CreationTime** | Pointer to **time.Time** | When the conflict was detected. | [optional] 
**EntityId** | Pointer to **string** | The Suger ID of the conflicting record. | [optional] 
**EntityType** | Pointer to [**EntityType**](EntityType.md) | The type of the conflicting record: OFFER. | [optional] 
**MatchType** | Pointer to [**PreCheckCrossCloudConflictMatchType**](PreCheckCrossCloudConflictMatchType.md) | How the conflict was matched. | [optional] 
**MatchValue** | Pointer to **string** | The value that matched. | [optional] 
**Partner** | Pointer to [**Partner**](Partner.md) | The cloud marketplace where the conflicting record was found. | [optional] 
**SkippedAction** | Pointer to [**PreCheckCrossCloudConflictAction**](PreCheckCrossCloudConflictAction.md) | The automated action that was skipped. | [optional] 
**SkippedStage** | Pointer to **string** | The marketplace stage the referral was blocked from moving into. | [optional] 

## Methods

### NewPreCheckCrossCloudConflictInfo

`func NewPreCheckCrossCloudConflictInfo() *PreCheckCrossCloudConflictInfo`

NewPreCheckCrossCloudConflictInfo instantiates a new PreCheckCrossCloudConflictInfo object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewPreCheckCrossCloudConflictInfoWithDefaults

`func NewPreCheckCrossCloudConflictInfoWithDefaults() *PreCheckCrossCloudConflictInfo`

NewPreCheckCrossCloudConflictInfoWithDefaults instantiates a new PreCheckCrossCloudConflictInfo object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetCreationTime

`func (o *PreCheckCrossCloudConflictInfo) GetCreationTime() time.Time`

GetCreationTime returns the CreationTime field if non-nil, zero value otherwise.

### GetCreationTimeOk

`func (o *PreCheckCrossCloudConflictInfo) GetCreationTimeOk() (*time.Time, bool)`

GetCreationTimeOk returns a tuple with the CreationTime field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCreationTime

`func (o *PreCheckCrossCloudConflictInfo) SetCreationTime(v time.Time)`

SetCreationTime sets CreationTime field to given value.

### HasCreationTime

`func (o *PreCheckCrossCloudConflictInfo) HasCreationTime() bool`

HasCreationTime returns a boolean if a field has been set.

### GetEntityId

`func (o *PreCheckCrossCloudConflictInfo) GetEntityId() string`

GetEntityId returns the EntityId field if non-nil, zero value otherwise.

### GetEntityIdOk

`func (o *PreCheckCrossCloudConflictInfo) GetEntityIdOk() (*string, bool)`

GetEntityIdOk returns a tuple with the EntityId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetEntityId

`func (o *PreCheckCrossCloudConflictInfo) SetEntityId(v string)`

SetEntityId sets EntityId field to given value.

### HasEntityId

`func (o *PreCheckCrossCloudConflictInfo) HasEntityId() bool`

HasEntityId returns a boolean if a field has been set.

### GetEntityType

`func (o *PreCheckCrossCloudConflictInfo) GetEntityType() EntityType`

GetEntityType returns the EntityType field if non-nil, zero value otherwise.

### GetEntityTypeOk

`func (o *PreCheckCrossCloudConflictInfo) GetEntityTypeOk() (*EntityType, bool)`

GetEntityTypeOk returns a tuple with the EntityType field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetEntityType

`func (o *PreCheckCrossCloudConflictInfo) SetEntityType(v EntityType)`

SetEntityType sets EntityType field to given value.

### HasEntityType

`func (o *PreCheckCrossCloudConflictInfo) HasEntityType() bool`

HasEntityType returns a boolean if a field has been set.

### GetMatchType

`func (o *PreCheckCrossCloudConflictInfo) GetMatchType() PreCheckCrossCloudConflictMatchType`

GetMatchType returns the MatchType field if non-nil, zero value otherwise.

### GetMatchTypeOk

`func (o *PreCheckCrossCloudConflictInfo) GetMatchTypeOk() (*PreCheckCrossCloudConflictMatchType, bool)`

GetMatchTypeOk returns a tuple with the MatchType field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMatchType

`func (o *PreCheckCrossCloudConflictInfo) SetMatchType(v PreCheckCrossCloudConflictMatchType)`

SetMatchType sets MatchType field to given value.

### HasMatchType

`func (o *PreCheckCrossCloudConflictInfo) HasMatchType() bool`

HasMatchType returns a boolean if a field has been set.

### GetMatchValue

`func (o *PreCheckCrossCloudConflictInfo) GetMatchValue() string`

GetMatchValue returns the MatchValue field if non-nil, zero value otherwise.

### GetMatchValueOk

`func (o *PreCheckCrossCloudConflictInfo) GetMatchValueOk() (*string, bool)`

GetMatchValueOk returns a tuple with the MatchValue field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMatchValue

`func (o *PreCheckCrossCloudConflictInfo) SetMatchValue(v string)`

SetMatchValue sets MatchValue field to given value.

### HasMatchValue

`func (o *PreCheckCrossCloudConflictInfo) HasMatchValue() bool`

HasMatchValue returns a boolean if a field has been set.

### GetPartner

`func (o *PreCheckCrossCloudConflictInfo) GetPartner() Partner`

GetPartner returns the Partner field if non-nil, zero value otherwise.

### GetPartnerOk

`func (o *PreCheckCrossCloudConflictInfo) GetPartnerOk() (*Partner, bool)`

GetPartnerOk returns a tuple with the Partner field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPartner

`func (o *PreCheckCrossCloudConflictInfo) SetPartner(v Partner)`

SetPartner sets Partner field to given value.

### HasPartner

`func (o *PreCheckCrossCloudConflictInfo) HasPartner() bool`

HasPartner returns a boolean if a field has been set.

### GetSkippedAction

`func (o *PreCheckCrossCloudConflictInfo) GetSkippedAction() PreCheckCrossCloudConflictAction`

GetSkippedAction returns the SkippedAction field if non-nil, zero value otherwise.

### GetSkippedActionOk

`func (o *PreCheckCrossCloudConflictInfo) GetSkippedActionOk() (*PreCheckCrossCloudConflictAction, bool)`

GetSkippedActionOk returns a tuple with the SkippedAction field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSkippedAction

`func (o *PreCheckCrossCloudConflictInfo) SetSkippedAction(v PreCheckCrossCloudConflictAction)`

SetSkippedAction sets SkippedAction field to given value.

### HasSkippedAction

`func (o *PreCheckCrossCloudConflictInfo) HasSkippedAction() bool`

HasSkippedAction returns a boolean if a field has been set.

### GetSkippedStage

`func (o *PreCheckCrossCloudConflictInfo) GetSkippedStage() string`

GetSkippedStage returns the SkippedStage field if non-nil, zero value otherwise.

### GetSkippedStageOk

`func (o *PreCheckCrossCloudConflictInfo) GetSkippedStageOk() (*string, bool)`

GetSkippedStageOk returns a tuple with the SkippedStage field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSkippedStage

`func (o *PreCheckCrossCloudConflictInfo) SetSkippedStage(v string)`

SetSkippedStage sets SkippedStage field to given value.

### HasSkippedStage

`func (o *PreCheckCrossCloudConflictInfo) HasSkippedStage() bool`

HasSkippedStage returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


