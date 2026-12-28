package awsbedrockagentcore

import (
	_init_ "github.com/aws/aws-cdk-go/awscdkcfnpropertymixins/v2/jsii"
	_jsii_ "github.com/aws/jsii-runtime-go/runtime"

	"github.com/aws/aws-cdk-go/awscdk/v2"
	"github.com/aws/aws-cdk-go/awscdkcfnpropertymixins/v2"
	"github.com/aws/aws-cdk-go/awscdkcfnpropertymixins/v2/awsbedrockagentcore/internal"
	"github.com/aws/constructs-go/constructs/v10"
)

// After creating a gateway, you can add targets, which define the tools that your gateway will host.
//
// For more information about adding gateway targets, see [Add targets to an existing gateway](https://docs.aws.amazon.com/bedrock-agentcore/latest/devguide/gateway-building-adding-targets.html) .
//
// See the *Properties* section below for descriptions of both the required and optional properties.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import "github.com/aws/aws-cdk-go/awscdkcfnpropertymixins"
//   import cdk "github.com/aws/aws-cdk-go/awscdk"
//
//   var mergeStrategy IMergeStrategy
//   var parameterValues interface{}
//   var schemaDefinitionProperty_ SchemaDefinitionProperty
//
//   cfnGatewayTargetPropsMixin := awscdkcfnpropertymixins.Aws_bedrockagentcore.NewCfnGatewayTargetPropsMixin(&CfnGatewayTargetMixinProps{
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
//   }, &CfnPropertyMixinOptions{
//   	Strategy: mergeStrategy,
//   })
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-bedrockagentcore-gatewaytarget.html
//
type CfnGatewayTargetPropsMixin interface {
	awscdk.Mixin
	constructs.IMixin
	Props() *CfnGatewayTargetMixinProps
	Strategy() awscdk.IMergeStrategy
	// Apply the mixin properties to the construct.
	ApplyTo(construct constructs.IConstruct)
	// Check if this mixin supports the given construct.
	Supports(construct constructs.IConstruct) *bool
}

// The jsii proxy struct for CfnGatewayTargetPropsMixin
type jsiiProxy_CfnGatewayTargetPropsMixin struct {
	internal.Type__awscdkMixin
	internal.Type__constructsIMixin
}

func (j *jsiiProxy_CfnGatewayTargetPropsMixin) Props() *CfnGatewayTargetMixinProps {
	var returns *CfnGatewayTargetMixinProps
	_jsii_.Get(
		j,
		"props",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_CfnGatewayTargetPropsMixin) Strategy() awscdk.IMergeStrategy {
	var returns awscdk.IMergeStrategy
	_jsii_.Get(
		j,
		"strategy",
		&returns,
	)
	return returns
}


// Create a mixin to apply properties to `AWS::BedrockAgentCore::GatewayTarget`.
func NewCfnGatewayTargetPropsMixin(props *CfnGatewayTargetMixinProps, options *awscdkcfnpropertymixins.CfnPropertyMixinOptions) CfnGatewayTargetPropsMixin {
	_init_.Initialize()

	if err := validateNewCfnGatewayTargetPropsMixinParameters(props, options); err != nil {
		panic(err)
	}
	j := jsiiProxy_CfnGatewayTargetPropsMixin{}

	_jsii_.Create(
		"@aws-cdk/cfn-property-mixins.aws_bedrockagentcore.CfnGatewayTargetPropsMixin",
		[]interface{}{props, options},
		&j,
	)

	return &j
}

// Create a mixin to apply properties to `AWS::BedrockAgentCore::GatewayTarget`.
func NewCfnGatewayTargetPropsMixin_Override(c CfnGatewayTargetPropsMixin, props *CfnGatewayTargetMixinProps, options *awscdkcfnpropertymixins.CfnPropertyMixinOptions) {
	_init_.Initialize()

	_jsii_.Create(
		"@aws-cdk/cfn-property-mixins.aws_bedrockagentcore.CfnGatewayTargetPropsMixin",
		[]interface{}{props, options},
		c,
	)
}

// Checks if `x` is a Mixin.
//
// Returns: true if `x` is an object created from a class which extends `Mixin`.
func CfnGatewayTargetPropsMixin_IsMixin(x interface{}) *bool {
	_init_.Initialize()

	if err := validateCfnGatewayTargetPropsMixin_IsMixinParameters(x); err != nil {
		panic(err)
	}
	var returns *bool

	_jsii_.StaticInvoke(
		"@aws-cdk/cfn-property-mixins.aws_bedrockagentcore.CfnGatewayTargetPropsMixin",
		"isMixin",
		[]interface{}{x},
		&returns,
	)

	return returns
}

func CfnGatewayTargetPropsMixin_CFN_PROPERTY_KEYS() *[]*string {
	_init_.Initialize()
	var returns *[]*string
	_jsii_.StaticGet(
		"@aws-cdk/cfn-property-mixins.aws_bedrockagentcore.CfnGatewayTargetPropsMixin",
		"CFN_PROPERTY_KEYS",
		&returns,
	)
	return returns
}

func (c *jsiiProxy_CfnGatewayTargetPropsMixin) ApplyTo(construct constructs.IConstruct) {
	if err := c.validateApplyToParameters(construct); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		c,
		"applyTo",
		[]interface{}{construct},
	)
}

func (c *jsiiProxy_CfnGatewayTargetPropsMixin) Supports(construct constructs.IConstruct) *bool {
	if err := c.validateSupportsParameters(construct); err != nil {
		panic(err)
	}
	var returns *bool

	_jsii_.Invoke(
		c,
		"supports",
		[]interface{}{construct},
		&returns,
	)

	return returns
}

