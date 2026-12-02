# OfferFieldMappingConfigInfo

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**AwsFillers** | Pointer to **[]map[string]interface{}** | All field mapping rules for each AWS Offer field. | [optional] 
**AzureFillers** | Pointer to **[]map[string]interface{}** | All field mapping rules for each Azure Offer field. | [optional] 
**GcpFillers** | Pointer to **[]map[string]interface{}** | All field mapping rules for each GCP Offer field. | [optional] 
**PartnerSelectExpression** | Pointer to **string** | For some customers, it’s necessary to select the target cloud partner based on the data from the source Salesforce object. For example, if the Opportunity object has a field named Marketplace__c, we can use the expression {{ .Marketplace__c }} to evaluate its value and determine the target cloud partner. If Marketplace__c is set to &#x60;AWS&#x60;, the opportunity will be mapped to an AWS Offer, The evaluated result is expected to be one of AWS, Azure, or GCP. | [optional] 
**SourceObjectType** | Pointer to **string** | The type of source CRM object, usually an Opportunity or an CPQ Quote in Salesforce In Hubspot, it is always a Deal object for now | [optional] 

## Methods

### NewOfferFieldMappingConfigInfo

`func NewOfferFieldMappingConfigInfo() *OfferFieldMappingConfigInfo`

NewOfferFieldMappingConfigInfo instantiates a new OfferFieldMappingConfigInfo object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewOfferFieldMappingConfigInfoWithDefaults

`func NewOfferFieldMappingConfigInfoWithDefaults() *OfferFieldMappingConfigInfo`

NewOfferFieldMappingConfigInfoWithDefaults instantiates a new OfferFieldMappingConfigInfo object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetAwsFillers

`func (o *OfferFieldMappingConfigInfo) GetAwsFillers() []map[string]interface{}`

GetAwsFillers returns the AwsFillers field if non-nil, zero value otherwise.

### GetAwsFillersOk

`func (o *OfferFieldMappingConfigInfo) GetAwsFillersOk() (*[]map[string]interface{}, bool)`

GetAwsFillersOk returns a tuple with the AwsFillers field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAwsFillers

`func (o *OfferFieldMappingConfigInfo) SetAwsFillers(v []map[string]interface{})`

SetAwsFillers sets AwsFillers field to given value.

### HasAwsFillers

`func (o *OfferFieldMappingConfigInfo) HasAwsFillers() bool`

HasAwsFillers returns a boolean if a field has been set.

### GetAzureFillers

`func (o *OfferFieldMappingConfigInfo) GetAzureFillers() []map[string]interface{}`

GetAzureFillers returns the AzureFillers field if non-nil, zero value otherwise.

### GetAzureFillersOk

`func (o *OfferFieldMappingConfigInfo) GetAzureFillersOk() (*[]map[string]interface{}, bool)`

GetAzureFillersOk returns a tuple with the AzureFillers field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAzureFillers

`func (o *OfferFieldMappingConfigInfo) SetAzureFillers(v []map[string]interface{})`

SetAzureFillers sets AzureFillers field to given value.

### HasAzureFillers

`func (o *OfferFieldMappingConfigInfo) HasAzureFillers() bool`

HasAzureFillers returns a boolean if a field has been set.

### GetGcpFillers

`func (o *OfferFieldMappingConfigInfo) GetGcpFillers() []map[string]interface{}`

GetGcpFillers returns the GcpFillers field if non-nil, zero value otherwise.

### GetGcpFillersOk

`func (o *OfferFieldMappingConfigInfo) GetGcpFillersOk() (*[]map[string]interface{}, bool)`

GetGcpFillersOk returns a tuple with the GcpFillers field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetGcpFillers

`func (o *OfferFieldMappingConfigInfo) SetGcpFillers(v []map[string]interface{})`

SetGcpFillers sets GcpFillers field to given value.

### HasGcpFillers

`func (o *OfferFieldMappingConfigInfo) HasGcpFillers() bool`

HasGcpFillers returns a boolean if a field has been set.

### GetPartnerSelectExpression

`func (o *OfferFieldMappingConfigInfo) GetPartnerSelectExpression() string`

GetPartnerSelectExpression returns the PartnerSelectExpression field if non-nil, zero value otherwise.

### GetPartnerSelectExpressionOk

`func (o *OfferFieldMappingConfigInfo) GetPartnerSelectExpressionOk() (*string, bool)`

GetPartnerSelectExpressionOk returns a tuple with the PartnerSelectExpression field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPartnerSelectExpression

`func (o *OfferFieldMappingConfigInfo) SetPartnerSelectExpression(v string)`

SetPartnerSelectExpression sets PartnerSelectExpression field to given value.

### HasPartnerSelectExpression

`func (o *OfferFieldMappingConfigInfo) HasPartnerSelectExpression() bool`

HasPartnerSelectExpression returns a boolean if a field has been set.

### GetSourceObjectType

`func (o *OfferFieldMappingConfigInfo) GetSourceObjectType() string`

GetSourceObjectType returns the SourceObjectType field if non-nil, zero value otherwise.

### GetSourceObjectTypeOk

`func (o *OfferFieldMappingConfigInfo) GetSourceObjectTypeOk() (*string, bool)`

GetSourceObjectTypeOk returns a tuple with the SourceObjectType field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSourceObjectType

`func (o *OfferFieldMappingConfigInfo) SetSourceObjectType(v string)`

SetSourceObjectType sets SourceObjectType field to given value.

### HasSourceObjectType

`func (o *OfferFieldMappingConfigInfo) HasSourceObjectType() bool`

HasSourceObjectType returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


