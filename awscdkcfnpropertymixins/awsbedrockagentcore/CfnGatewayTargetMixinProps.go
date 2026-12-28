package awsbedrockagentcore


// Properties for CfnGatewayTargetPropsMixin.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import "github.com/aws/aws-cdk-go/awscdkcfnpropertymixins"
//
//   var parameterValues interface{}
//   var schemaDefinitionProperty_ SchemaDefinitionProperty
//
//   cfnGatewayTargetMixinProps := &CfnGatewayTargetMixinProps{
//   	CertificateConfigurations: &[]interface{}{
//   		&CertificateConfigurationProperty{
//   			S3: &S3CertificateConfigurationProperty{
//   				BucketOwnerAccountId: jsii.String("bucketOwnerAccountId"),
//   				Uri: jsii.String("uri"),
//   			},
//   			SecretsManager: &SecretsManagerCertificateConfigurationProperty{
//   				SecretArn: jsii.String("secretArn"),
//   			},
//   		},
//   	},
//   	CredentialProviderConfigurations: &[]interface{}{
//   		&CredentialProviderConfigurationProperty{
//   			CredentialProvider: &CredentialProviderProperty{
//   				ApiKeyCredentialProvider: &ApiKeyCredentialProviderProperty{
//   					CredentialLocation: jsii.String("credentialLocation"),
//   					CredentialParameterName: jsii.String("credentialParameterName"),
//   					CredentialPrefix: jsii.String("credentialPrefix"),
//   					ProviderArn: jsii.String("providerArn"),
//   				},
//   				IamCredentialProvider: &IamCredentialProviderProperty{
//   					Region: jsii.String("region"),
//   					Service: jsii.String("service"),
//   				},
//   				OauthCredentialProvider: &OAuthCredentialProviderProperty{
//   					CustomParameters: map[string]*string{
//   						"customParametersKey": jsii.String("customParameters"),
//   					},
//   					DefaultReturnUrl: jsii.String("defaultReturnUrl"),
//   					GrantType: jsii.String("grantType"),
//   					ProviderArn: jsii.String("providerArn"),
//   					Scopes: &[]*string{
//   						jsii.String("scopes"),
//   					},
//   				},
//   				SvidCredentialProvider: &SvidCredentialProviderProperty{
//   					Audiences: &[]*string{
//   						jsii.String("audiences"),
//   					},
//   					SigningAlgorithm: jsii.String("signingAlgorithm"),
//   				},
//   			},
//   			CredentialProviderType: jsii.String("credentialProviderType"),
//   		},
//   	},
//   	Description: jsii.String("description"),
//   	GatewayIdentifier: jsii.String("gatewayIdentifier"),
//   	MetadataConfiguration: &MetadataConfigurationProperty{
//   		AllowedQueryParameters: &[]*string{
//   			jsii.String("allowedQueryParameters"),
//   		},
//   		AllowedRequestHeaders: &[]*string{
//   			jsii.String("allowedRequestHeaders"),
//   		},
//   		AllowedResponseHeaders: &[]*string{
//   			jsii.String("allowedResponseHeaders"),
//   		},
//   	},
//   	Name: jsii.String("name"),
//   	PrivateEndpoint: &PrivateEndpointProperty{
//   		ManagedVpcResource: &ManagedVpcResourceProperty{
//   			EndpointIpAddressType: jsii.String("endpointIpAddressType"),
//   			RoutingDomain: jsii.String("routingDomain"),
//   			SecurityGroupIds: &[]*string{
//   				jsii.String("securityGroupIds"),
//   			},
//   			SubnetIds: &[]*string{
//   				jsii.String("subnetIds"),
//   			},
//   			Tags: map[string]*string{
//   				"tagsKey": jsii.String("tags"),
//   			},
//   			VpcIdentifier: jsii.String("vpcIdentifier"),
//   		},
//   		SelfManagedLatticeResource: &SelfManagedLatticeResourceProperty{
//   			ResourceConfigurationIdentifier: jsii.String("resourceConfigurationIdentifier"),
//   		},
//   	},
//   	TargetConfiguration: &TargetConfigurationProperty{
//   		Http: &HttpTargetConfigurationProperty{
//   			AgentcoreRuntime: &RuntimeTargetConfigurationProperty{
//   				Arn: jsii.String("arn"),
//   				Qualifier: jsii.String("qualifier"),
//   				Schema: &HttpApiSchemaConfigurationProperty{
//   					Source: &ApiSchemaConfigurationProperty{
//   						InlinePayload: jsii.String("inlinePayload"),
//   						S3: &S3ConfigurationProperty{
//   							BucketOwnerAccountId: jsii.String("bucketOwnerAccountId"),
//   							Uri: jsii.String("uri"),
//   						},
//   					},
//   				},
//   			},
//   			Connector: &HttpConnectorTargetConfigurationProperty{
//   				Parameters: map[string]*string{
//   					"parametersKey": jsii.String("parameters"),
//   				},
//   				Source: &HttpConnectorSourceProperty{
//   					ConnectorId: jsii.String("connectorId"),
//   				},
//   			},
//   			Passthrough: &PassthroughTargetConfigurationProperty{
//   				Endpoint: jsii.String("endpoint"),
//   				ProtocolType: jsii.String("protocolType"),
//   				Schema: &HttpApiSchemaConfigurationProperty{
//   					Source: &ApiSchemaConfigurationProperty{
//   						InlinePayload: jsii.String("inlinePayload"),
//   						S3: &S3ConfigurationProperty{
//   							BucketOwnerAccountId: jsii.String("bucketOwnerAccountId"),
//   							Uri: jsii.String("uri"),
//   						},
//   					},
//   				},
//   				StickinessConfiguration: &StickinessConfigurationProperty{
//   					Identifier: jsii.String("identifier"),
//   					Timeout: jsii.Number(123),
//   				},
//   			},
//   		},
//   		Inference: &InferenceTargetConfigurationProperty{
//   			Connector: &InferenceConnectorTargetConfigurationProperty{
//   				Source: &InferenceConnectorSourceProperty{
//   					ConnectorId: jsii.String("connectorId"),
//   				},
//   			},
//   			Provider: &InferenceProviderTargetConfigurationProperty{
//   				Endpoint: jsii.String("endpoint"),
//   				ModelMapping: &ModelMappingProperty{
//   					ProviderPrefix: &ProviderPrefixProperty{
//   						Separator: jsii.String("separator"),
//   						Strip: jsii.Boolean(false),
//   					},
//   				},
//   				Operations: &[]interface{}{
//   					&InferenceOperationConfigurationProperty{
//   						Models: &[]interface{}{
//   							&ModelEntryProperty{
//   								Model: jsii.String("model"),
//   							},
//   						},
//   						Path: jsii.String("path"),
//   						ProviderPath: jsii.String("providerPath"),
//   					},
//   				},
//   			},
//   		},
//   		Mcp: &McpTargetConfigurationProperty{
//   			ApiGateway: &ApiGatewayTargetConfigurationProperty{
//   				ApiGatewayToolConfiguration: &ApiGatewayToolConfigurationProperty{
//   					ToolFilters: &[]interface{}{
//   						&ApiGatewayToolFilterProperty{
//   							FilterPath: jsii.String("filterPath"),
//   							Methods: &[]*string{
//   								jsii.String("methods"),
//   							},
//   						},
//   					},
//   					ToolOverrides: &[]interface{}{
//   						&ApiGatewayToolOverrideProperty{
//   							Description: jsii.String("description"),
//   							Method: jsii.String("method"),
//   							Name: jsii.String("name"),
//   							Path: jsii.String("path"),
//   						},
//   					},
//   				},
//   				RestApiId: jsii.String("restApiId"),
//   				Stage: jsii.String("stage"),
//   			},
//   			Connector: &ConnectorTargetConfigurationProperty{
//   				Configurations: &[]interface{}{
//   					&ConnectorConfigurationProperty{
//   						Description: jsii.String("description"),
//   						Name: jsii.String("name"),
//   						ParameterOverrides: &[]interface{}{
//   							&ConnectorParameterOverrideProperty{
//   								Description: jsii.String("description"),
//   								Path: jsii.String("path"),
//   								Visible: jsii.Boolean(false),
//   							},
//   						},
//   						ParameterValues: parameterValues,
//   					},
//   				},
//   				Enabled: &[]*string{
//   					jsii.String("enabled"),
//   				},
//   				Source: &ConnectorSourceProperty{
//   					ConnectorId: jsii.String("connectorId"),
//   				},
//   			},
//   			Lambda: &McpLambdaTargetConfigurationProperty{
//   				LambdaArn: jsii.String("lambdaArn"),
//   				ToolSchema: &ToolSchemaProperty{
//   					InlinePayload: &[]interface{}{
//   						&ToolDefinitionProperty{
//   							Description: jsii.String("description"),
//   							InputSchema: &SchemaDefinitionProperty{
//   								Description: jsii.String("description"),
//   								Items: schemaDefinitionProperty_,
//   								Properties: map[string]interface{}{
//   									"propertiesKey": schemaDefinitionProperty_,
//   								},
//   								Required: &[]*string{
//   									jsii.String("required"),
//   								},
//   								Type: jsii.String("type"),
//   							},
//   							Name: jsii.String("name"),
//   							OutputSchema: &SchemaDefinitionProperty{
//   								Description: jsii.String("description"),
//   								Items: schemaDefinitionProperty_,
//   								Properties: map[string]interface{}{
//   									"propertiesKey": schemaDefinitionProperty_,
//   								},
//   								Required: &[]*string{
//   									jsii.String("required"),
//   								},
//   								Type: jsii.String("type"),
//   							},
//   						},
//   					},
//   					S3: &S3ConfigurationProperty{
//   						BucketOwnerAccountId: jsii.String("bucketOwnerAccountId"),
//   						Uri: jsii.String("uri"),
//   					},
//   				},
//   			},
//   			McpServer: &McpServerTargetConfigurationProperty{
//   				Endpoint: jsii.String("endpoint"),
//   				ListingMode: jsii.String("listingMode"),
//   				McpToolSchema: &McpToolSchemaConfigurationProperty{
//   					InlinePayload: jsii.String("inlinePayload"),
//   					S3: &S3ConfigurationProperty{
//   						BucketOwnerAccountId: jsii.String("bucketOwnerAccountId"),
//   						Uri: jsii.String("uri"),
//   					},
//   				},
//   				ResourcePriority: jsii.Number(123),
//   			},
//   			OpenApiSchema: &ApiSchemaConfigurationProperty{
//   				InlinePayload: jsii.String("inlinePayload"),
//   				S3: &S3ConfigurationProperty{
//   					BucketOwnerAccountId: jsii.String("bucketOwnerAccountId"),
//   					Uri: jsii.String("uri"),
//   				},
//   			},
//   			SmithyModel: &ApiSchemaConfigurationProperty{
//   				InlinePayload: jsii.String("inlinePayload"),
//   				S3: &S3ConfigurationProperty{
//   					BucketOwnerAccountId: jsii.String("bucketOwnerAccountId"),
//   					Uri: jsii.String("uri"),
//   				},
//   			},
//   		},
//   	},
//   }
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-bedrockagentcore-gatewaytarget.html
//
type CfnGatewayTargetMixinProps struct {
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-bedrockagentcore-gatewaytarget.html#cfn-bedrockagentcore-gatewaytarget-certificateconfigurations
	//
	CertificateConfigurations interface{} `field:"optional" json:"certificateConfigurations" yaml:"certificateConfigurations"`
	// The OAuth credential provider configuration.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-bedrockagentcore-gatewaytarget.html#cfn-bedrockagentcore-gatewaytarget-credentialproviderconfigurations
	//
	CredentialProviderConfigurations interface{} `field:"optional" json:"credentialProviderConfigurations" yaml:"credentialProviderConfigurations"`
	// The description for the gateway target.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-bedrockagentcore-gatewaytarget.html#cfn-bedrockagentcore-gatewaytarget-description
	//
	Description *string `field:"optional" json:"description" yaml:"description"`
	// The gateway ID for the gateway target.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-bedrockagentcore-gatewaytarget.html#cfn-bedrockagentcore-gatewaytarget-gatewayidentifier
	//
	GatewayIdentifier *string `field:"optional" json:"gatewayIdentifier" yaml:"gatewayIdentifier"`
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-bedrockagentcore-gatewaytarget.html#cfn-bedrockagentcore-gatewaytarget-metadataconfiguration
	//
	MetadataConfiguration interface{} `field:"optional" json:"metadataConfiguration" yaml:"metadataConfiguration"`
	// The name for the gateway target.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-bedrockagentcore-gatewaytarget.html#cfn-bedrockagentcore-gatewaytarget-name
	//
	Name *string `field:"optional" json:"name" yaml:"name"`
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-bedrockagentcore-gatewaytarget.html#cfn-bedrockagentcore-gatewaytarget-privateendpoint
	//
	PrivateEndpoint interface{} `field:"optional" json:"privateEndpoint" yaml:"privateEndpoint"`
	// The target configuration for the Smithy model target.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-bedrockagentcore-gatewaytarget.html#cfn-bedrockagentcore-gatewaytarget-targetconfiguration
	//
	TargetConfiguration interface{} `field:"optional" json:"targetConfiguration" yaml:"targetConfiguration"`
}

