package awsglue


// Configuration for HTTP request and response handling.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import "github.com/aws/aws-cdk-go/awscdk"
//
//   restConfigurationProperty := &RestConfigurationProperty{
//   	EntityConfigurations: map[string]interface{}{
//   		"entityConfigurationsKey": &EntityConfigurationProperty{
//   			Schema: map[string]interface{}{
//   				"schemaKey": &FieldDefinitionProperty{
//   					FieldDataType: jsii.String("fieldDataType"),
//   					Name: jsii.String("name"),
//
//   					// the properties below are optional
//   					FilterOverrides: &FilterOverridesProperty{
//   						BetweenConfiguration: &BetweenConfigurationProperty{
//   							HighBoundKey: jsii.String("highBoundKey"),
//   							LowBoundKey: jsii.String("lowBoundKey"),
//   							Template: jsii.String("template"),
//   						},
//   						DateTimeFormat: jsii.String("dateTimeFormat"),
//   						FieldName: jsii.String("fieldName"),
//   						OperatorMappings: map[string]*string{
//   							"operatorMappingsKey": jsii.String("operatorMappings"),
//   						},
//   					},
//   					IsNullable: jsii.Boolean(false),
//   					IsOrderable: jsii.Boolean(false),
//   					IsPartitionable: jsii.Boolean(false),
//   					IsQueryable: jsii.Boolean(false),
//   					ResponseDateFormat: jsii.String("responseDateFormat"),
//   				},
//   			},
//   			SourceConfiguration: &SourceConfigurationProperty{
//   				FilterConfiguration: &FilterConfigurationProperty{
//   					FilterMode: jsii.String("filterMode"),
//
//   					// the properties below are optional
//   					BetweenConfiguration: &BetweenConfigurationProperty{
//   						HighBoundKey: jsii.String("highBoundKey"),
//   						LowBoundKey: jsii.String("lowBoundKey"),
//   						Template: jsii.String("template"),
//   					},
//   					DateTimeFormat: jsii.String("dateTimeFormat"),
//   					FilterStringConfiguration: &FilterStringConfigurationProperty{
//   						QueryParameterName: jsii.String("queryParameterName"),
//
//   						// the properties below are optional
//   						QuoteCharacter: jsii.String("quoteCharacter"),
//   						QuoteStringValues: jsii.Boolean(false),
//   					},
//   					OperatorMappings: map[string]*string{
//   						"operatorMappingsKey": jsii.String("operatorMappings"),
//   					},
//   					StripQuotes: jsii.Boolean(false),
//   				},
//   				PaginationConfiguration: &PaginationConfigurationProperty{
//   					CursorConfiguration: &CursorConfigurationProperty{
//   						NextPage: &ExtractedParameterProperty{
//   							DefaultValue: jsii.String("defaultValue"),
//   							Key: jsii.String("key"),
//   							PropertyLocation: jsii.String("propertyLocation"),
//   							Value: &ResponseExtractionMappingProperty{
//   								ContentPath: jsii.String("contentPath"),
//   								HeaderKey: jsii.String("headerKey"),
//   							},
//   						},
//
//   						// the properties below are optional
//   						LimitParameter: &ExtractedParameterProperty{
//   							DefaultValue: jsii.String("defaultValue"),
//   							Key: jsii.String("key"),
//   							PropertyLocation: jsii.String("propertyLocation"),
//   							Value: &ResponseExtractionMappingProperty{
//   								ContentPath: jsii.String("contentPath"),
//   								HeaderKey: jsii.String("headerKey"),
//   							},
//   						},
//   					},
//   					OffsetConfiguration: &OffsetConfigurationProperty{
//   						LimitParameter: &ExtractedParameterProperty{
//   							DefaultValue: jsii.String("defaultValue"),
//   							Key: jsii.String("key"),
//   							PropertyLocation: jsii.String("propertyLocation"),
//   							Value: &ResponseExtractionMappingProperty{
//   								ContentPath: jsii.String("contentPath"),
//   								HeaderKey: jsii.String("headerKey"),
//   							},
//   						},
//   						OffsetParameter: &ExtractedParameterProperty{
//   							DefaultValue: jsii.String("defaultValue"),
//   							Key: jsii.String("key"),
//   							PropertyLocation: jsii.String("propertyLocation"),
//   							Value: &ResponseExtractionMappingProperty{
//   								ContentPath: jsii.String("contentPath"),
//   								HeaderKey: jsii.String("headerKey"),
//   							},
//   						},
//   					},
//   				},
//   				RequestMethod: jsii.String("requestMethod"),
//   				RequestParameters: &[]interface{}{
//   					&ConnectorPropertyProperty{
//   						Name: jsii.String("name"),
//   						PropertyType: jsii.String("propertyType"),
//   						Required: jsii.Boolean(false),
//
//   						// the properties below are optional
//   						AllowedValues: &[]*string{
//   							jsii.String("allowedValues"),
//   						},
//   						DefaultValue: jsii.String("defaultValue"),
//   						KeyOverride: jsii.String("keyOverride"),
//   						PropertyLocation: jsii.String("propertyLocation"),
//   					},
//   				},
//   				RequestPath: jsii.String("requestPath"),
//   				ResponseConfiguration: &ResponseConfigurationProperty{
//   					ResultPath: jsii.String("resultPath"),
//
//   					// the properties below are optional
//   					ErrorPath: jsii.String("errorPath"),
//   				},
//   			},
//   		},
//   	},
//   	GlobalSourceConfiguration: &SourceConfigurationProperty{
//   		FilterConfiguration: &FilterConfigurationProperty{
//   			FilterMode: jsii.String("filterMode"),
//
//   			// the properties below are optional
//   			BetweenConfiguration: &BetweenConfigurationProperty{
//   				HighBoundKey: jsii.String("highBoundKey"),
//   				LowBoundKey: jsii.String("lowBoundKey"),
//   				Template: jsii.String("template"),
//   			},
//   			DateTimeFormat: jsii.String("dateTimeFormat"),
//   			FilterStringConfiguration: &FilterStringConfigurationProperty{
//   				QueryParameterName: jsii.String("queryParameterName"),
//
//   				// the properties below are optional
//   				QuoteCharacter: jsii.String("quoteCharacter"),
//   				QuoteStringValues: jsii.Boolean(false),
//   			},
//   			OperatorMappings: map[string]*string{
//   				"operatorMappingsKey": jsii.String("operatorMappings"),
//   			},
//   			StripQuotes: jsii.Boolean(false),
//   		},
//   		PaginationConfiguration: &PaginationConfigurationProperty{
//   			CursorConfiguration: &CursorConfigurationProperty{
//   				NextPage: &ExtractedParameterProperty{
//   					DefaultValue: jsii.String("defaultValue"),
//   					Key: jsii.String("key"),
//   					PropertyLocation: jsii.String("propertyLocation"),
//   					Value: &ResponseExtractionMappingProperty{
//   						ContentPath: jsii.String("contentPath"),
//   						HeaderKey: jsii.String("headerKey"),
//   					},
//   				},
//
//   				// the properties below are optional
//   				LimitParameter: &ExtractedParameterProperty{
//   					DefaultValue: jsii.String("defaultValue"),
//   					Key: jsii.String("key"),
//   					PropertyLocation: jsii.String("propertyLocation"),
//   					Value: &ResponseExtractionMappingProperty{
//   						ContentPath: jsii.String("contentPath"),
//   						HeaderKey: jsii.String("headerKey"),
//   					},
//   				},
//   			},
//   			OffsetConfiguration: &OffsetConfigurationProperty{
//   				LimitParameter: &ExtractedParameterProperty{
//   					DefaultValue: jsii.String("defaultValue"),
//   					Key: jsii.String("key"),
//   					PropertyLocation: jsii.String("propertyLocation"),
//   					Value: &ResponseExtractionMappingProperty{
//   						ContentPath: jsii.String("contentPath"),
//   						HeaderKey: jsii.String("headerKey"),
//   					},
//   				},
//   				OffsetParameter: &ExtractedParameterProperty{
//   					DefaultValue: jsii.String("defaultValue"),
//   					Key: jsii.String("key"),
//   					PropertyLocation: jsii.String("propertyLocation"),
//   					Value: &ResponseExtractionMappingProperty{
//   						ContentPath: jsii.String("contentPath"),
//   						HeaderKey: jsii.String("headerKey"),
//   					},
//   				},
//   			},
//   		},
//   		RequestMethod: jsii.String("requestMethod"),
//   		RequestParameters: &[]interface{}{
//   			&ConnectorPropertyProperty{
//   				Name: jsii.String("name"),
//   				PropertyType: jsii.String("propertyType"),
//   				Required: jsii.Boolean(false),
//
//   				// the properties below are optional
//   				AllowedValues: &[]*string{
//   					jsii.String("allowedValues"),
//   				},
//   				DefaultValue: jsii.String("defaultValue"),
//   				KeyOverride: jsii.String("keyOverride"),
//   				PropertyLocation: jsii.String("propertyLocation"),
//   			},
//   		},
//   		RequestPath: jsii.String("requestPath"),
//   		ResponseConfiguration: &ResponseConfigurationProperty{
//   			ResultPath: jsii.String("resultPath"),
//
//   			// the properties below are optional
//   			ErrorPath: jsii.String("errorPath"),
//   		},
//   	},
//   	ValidationEndpointConfiguration: &ValidationEndpointConfigurationProperty{
//   		RequestMethod: jsii.String("requestMethod"),
//   		RequestPath: jsii.String("requestPath"),
//   	},
//   }
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-glue-connectiontype-restconfiguration.html
//
type CfnConnectionType_RestConfigurationProperty struct {
	// A map of entity configurations.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-glue-connectiontype-restconfiguration.html#cfn-glue-connectiontype-restconfiguration-entityconfigurations
	//
	EntityConfigurations interface{} `field:"optional" json:"entityConfigurations" yaml:"entityConfigurations"`
	// Configuration that defines how to make requests to endpoints.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-glue-connectiontype-restconfiguration.html#cfn-glue-connectiontype-restconfiguration-globalsourceconfiguration
	//
	GlobalSourceConfiguration interface{} `field:"optional" json:"globalSourceConfiguration" yaml:"globalSourceConfiguration"`
	// Configuration for the validation endpoint.
	//
	// Only supports RequestMethod and RequestPath.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-glue-connectiontype-restconfiguration.html#cfn-glue-connectiontype-restconfiguration-validationendpointconfiguration
	//
	ValidationEndpointConfiguration interface{} `field:"optional" json:"validationEndpointConfiguration" yaml:"validationEndpointConfiguration"`
}

