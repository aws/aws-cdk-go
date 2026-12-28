package awsbedrockagentcore

import (
	_init_ "github.com/aws/aws-cdk-go/awscdkcfnpropertymixins/v2/jsii"
	_jsii_ "github.com/aws/jsii-runtime-go/runtime"

	"github.com/aws/aws-cdk-go/awscdk/v2"
	"github.com/aws/aws-cdk-go/awscdkcfnpropertymixins/v2"
	"github.com/aws/aws-cdk-go/awscdkcfnpropertymixins/v2/awsbedrockagentcore/internal"
	"github.com/aws/constructs-go/constructs/v10"
)

// Contains information about an agent runtime. An agent runtime is the execution environment for a Amazon Bedrock Agent.
//
// AgentCore Runtime is a secure, serverless runtime purpose-built for deploying and scaling dynamic AI agents and tools using any open-source framework including LangGraph, CrewAI, and Strands Agents, any protocol, and any model.
//
// For more information about using agent runtime in Amazon Bedrock AgentCore, see [Host agent or tools with Amazon Bedrock AgentCore Runtime](https://docs.aws.amazon.com/bedrock-agentcore/latest/devguide/agents-tools-runtime.html) .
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
//   cfnRuntimePropsMixin := awscdkcfnpropertymixins.Aws_bedrockagentcore.NewCfnRuntimePropsMixin(&CfnRuntimeMixinProps{
//   	AgentRuntimeArtifact: &AgentRuntimeArtifactProperty{
//   		CodeConfiguration: &CodeConfigurationProperty{
//   			Code: &CodeProperty{
//   				S3: &S3LocationProperty{
//   					Bucket: jsii.String("bucket"),
//   					Prefix: jsii.String("prefix"),
//   					VersionId: jsii.String("versionId"),
//   				},
//   			},
//   			EntryPoint: &[]*string{
//   				jsii.String("entryPoint"),
//   			},
//   			Runtime: jsii.String("runtime"),
//   		},
//   		ContainerConfiguration: &ContainerConfigurationProperty{
//   			ContainerUri: jsii.String("containerUri"),
//   		},
//   	},
//   	AgentRuntimeName: jsii.String("agentRuntimeName"),
//   	AuthorizerConfiguration: &AuthorizerConfigurationProperty{
//   		CustomJwtAuthorizer: &CustomJWTAuthorizerConfigurationProperty{
//   			AllowedAudience: &[]*string{
//   				jsii.String("allowedAudience"),
//   			},
//   			AllowedClients: &[]*string{
//   				jsii.String("allowedClients"),
//   			},
//   			AllowedScopes: &[]*string{
//   				jsii.String("allowedScopes"),
//   			},
//   			AllowedWorkloadConfiguration: &AllowedWorkloadConfigurationProperty{
//   				HostingEnvironments: &[]interface{}{
//   					&HostingEnvironmentProperty{
//   						Arn: jsii.String("arn"),
//   					},
//   				},
//   				WorkloadIdentities: &[]*string{
//   					jsii.String("workloadIdentities"),
//   				},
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
//   			PrivateEndpointOverrides: &[]interface{}{
//   				&PrivateEndpointOverrideProperty{
//   					Domain: jsii.String("domain"),
//   					PrivateEndpoint: &PrivateEndpointProperty{
//   						ManagedVpcResource: &ManagedVpcResourceProperty{
//   							EndpointIpAddressType: jsii.String("endpointIpAddressType"),
//   							RoutingDomain: jsii.String("routingDomain"),
//   							SecurityGroupIds: &[]*string{
//   								jsii.String("securityGroupIds"),
//   							},
//   							SubnetIds: &[]*string{
//   								jsii.String("subnetIds"),
//   							},
//   							Tags: map[string]*string{
//   								"tagsKey": jsii.String("tags"),
//   							},
//   							VpcIdentifier: jsii.String("vpcIdentifier"),
//   						},
//   						SelfManagedLatticeResource: &SelfManagedLatticeResourceProperty{
//   							ResourceConfigurationIdentifier: jsii.String("resourceConfigurationIdentifier"),
//   						},
//   					},
//   				},
//   			},
//   		},
//   	},
//   	CapacityProviderConfiguration: &CapacityProviderConfigurationProperty{
//   		CapacityProviderArn: jsii.String("capacityProviderArn"),
//   		OperatingSystemConfiguration: &OperatingSystemConfigurationProperty{
//   			Linux: &LinuxOperatingSystemConfigurationProperty{
//   				PrivilegeMode: jsii.String("privilegeMode"),
//   			},
//   		},
//   	},
//   	CpuConfigurations: &[]interface{}{
//   		&CpuConfigurationProperty{
//   			Architecture: jsii.String("architecture"),
//   		},
//   	},
//   	Description: jsii.String("description"),
//   	EnvironmentVariables: map[string]*string{
//   		"environmentVariablesKey": jsii.String("environmentVariables"),
//   	},
//   	FilesystemConfigurations: &[]interface{}{
//   		&FilesystemConfigurationProperty{
//   			CapacityProviderVolume: &CapacityProviderVolumeConfigurationProperty{
//   				MountPath: jsii.String("mountPath"),
//   				VolumeName: jsii.String("volumeName"),
//   			},
//   			EfsAccessPoint: &EfsAccessPointConfigurationProperty{
//   				AccessPointArn: jsii.String("accessPointArn"),
//   				MountPath: jsii.String("mountPath"),
//   			},
//   			S3BucketMount: &S3BucketMountConfigurationProperty{
//   				Bucket: jsii.String("bucket"),
//   				MountPath: jsii.String("mountPath"),
//   				Prefix: jsii.String("prefix"),
//   				S3BucketOwner: jsii.String("s3BucketOwner"),
//   				S3BucketRegion: jsii.String("s3BucketRegion"),
//   			},
//   			S3FilesAccessPoint: &S3FilesAccessPointConfigurationProperty{
//   				AccessPointArn: jsii.String("accessPointArn"),
//   				MountPath: jsii.String("mountPath"),
//   			},
//   			SessionStorage: &SessionStorageConfigurationProperty{
//   				MountPath: jsii.String("mountPath"),
//   			},
//   		},
//   	},
//   	HooksConfiguration: &RuntimeHooksConfigurationProperty{
//   		BuildProperty: &BuildLifecycleHooksProperty{
//   			Warmup: &LifecycleHookProperty{
//   				Action: &LifecycleHookActionProperty{
//   					HttpPost: &HttpPostLifecycleHookActionProperty{
//   						Path: jsii.String("path"),
//   						Port: jsii.Number(123),
//   					},
//   				},
//   			},
//   		},
//   	},
//   	LifecycleConfiguration: &LifecycleConfigurationProperty{
//   		IdleRuntimeSessionTimeout: jsii.Number(123),
//   		MaxLifetime: jsii.Number(123),
//   	},
//   	NetworkConfiguration: &NetworkConfigurationProperty{
//   		NetworkMode: jsii.String("networkMode"),
//   		NetworkModeConfig: &VpcConfigProperty{
//   			SecurityGroups: &[]*string{
//   				jsii.String("securityGroups"),
//   			},
//   			Subnets: &[]*string{
//   				jsii.String("subnets"),
//   			},
//   		},
//   	},
//   	PlatformVersion: jsii.String("platformVersion"),
//   	ProtocolConfiguration: jsii.String("protocolConfiguration"),
//   	RequestHeaderConfiguration: &RequestHeaderConfigurationProperty{
//   		RequestHeaderAllowlist: &[]*string{
//   			jsii.String("requestHeaderAllowlist"),
//   		},
//   	},
//   	ResourceConfigurations: &[]interface{}{
//   		&ResourceConfigurationProperty{
//   			MinimumMemoryInMiB: jsii.Number(123),
//   		},
//   	},
//   	RoleArn: jsii.String("roleArn"),
//   	Tags: map[string]*string{
//   		"tagsKey": jsii.String("tags"),
//   	},
//   	WorkloadIdentityTemplateArn: jsii.String("workloadIdentityTemplateArn"),
//   }, &CfnPropertyMixinOptions{
//   	Strategy: mergeStrategy,
//   })
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-bedrockagentcore-runtime.html
//
type CfnRuntimePropsMixin interface {
	awscdk.Mixin
	constructs.IMixin
	Props() *CfnRuntimeMixinProps
	Strategy() awscdk.IMergeStrategy
	// Apply the mixin properties to the construct.
	ApplyTo(construct constructs.IConstruct)
	// Check if this mixin supports the given construct.
	Supports(construct constructs.IConstruct) *bool
}

// The jsii proxy struct for CfnRuntimePropsMixin
type jsiiProxy_CfnRuntimePropsMixin struct {
	internal.Type__awscdkMixin
	internal.Type__constructsIMixin
}

func (j *jsiiProxy_CfnRuntimePropsMixin) Props() *CfnRuntimeMixinProps {
	var returns *CfnRuntimeMixinProps
	_jsii_.Get(
		j,
		"props",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_CfnRuntimePropsMixin) Strategy() awscdk.IMergeStrategy {
	var returns awscdk.IMergeStrategy
	_jsii_.Get(
		j,
		"strategy",
		&returns,
	)
	return returns
}


// Create a mixin to apply properties to `AWS::BedrockAgentCore::Runtime`.
func NewCfnRuntimePropsMixin(props *CfnRuntimeMixinProps, options *awscdkcfnpropertymixins.CfnPropertyMixinOptions) CfnRuntimePropsMixin {
	_init_.Initialize()

	if err := validateNewCfnRuntimePropsMixinParameters(props, options); err != nil {
		panic(err)
	}
	j := jsiiProxy_CfnRuntimePropsMixin{}

	_jsii_.Create(
		"@aws-cdk/cfn-property-mixins.aws_bedrockagentcore.CfnRuntimePropsMixin",
		[]interface{}{props, options},
		&j,
	)

	return &j
}

// Create a mixin to apply properties to `AWS::BedrockAgentCore::Runtime`.
func NewCfnRuntimePropsMixin_Override(c CfnRuntimePropsMixin, props *CfnRuntimeMixinProps, options *awscdkcfnpropertymixins.CfnPropertyMixinOptions) {
	_init_.Initialize()

	_jsii_.Create(
		"@aws-cdk/cfn-property-mixins.aws_bedrockagentcore.CfnRuntimePropsMixin",
		[]interface{}{props, options},
		c,
	)
}

// Checks if `x` is a Mixin.
//
// Returns: true if `x` is an object created from a class which extends `Mixin`.
func CfnRuntimePropsMixin_IsMixin(x interface{}) *bool {
	_init_.Initialize()

	if err := validateCfnRuntimePropsMixin_IsMixinParameters(x); err != nil {
		panic(err)
	}
	var returns *bool

	_jsii_.StaticInvoke(
		"@aws-cdk/cfn-property-mixins.aws_bedrockagentcore.CfnRuntimePropsMixin",
		"isMixin",
		[]interface{}{x},
		&returns,
	)

	return returns
}

func CfnRuntimePropsMixin_CFN_PROPERTY_KEYS() *[]*string {
	_init_.Initialize()
	var returns *[]*string
	_jsii_.StaticGet(
		"@aws-cdk/cfn-property-mixins.aws_bedrockagentcore.CfnRuntimePropsMixin",
		"CFN_PROPERTY_KEYS",
		&returns,
	)
	return returns
}

func (c *jsiiProxy_CfnRuntimePropsMixin) ApplyTo(construct constructs.IConstruct) {
	if err := c.validateApplyToParameters(construct); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		c,
		"applyTo",
		[]interface{}{construct},
	)
}

func (c *jsiiProxy_CfnRuntimePropsMixin) Supports(construct constructs.IConstruct) *bool {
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

