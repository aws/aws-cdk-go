package awsbedrockagentcore


// Properties for defining a `CfnGatewayTarget`.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import "github.com/aws/aws-cdk-go/awscdk"
//
//   var parameterValues interface{}
//   var schemaDefinitionProperty_ SchemaDefinitionProperty
//
//   cfnGatewayTargetProps := &CfnGatewayTargetProps{
//   	TargetConfiguration: &TargetConfigurationProperty{
//   		Http: &HttpTargetConfigurationProperty{
//   			AgentcoreRuntime: &RuntimeTargetConfigurationProperty{
//   				Arn: jsii.String("arn"),
//
//   				// the properties below are optional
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
//   				Source: &HttpConnectorSourceProperty{
//   					ConnectorId: jsii.String("connectorId"),
//   				},
//
//   				// the properties below are optional
//   				Parameters: map[string]*string{
//   					"parametersKey": jsii.String("parameters"),
//   				},
//   			},
//   			Passthrough: &PassthroughTargetConfigurationProperty{
//   				Endpoint: jsii.String("endpoint"),
//   				ProtocolType: jsii.String("protocolType"),
//
//   				// the properties below are optional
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
//
//   					// the properties below are optional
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
//
//   				// the properties below are optional
//   				ModelMapping: &ModelMappingProperty{
//   					ProviderPrefix: &ProviderPrefixProperty{
//   						Separator: jsii.String("separator"),
//   						Strip: jsii.Boolean(false),
//   					},
//   				},
//   				Operations: &[]interface{}{
//   					&InferenceOperationConfigurationProperty{
//   						Path: jsii.String("path"),
//
//   						// the properties below are optional
//   						Models: &[]interface{}{
//   							&ModelEntryProperty{
//   								Model: jsii.String("model"),
//   							},
//   						},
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
//
//   					// the properties below are optional
//   					ToolOverrides: &[]interface{}{
//   						&ApiGatewayToolOverrideProperty{
//   							Method: jsii.String("method"),
//   							Name: jsii.String("name"),
//   							Path: jsii.String("path"),
//
//   							// the properties below are optional
//   							Description: jsii.String("description"),
//   						},
//   					},
//   				},
//   				RestApiId: jsii.String("restApiId"),
//   				Stage: jsii.String("stage"),
//   			},
//   			Connector: &ConnectorTargetConfigurationProperty{
//   				Source: &ConnectorSourceProperty{
//   					ConnectorId: jsii.String("connectorId"),
//   				},
//
//   				// the properties below are optional
//   				Configurations: &[]interface{}{
//   					&ConnectorConfigurationProperty{
//   						Name: jsii.String("name"),
//
//   						// the properties below are optional
//   						Description: jsii.String("description"),
//   						ParameterOverrides: &[]interface{}{
//   							&ConnectorParameterOverrideProperty{
//   								Path: jsii.String("path"),
//
//   								// the properties below are optional
//   								Description: jsii.String("description"),
//   								Visible: jsii.Boolean(false),
//   							},
//   						},
//   						ParameterValues: parameterValues,
//   					},
//   				},
//   				Enabled: &[]*string{
//   					jsii.String("enabled"),
//   				},
//   			},
//   			Lambda: &McpLambdaTargetConfigurationProperty{
//   				LambdaArn: jsii.String("lambdaArn"),
//   				ToolSchema: &ToolSchemaProperty{
//   					InlinePayload: &[]interface{}{
//   						&ToolDefinitionProperty{
//   							Description: jsii.String("description"),
//   							InputSchema: &SchemaDefinitionProperty{
//   								Type: jsii.String("type"),
//
//   								// the properties below are optional
//   								Description: jsii.String("description"),
//   								Items: schemaDefinitionProperty_,
//   								Properties: map[string]interface{}{
//   									"propertiesKey": schemaDefinitionProperty_,
//   								},
//   								Required: &[]*string{
//   									jsii.String("required"),
//   								},
//   							},
//   							Name: jsii.String("name"),
//
//   							// the properties below are optional
//   							OutputSchema: &SchemaDefinitionProperty{
//   								Type: jsii.String("type"),
//
//   								// the properties below are optional
//   								Description: jsii.String("description"),
//   								Items: schemaDefinitionProperty_,
//   								Properties: map[string]interface{}{
//   									"propertiesKey": schemaDefinitionProperty_,
//   								},
//   								Required: &[]*string{
//   									jsii.String("required"),
//   								},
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
//
//   				// the properties below are optional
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
//
//   	// the properties below are optional
//   	CertificateConfigurations: &[]interface{}{
//   		&CertificateConfigurationProperty{
//   			S3: &S3CertificateConfigurationProperty{
//   				Uri: jsii.String("uri"),
//
//   				// the properties below are optional
//   				BucketOwnerAccountId: jsii.String("bucketOwnerAccountId"),
//   			},
//   			SecretsManager: &SecretsManagerCertificateConfigurationProperty{
//   				SecretArn: jsii.String("secretArn"),
//   			},
//   		},
//   	},
//   	CredentialProviderConfigurations: &[]interface{}{
//   		&CredentialProviderConfigurationProperty{
//   			CredentialProviderType: jsii.String("credentialProviderType"),
//
//   			// the properties below are optional
//   			CredentialProvider: &CredentialProviderProperty{
//   				ApiKeyCredentialProvider: &ApiKeyCredentialProviderProperty{
//   					ProviderArn: jsii.String("providerArn"),
//
//   					// the properties below are optional
//   					CredentialLocation: jsii.String("credentialLocation"),
//   					CredentialParameterName: jsii.String("credentialParameterName"),
//   					CredentialPrefix: jsii.String("credentialPrefix"),
//   				},
//   				IamCredentialProvider: &IamCredentialProviderProperty{
//   					Service: jsii.String("service"),
//
//   					// the properties below are optional
//   					Region: jsii.String("region"),
//   				},
//   				OauthCredentialProvider: &OAuthCredentialProviderProperty{
//   					ProviderArn: jsii.String("providerArn"),
//   					Scopes: &[]*string{
//   						jsii.String("scopes"),
//   					},
//
//   					// the properties below are optional
//   					CustomParameters: map[string]*string{
//   						"customParametersKey": jsii.String("customParameters"),
//   					},
//   					DefaultReturnUrl: jsii.String("defaultReturnUrl"),
//   					GrantType: jsii.String("grantType"),
//   				},
//   				SvidCredentialProvider: &SvidCredentialProviderProperty{
//   					Audiences: &[]*string{
//   						jsii.String("audiences"),
//   					},
//   					SigningAlgorithm: jsii.String("signingAlgorithm"),
//   				},
//   			},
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
//   			SubnetIds: &[]*string{
//   				jsii.String("subnetIds"),
//   			},
//   			VpcIdentifier: jsii.String("vpcIdentifier"),
//
//   			// the properties below are optional
//   			RoutingDomain: jsii.String("routingDomain"),
//   			SecurityGroupIds: &[]*string{
//   				jsii.String("securityGroupIds"),
//   			},
//   			Tags: map[string]*string{
//   				"tagsKey": jsii.String("tags"),
//   			},
//   		},
//   		SelfManagedLatticeResource: &SelfManagedLatticeResourceProperty{
//   			ResourceConfigurationIdentifier: jsii.String("resourceConfigurationIdentifier"),
//   		},
//   	},
//   }
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-bedrockagentcore-gatewaytarget.html
//
type CfnGatewayTargetProps struct {
	// The target configuration for the Smithy model target.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-bedrockagentcore-gatewaytarget.html#cfn-bedrockagentcore-gatewaytarget-targetconfiguration
	//
	TargetConfiguration interface{} `field:"required" json:"targetConfiguration" yaml:"targetConfiguration"`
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
}

