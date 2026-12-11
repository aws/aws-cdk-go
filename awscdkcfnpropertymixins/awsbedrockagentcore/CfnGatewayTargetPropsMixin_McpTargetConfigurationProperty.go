package awsbedrockagentcore


// The MCP target configuration for the gateway target.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import "github.com/aws/aws-cdk-go/awscdkcfnpropertymixins"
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
//   			ToolOverrides: &[]interface{}{
//   				&ApiGatewayToolOverrideProperty{
//   					Description: jsii.String("description"),
//   					Method: jsii.String("method"),
//   					Name: jsii.String("name"),
//   					Path: jsii.String("path"),
//   				},
//   			},
//   		},
//   		RestApiId: jsii.String("restApiId"),
//   		Stage: jsii.String("stage"),
//   	},
//   	Connector: &ConnectorTargetConfigurationProperty{
//   		Configurations: &[]interface{}{
//   			&ConnectorConfigurationProperty{
//   				Description: jsii.String("description"),
//   				Name: jsii.String("name"),
//   				ParameterOverrides: &[]interface{}{
//   					&ConnectorParameterOverrideProperty{
//   						Description: jsii.String("description"),
//   						Path: jsii.String("path"),
//   						Visible: jsii.Boolean(false),
//   					},
//   				},
//   				ParameterValues: parameterValues,
//   			},
//   		},
//   		Enabled: &[]*string{
//   			jsii.String("enabled"),
//   		},
//   		Source: &ConnectorSourceProperty{
//   			ConnectorId: jsii.String("connectorId"),
//   		},
//   	},
//   	Lambda: &McpLambdaTargetConfigurationProperty{
//   		LambdaArn: jsii.String("lambdaArn"),
//   		ToolSchema: &ToolSchemaProperty{
//   			InlinePayload: &[]interface{}{
//   				&ToolDefinitionProperty{
//   					Description: jsii.String("description"),
//   					InputSchema: &SchemaDefinitionProperty{
//   						Description: jsii.String("description"),
//   						Items: schemaDefinitionProperty_,
//   						Properties: map[string]interface{}{
//   							"propertiesKey": schemaDefinitionProperty_,
//   						},
//   						Required: &[]*string{
//   							jsii.String("required"),
//   						},
//   						Type: jsii.String("type"),
//   					},
//   					Name: jsii.String("name"),
//   					OutputSchema: &SchemaDefinitionProperty{
//   						Description: jsii.String("description"),
//   						Items: schemaDefinitionProperty_,
//   						Properties: map[string]interface{}{
//   							"propertiesKey": schemaDefinitionProperty_,
//   						},
//   						Required: &[]*string{
//   							jsii.String("required"),
//   						},
//   						Type: jsii.String("type"),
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
type CfnGatewayTargetPropsMixin_McpTargetConfigurationProperty struct {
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

