# AwsMcpRecommendationAction

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**ActionId** | Pointer to **string** |  | [optional] 
**ActionType** | Pointer to [**StructsAwsMcpActionType**](StructsAwsMcpActionType.md) |  | [optional] 
**Label** | Pointer to **string** |  | [optional] 
**Payload** | Pointer to **map[string]map[string]interface{}** | Payload carries action-specific parameters interpreted by client/backend action handlers. | [optional] 
**PermissionKey** | Pointer to **string** | PermissionKey is an optional gate key checked by client before enabling this action. | [optional] 

## Methods

### NewAwsMcpRecommendationAction

`func NewAwsMcpRecommendationAction() *AwsMcpRecommendationAction`

NewAwsMcpRecommendationAction instantiates a new AwsMcpRecommendationAction object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewAwsMcpRecommendationActionWithDefaults

`func NewAwsMcpRecommendationActionWithDefaults() *AwsMcpRecommendationAction`

NewAwsMcpRecommendationActionWithDefaults instantiates a new AwsMcpRecommendationAction object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetActionId

`func (o *AwsMcpRecommendationAction) GetActionId() string`

GetActionId returns the ActionId field if non-nil, zero value otherwise.

### GetActionIdOk

`func (o *AwsMcpRecommendationAction) GetActionIdOk() (*string, bool)`

GetActionIdOk returns a tuple with the ActionId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetActionId

`func (o *AwsMcpRecommendationAction) SetActionId(v string)`

SetActionId sets ActionId field to given value.

### HasActionId

`func (o *AwsMcpRecommendationAction) HasActionId() bool`

HasActionId returns a boolean if a field has been set.

### GetActionType

`func (o *AwsMcpRecommendationAction) GetActionType() StructsAwsMcpActionType`

GetActionType returns the ActionType field if non-nil, zero value otherwise.

### GetActionTypeOk

`func (o *AwsMcpRecommendationAction) GetActionTypeOk() (*StructsAwsMcpActionType, bool)`

GetActionTypeOk returns a tuple with the ActionType field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetActionType

`func (o *AwsMcpRecommendationAction) SetActionType(v StructsAwsMcpActionType)`

SetActionType sets ActionType field to given value.

### HasActionType

`func (o *AwsMcpRecommendationAction) HasActionType() bool`

HasActionType returns a boolean if a field has been set.

### GetLabel

`func (o *AwsMcpRecommendationAction) GetLabel() string`

GetLabel returns the Label field if non-nil, zero value otherwise.

### GetLabelOk

`func (o *AwsMcpRecommendationAction) GetLabelOk() (*string, bool)`

GetLabelOk returns a tuple with the Label field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLabel

`func (o *AwsMcpRecommendationAction) SetLabel(v string)`

SetLabel sets Label field to given value.

### HasLabel

`func (o *AwsMcpRecommendationAction) HasLabel() bool`

HasLabel returns a boolean if a field has been set.

### GetPayload

`func (o *AwsMcpRecommendationAction) GetPayload() map[string]map[string]interface{}`

GetPayload returns the Payload field if non-nil, zero value otherwise.

### GetPayloadOk

`func (o *AwsMcpRecommendationAction) GetPayloadOk() (*map[string]map[string]interface{}, bool)`

GetPayloadOk returns a tuple with the Payload field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPayload

`func (o *AwsMcpRecommendationAction) SetPayload(v map[string]map[string]interface{})`

SetPayload sets Payload field to given value.

### HasPayload

`func (o *AwsMcpRecommendationAction) HasPayload() bool`

HasPayload returns a boolean if a field has been set.

### GetPermissionKey

`func (o *AwsMcpRecommendationAction) GetPermissionKey() string`

GetPermissionKey returns the PermissionKey field if non-nil, zero value otherwise.

### GetPermissionKeyOk

`func (o *AwsMcpRecommendationAction) GetPermissionKeyOk() (*string, bool)`

GetPermissionKeyOk returns a tuple with the PermissionKey field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPermissionKey

`func (o *AwsMcpRecommendationAction) SetPermissionKey(v string)`

SetPermissionKey sets PermissionKey field to given value.

### HasPermissionKey

`func (o *AwsMcpRecommendationAction) HasPermissionKey() bool`

HasPermissionKey returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


