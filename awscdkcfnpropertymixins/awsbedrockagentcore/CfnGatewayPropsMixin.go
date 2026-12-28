package awsbedrockagentcore

import (
	_init_ "github.com/aws/aws-cdk-go/awscdkcfnpropertymixins/v2/jsii"
	_jsii_ "github.com/aws/jsii-runtime-go/runtime"

	"github.com/aws/aws-cdk-go/awscdk/v2"
	"github.com/aws/aws-cdk-go/awscdkcfnpropertymixins/v2"
	"github.com/aws/aws-cdk-go/awscdkcfnpropertymixins/v2/awsbedrockagentcore/internal"
	"github.com/aws/constructs-go/constructs/v10"
)

// Amazon Bedrock AgentCore Gateway provides a unified connectivity layer between agents and the tools and resources they need to interact with.
//
// For more information about creating a gateway, see [Set up an Amazon Bedrock AgentCore gateway](https://docs.aws.amazon.com/bedrock-agentcore/latest/devguide/gateway-building.html) .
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
//
//   cfnGatewayPropsMixin := awscdkcfnpropertymixins.Aws_bedrockagentcore.NewCfnGatewayPropsMixin(&CfnGatewayMixinProps{
//   	AuthorizerConfiguration: &AuthorizerConfigurationProperty{
//   		CustomJwtAuthorizer: &CustomJWTAuthorizerConfigurationProperty{
//   			AdvertisedScopeMapping: map[string]*string{
//   				"advertisedScopeMappingKey": jsii.String("advertisedScopeMapping"),
//   			},
//   			AllowedAudience: &[]*string{
//   				jsii.String("allowedAudience"),
//   			},
//   			AllowedClients: &[]*string{
//   				jsii.String("allowedClients"),
//   			},
//   			AllowedScopes: &[]*string{
//   				jsii.String("allowedScopes"),
//   			},
//   			CertificateConfigurations: &[]interface{}{
//   				&CertificateConfigurationProperty{
//   					S3: &S3CertificateConfigurationProperty{
//   						BucketOwnerAccountId: jsii.String("bucketOwnerAccountId"),
//   						Uri: jsii.String("uri"),
//   					},
//   					SecretsManager: &SecretsManagerCertificateConfigurationProperty{
//   						SecretArn: jsii.String("secretArn"),
//   					},
//   				},
//   			},
//   			CustomClaims: &[]interface{}{
//   				&CustomClaimValidationTypeProperty{
//   					AuthorizingClaimMatchValue: &AuthorizingClaimMatchValueTypeProperty{
//   						ClaimMatchOperator: jsii.String("claimMatchOperator"),
//   						ClaimMatchValue: &ClaimMatchValueTypeProperty{
//   							MatchValueString: jsii.String("matchValueString"),
//   							MatchValueStringList: &[]*string{
//   								jsii.String("matchValueStringList"),
//   							},
//   						},
//   					},
//   					InboundTokenClaimName: jsii.String("inboundTokenClaimName"),
//   					InboundTokenClaimValueType: jsii.String("inboundTokenClaimValueType"),
//   				},
//   			},
//   			DiscoveryUrl: jsii.String("discoveryUrl"),
//   			PrivateEndpoint: &PrivateEndpointProperty{
//   				ManagedVpcResource: &ManagedVpcResourceProperty{
//   					EndpointIpAddressType: jsii.String("endpointIpAddressType"),
//   					RoutingDomain: jsii.String("routingDomain"),
//   					SecurityGroupIds: &[]*string{
//   						jsii.String("securityGroupIds"),
//   					},
//   					SubnetIds: &[]*string{
//   						jsii.String("subnetIds"),
//   					},
//   					Tags: map[string]*string{
//   						"tagsKey": jsii.String("tags"),
//   					},
//   					VpcIdentifier: jsii.String("vpcIdentifier"),
//   				},
//   				SelfManagedLatticeResource: &SelfManagedLatticeResourceProperty{
//   					ResourceConfigurationIdentifier: jsii.String("resourceConfigurationIdentifier"),
//   				},
//   			},
//   		},
//   	},
//   	AuthorizerType: jsii.String("authorizerType"),
//   	Description: jsii.String("description"),
//   	DomainOverride: &DomainOverrideProperty{
//   		AlternateDomains: &[]*string{
//   			jsii.String("alternateDomains"),
//   		},
//   		DefaultDomain: jsii.String("defaultDomain"),
//   	},
//   	ExceptionLevel: jsii.String("exceptionLevel"),
//   	InterceptorConfigurations: &[]interface{}{
//   		&GatewayInterceptorConfigurationProperty{
//   			InputConfiguration: &InterceptorInputConfigurationProperty{
//   				PassRequestHeaders: jsii.Boolean(false),
//   				PayloadFilter: &InterceptorPayloadFilterProperty{
//   					Exclude: &[]interface{}{
//   						&InterceptorPayloadExclusionSelectorProperty{
//   							Field: jsii.String("field"),
//   						},
//   					},
//   				},
//   			},
//   			InterceptionPoints: &[]*string{
//   				jsii.String("interceptionPoints"),
//   			},
//   			Interceptor: &InterceptorConfigurationProperty{
//   				Lambda: &LambdaInterceptorConfigurationProperty{
//   					Arn: jsii.String("arn"),
//   				},
//   			},
//   			ResponseInterceptionMode: jsii.String("responseInterceptionMode"),
//   			ResponseStreamingConfiguration: &ResponseStreamingConfigurationProperty{
//   				MaxEventsPerInvocation: jsii.Number(123),
//   			},
//   		},
//   	},
//   	KmsKeyArn: jsii.String("kmsKeyArn"),
//   	Name: jsii.String("name"),
//   	PolicyEngineConfiguration: &GatewayPolicyEngineConfigurationProperty{
//   		Arn: jsii.String("arn"),
//   		Mode: jsii.String("mode"),
//   	},
//   	ProtocolConfiguration: &GatewayProtocolConfigurationProperty{
//   		Mcp: &MCPGatewayConfigurationProperty{
//   			DisableMcpListToolsPagination: jsii.Boolean(false),
//   			Instructions: jsii.String("instructions"),
//   			SearchType: jsii.String("searchType"),
//   			SessionConfiguration: &SessionConfigurationProperty{
//   				SessionTimeoutInSeconds: jsii.Number(123),
//   			},
//   			StreamingConfiguration: &StreamingConfigurationProperty{
//   				EnableResponseStreaming: jsii.Boolean(false),
//   			},
//   			SupportedVersions: &[]*string{
//   				jsii.String("supportedVersions"),
//   			},
//   		},
//   	},
//   	ProtocolType: jsii.String("protocolType"),
//   	RoleArn: jsii.String("roleArn"),
//   	Tags: map[string]*string{
//   		"tagsKey": jsii.String("tags"),
//   	},
//   	WafConfiguration: &WafConfigurationProperty{
//   		FailureMode: jsii.String("failureMode"),
//   	},
//   	WorkloadIdentityTemplateArn: jsii.String("workloadIdentityTemplateArn"),
//   }, &CfnPropertyMixinOptions{
//   	Strategy: mergeStrategy,
//   })
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-bedrockagentcore-gateway.html
//
type CfnGatewayPropsMixin interface {
	awscdk.Mixin
	constructs.IMixin
	Props() *CfnGatewayMixinProps
	Strategy() awscdk.IMergeStrategy
	// Apply the mixin properties to the construct.
	ApplyTo(construct constructs.IConstruct)
	// Check if this mixin supports the given construct.
	Supports(construct constructs.IConstruct) *bool
}

// The jsii proxy struct for CfnGatewayPropsMixin
type jsiiProxy_CfnGatewayPropsMixin struct {
	internal.Type__awscdkMixin
	internal.Type__constructsIMixin
}

func (j *jsiiProxy_CfnGatewayPropsMixin) Props() *CfnGatewayMixinProps {
	var returns *CfnGatewayMixinProps
	_jsii_.Get(
		j,
		"props",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_CfnGatewayPropsMixin) Strategy() awscdk.IMergeStrategy {
	var returns awscdk.IMergeStrategy
	_jsii_.Get(
		j,
		"strategy",
		&returns,
	)
	return returns
}


// Create a mixin to apply properties to `AWS::BedrockAgentCore::Gateway`.
func NewCfnGatewayPropsMixin(props *CfnGatewayMixinProps, options *awscdkcfnpropertymixins.CfnPropertyMixinOptions) CfnGatewayPropsMixin {
	_init_.Initialize()

	if err := validateNewCfnGatewayPropsMixinParameters(props, options); err != nil {
		panic(err)
	}
	j := jsiiProxy_CfnGatewayPropsMixin{}

	_jsii_.Create(
		"@aws-cdk/cfn-property-mixins.aws_bedrockagentcore.CfnGatewayPropsMixin",
		[]interface{}{props, options},
		&j,
	)

	return &j
}

// Create a mixin to apply properties to `AWS::BedrockAgentCore::Gateway`.
func NewCfnGatewayPropsMixin_Override(c CfnGatewayPropsMixin, props *CfnGatewayMixinProps, options *awscdkcfnpropertymixins.CfnPropertyMixinOptions) {
	_init_.Initialize()

	_jsii_.Create(
		"@aws-cdk/cfn-property-mixins.aws_bedrockagentcore.CfnGatewayPropsMixin",
		[]interface{}{props, options},
		c,
	)
}

// Checks if `x` is a Mixin.
//
// Returns: true if `x` is an object created from a class which extends `Mixin`.
func CfnGatewayPropsMixin_IsMixin(x interface{}) *bool {
	_init_.Initialize()

	if err := validateCfnGatewayPropsMixin_IsMixinParameters(x); err != nil {
		panic(err)
	}
	var returns *bool

	_jsii_.StaticInvoke(
		"@aws-cdk/cfn-property-mixins.aws_bedrockagentcore.CfnGatewayPropsMixin",
		"isMixin",
		[]interface{}{x},
		&returns,
	)

	return returns
}

func CfnGatewayPropsMixin_CFN_PROPERTY_KEYS() *[]*string {
	_init_.Initialize()
	var returns *[]*string
	_jsii_.StaticGet(
		"@aws-cdk/cfn-property-mixins.aws_bedrockagentcore.CfnGatewayPropsMixin",
		"CFN_PROPERTY_KEYS",
		&returns,
	)
	return returns
}

func (c *jsiiProxy_CfnGatewayPropsMixin) ApplyTo(construct constructs.IConstruct) {
	if err := c.validateApplyToParameters(construct); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		c,
		"applyTo",
		[]interface{}{construct},
	)
}

func (c *jsiiProxy_CfnGatewayPropsMixin) Supports(construct constructs.IConstruct) *bool {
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

