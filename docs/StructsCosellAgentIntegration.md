# StructsCosellAgentIntegration

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Mode** | [**StructsCosellAgentAccessMode**](StructsCosellAgentAccessMode.md) |  | 
**Partner** | **string** |  | 
**PartnerId** | Pointer to **string** | PartnerID names which of the org&#39;s connections for this partner and service the agent uses, for an org that has several (two Salesforce orgs, two Slack workspaces). Without it the AI service cannot tell them apart and the agent runs without that integration. The agent uses one connection per partner and service, so an integration is listed once whatever its PartnerID. | [optional] 
**Service** | **string** |  | 

## Methods

### NewStructsCosellAgentIntegration

`func NewStructsCosellAgentIntegration(mode StructsCosellAgentAccessMode, partner string, service string, ) *StructsCosellAgentIntegration`

NewStructsCosellAgentIntegration instantiates a new StructsCosellAgentIntegration object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewStructsCosellAgentIntegrationWithDefaults

`func NewStructsCosellAgentIntegrationWithDefaults() *StructsCosellAgentIntegration`

NewStructsCosellAgentIntegrationWithDefaults instantiates a new StructsCosellAgentIntegration object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetMode

`func (o *StructsCosellAgentIntegration) GetMode() StructsCosellAgentAccessMode`

GetMode returns the Mode field if non-nil, zero value otherwise.

### GetModeOk

`func (o *StructsCosellAgentIntegration) GetModeOk() (*StructsCosellAgentAccessMode, bool)`

GetModeOk returns a tuple with the Mode field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMode

`func (o *StructsCosellAgentIntegration) SetMode(v StructsCosellAgentAccessMode)`

SetMode sets Mode field to given value.


### GetPartner

`func (o *StructsCosellAgentIntegration) GetPartner() string`

GetPartner returns the Partner field if non-nil, zero value otherwise.

### GetPartnerOk

`func (o *StructsCosellAgentIntegration) GetPartnerOk() (*string, bool)`

GetPartnerOk returns a tuple with the Partner field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPartner

`func (o *StructsCosellAgentIntegration) SetPartner(v string)`

SetPartner sets Partner field to given value.


### GetPartnerId

`func (o *StructsCosellAgentIntegration) GetPartnerId() string`

GetPartnerId returns the PartnerId field if non-nil, zero value otherwise.

### GetPartnerIdOk

`func (o *StructsCosellAgentIntegration) GetPartnerIdOk() (*string, bool)`

GetPartnerIdOk returns a tuple with the PartnerId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPartnerId

`func (o *StructsCosellAgentIntegration) SetPartnerId(v string)`

SetPartnerId sets PartnerId field to given value.

### HasPartnerId

`func (o *StructsCosellAgentIntegration) HasPartnerId() bool`

HasPartnerId returns a boolean if a field has been set.

### GetService

`func (o *StructsCosellAgentIntegration) GetService() string`

GetService returns the Service field if non-nil, zero value otherwise.

### GetServiceOk

`func (o *StructsCosellAgentIntegration) GetServiceOk() (*string, bool)`

GetServiceOk returns a tuple with the Service field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetService

`func (o *StructsCosellAgentIntegration) SetService(v string)`

SetService sets Service field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


