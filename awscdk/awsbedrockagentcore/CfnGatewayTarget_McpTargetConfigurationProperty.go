package awsbedrockagentcore


// The MCP target configuration for the gateway target.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import "github.com/aws/aws-cdk-go/awscdk"
//
//   var parameterValues interface{}
//   var schemaDefinitionProperty_ SchemaDefinitionProperty
//
//   mcpTargetConfigurationProperty := &McpTargetConfigurationProperty{
//   	ApiGateway: &ApiGatewayTargetConfigurationProperty{
//   		ApiGatewayToolConfiguration: &ApiGatewayToolConfigurationProperty{
//   			ToolFilters: &[]interface{}{
//   				&ApiGatewayToolFilterProperty{
//   					FilterPath: jsii.String("filterPath"),
//   					Methods: &[]*string{
//   						jsii.String("methods"),
//   					},
//   				},
//   			},
//
//   			// the properties below are optional
//   			ToolOverrides: &[]interface{}{
//   				&ApiGatewayToolOverrideProperty{
//   					Method: jsii.String("method"),
//   					Name: jsii.String("name"),
//   					Path: jsii.String("path"),
//
//   					// the properties below are optional
//   					Description: jsii.String("description"),
//   				},
//   			},
//   		},
//   		RestApiId: jsii.String("restApiId"),
//   		Stage: jsii.String("stage"),
//   	},
//   	Connector: &ConnectorTargetConfigurationProperty{
//   		Source: &ConnectorSourceProperty{
//   			ConnectorId: jsii.String("connectorId"),
//   		},
//
//   		// the properties below are optional
//   		Configurations: &[]interface{}{
//   			&ConnectorConfigurationProperty{
//   				Name: jsii.String("name"),
//
//   				// the properties below are optional
//   				Description: jsii.String("description"),
//   				ParameterOverrides: &[]interface{}{
//   					&ConnectorParameterOverrideProperty{
//   						Path: jsii.String("path"),
//
//   						// the properties below are optional
//   						Description: jsii.String("description"),
//   						Visible: jsii.Boolean(false),
//   					},
//   				},
//   				ParameterValues: parameterValues,
//   			},
//   		},
//   		Enabled: &[]*string{
//   			jsii.String("enabled"),
//   		},
//   	},
//   	Lambda: &McpLambdaTargetConfigurationProperty{
//   		LambdaArn: jsii.String("lambdaArn"),
//   		ToolSchema: &ToolSchemaProperty{
//   			InlinePayload: &[]interface{}{
//   				&ToolDefinitionProperty{
//   					Description: jsii.String("description"),
//   					InputSchema: &SchemaDefinitionProperty{
//   						Type: jsii.String("type"),
//
//   						// the properties below are optional
//   						Description: jsii.String("description"),
//   						Items: schemaDefinitionProperty_,
//   						Properties: map[string]interface{}{
//   							"propertiesKey": schemaDefinitionProperty_,
//   						},
//   						Required: &[]*string{
//   							jsii.String("required"),
//   						},
//   					},
//   					Name: jsii.String("name"),
//
//   					// the properties below are optional
//   					OutputSchema: &SchemaDefinitionProperty{
//   						Type: jsii.String("type"),
//
//   						// the properties below are optional
//   						Description: jsii.String("description"),
//   						Items: schemaDefinitionProperty_,
//   						Properties: map[string]interface{}{
//   							"propertiesKey": schemaDefinitionProperty_,
//   						},
//   						Required: &[]*string{
//   							jsii.String("required"),
//   						},
//   					},
//   				},
//   			},
//   			S3: &S3ConfigurationProperty{
//   				BucketOwnerAccountId: jsii.String("bucketOwnerAccountId"),
//   				Uri: jsii.String("uri"),
//   			},
//   		},
//   	},
//   	McpServer: &McpServerTargetConfigurationProperty{
//   		Endpoint: jsii.String("endpoint"),
//
//   		// the properties below are optional
//   		ListingMode: jsii.String("listingMode"),
//   		McpToolSchema: &McpToolSchemaConfigurationProperty{
//   			InlinePayload: jsii.String("inlinePayload"),
//   			S3: &S3ConfigurationProperty{
//   				BucketOwnerAccountId: jsii.String("bucketOwnerAccountId"),
//   				Uri: jsii.String("uri"),
//   			},
//   		},
//   		ResourcePriority: jsii.Number(123),
//   	},
//   	OpenApiSchema: &ApiSchemaConfigurationProperty{
//   		InlinePayload: jsii.String("inlinePayload"),
//   		S3: &S3ConfigurationProperty{
//   			BucketOwnerAccountId: jsii.String("bucketOwnerAccountId"),
//   			Uri: jsii.String("uri"),
//   		},
//   	},
//   	SmithyModel: &ApiSchemaConfigurationProperty{
//   		InlinePayload: jsii.String("inlinePayload"),
//   		S3: &S3ConfigurationProperty{
//   			BucketOwnerAccountId: jsii.String("bucketOwnerAccountId"),
//   			Uri: jsii.String("uri"),
//   		},
//   	},
//   }
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-bedrockagentcore-gatewaytarget-mcptargetconfiguration.html
//
type CfnGatewayTarget_McpTargetConfigurationProperty struct {
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-bedrockagentcore-gatewaytarget-mcptargetconfiguration.html#cfn-bedrockagentcore-gatewaytarget-mcptargetconfiguration-apigateway
	//
	ApiGateway interface{} `field:"optional" json:"apiGateway" yaml:"apiGateway"`
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-bedrockagentcore-gatewaytarget-mcptargetconfiguration.html#cfn-bedrockagentcore-gatewaytarget-mcptargetconfiguration-connector
	//
	Connector interface{} `field:"optional" json:"connector" yaml:"connector"`
	// The Lambda MCP configuration for the gateway target.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-bedrockagentcore-gatewaytarget-mcptargetconfiguration.html#cfn-bedrockagentcore-gatewaytarget-mcptargetconfiguration-lambda
	//
	Lambda interface{} `field:"optional" json:"lambda" yaml:"lambda"`
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-bedrockagentcore-gatewaytarget-mcptargetconfiguration.html#cfn-bedrockagentcore-gatewaytarget-mcptargetconfiguration-mcpserver
	//
	McpServer interface{} `field:"optional" json:"mcpServer" yaml:"mcpServer"`
	// The OpenApi schema for the gateway target MCP configuration.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-bedrockagentcore-gatewaytarget-mcptargetconfiguration.html#cfn-bedrockagentcore-gatewaytarget-mcptargetconfiguration-openapischema
	//
	OpenApiSchema interface{} `field:"optional" json:"openApiSchema" yaml:"openApiSchema"`
	// The target configuration for the Smithy model target.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-bedrockagentcore-gatewaytarget-mcptargetconfiguration.html#cfn-bedrockagentcore-gatewaytarget-mcptargetconfiguration-smithymodel
	//
	SmithyModel interface{} `field:"optional" json:"smithyModel" yaml:"smithyModel"`
}

