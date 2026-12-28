package awsbedrockagentcore

import (
	_init_ "github.com/aws/aws-cdk-go/awscdk/v2/jsii"
	_jsii_ "github.com/aws/jsii-runtime-go/runtime"

	"github.com/aws/aws-cdk-go/awscdk/v2"
	"github.com/aws/aws-cdk-go/awscdk/v2/awsbedrockagentcore/internal"
	"github.com/aws/aws-cdk-go/awscdk/v2/interfaces"
	"github.com/aws/aws-cdk-go/awscdk/v2/interfaces/interfacesawsbedrockagentcore"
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
//   import "github.com/aws/aws-cdk-go/awscdk"
//
//   cfnRuntime := awscdk.Aws_bedrockagentcore.NewCfnRuntime(this, jsii.String("MyCfnRuntime"), &CfnRuntimeProps{
//   	AgentRuntimeArtifact: &AgentRuntimeArtifactProperty{
//   		CodeConfiguration: &CodeConfigurationProperty{
//   			Code: &CodeProperty{
//   				S3: &S3LocationProperty{
//   					Bucket: jsii.String("bucket"),
//   					Prefix: jsii.String("prefix"),
//
//   					// the properties below are optional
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
//   	RoleArn: jsii.String("roleArn"),
//
//   	// the properties below are optional
//   	AuthorizerConfiguration: &AuthorizerConfigurationProperty{
//   		CustomJwtAuthorizer: &CustomJWTAuthorizerConfigurationProperty{
//   			DiscoveryUrl: jsii.String("discoveryUrl"),
//
//   			// the properties below are optional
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
//   						Uri: jsii.String("uri"),
//
//   						// the properties below are optional
//   						BucketOwnerAccountId: jsii.String("bucketOwnerAccountId"),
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
//   			PrivateEndpoint: &PrivateEndpointProperty{
//   				ManagedVpcResource: &ManagedVpcResourceProperty{
//   					EndpointIpAddressType: jsii.String("endpointIpAddressType"),
//   					SubnetIds: &[]*string{
//   						jsii.String("subnetIds"),
//   					},
//   					VpcIdentifier: jsii.String("vpcIdentifier"),
//
//   					// the properties below are optional
//   					RoutingDomain: jsii.String("routingDomain"),
//   					SecurityGroupIds: &[]*string{
//   						jsii.String("securityGroupIds"),
//   					},
//   					Tags: map[string]*string{
//   						"tagsKey": jsii.String("tags"),
//   					},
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
//   							SubnetIds: &[]*string{
//   								jsii.String("subnetIds"),
//   							},
//   							VpcIdentifier: jsii.String("vpcIdentifier"),
//
//   							// the properties below are optional
//   							RoutingDomain: jsii.String("routingDomain"),
//   							SecurityGroupIds: &[]*string{
//   								jsii.String("securityGroupIds"),
//   							},
//   							Tags: map[string]*string{
//   								"tagsKey": jsii.String("tags"),
//   							},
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
//
//   		// the properties below are optional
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
//
//   				// the properties below are optional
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
//
//   						// the properties below are optional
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
//
//   		// the properties below are optional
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
//   	Tags: map[string]*string{
//   		"tagsKey": jsii.String("tags"),
//   	},
//   	WorkloadIdentityTemplateArn: jsii.String("workloadIdentityTemplateArn"),
//   })
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-bedrockagentcore-runtime.html
//
type CfnRuntime interface {
	awscdk.CfnResource
	awscdk.IInspectable
	interfacesawsbedrockagentcore.IRuntimeRef
	awscdk.ITaggableV2
	// The artifact of the agent.
	AgentRuntimeArtifact() interface{}
	SetAgentRuntimeArtifact(val interface{})
	// The name of the AgentCore Runtime endpoint.
	AgentRuntimeName() *string
	SetAgentRuntimeName(val *string)
	// The agent runtime ARN.
	AttrAgentRuntimeArn() *string
	// The ID for the agent runtime.
	AttrAgentRuntimeId() *string
	// The version for the agent runtime.
	AttrAgentRuntimeVersion() *string
	// The time at which the runtime was created.
	AttrCreatedAt() *string
	// The reason for failure if the agent is in a failed state.
	AttrFailureReason() *string
	// The time at which the runtime was last updated.
	AttrLastUpdatedAt() *string
	// The status for the agent runtime.
	AttrStatus() *string
	// Configuration for workload identity.
	AttrWorkloadIdentityDetails() awscdk.IResolvable
	// Represents inbound authorization configuration options used to authenticate incoming requests.
	AuthorizerConfiguration() interface{}
	SetAuthorizerConfiguration(val interface{})
	// Configuration for a capacity provider.
	CapacityProviderConfiguration() interface{}
	SetCapacityProviderConfiguration(val interface{})
	// Tag Manager which manages the tags for this resource.
	CdkTagManager() awscdk.TagManager
	// Options for this resource, such as condition, update policy etc.
	CfnOptions() awscdk.ICfnResourceOptions
	CfnProperties() *map[string]interface{}
	CfnPropertyNames() *map[string]*string
	// AWS resource type.
	CfnResourceType() *string
	// List of CPU configurations for the agent runtime.
	CpuConfigurations() interface{}
	SetCpuConfigurations(val interface{})
	// Returns: the stack trace of the point where this Resource was created from, sourced
	// from the +metadata+ entry typed +aws:cdk:logicalId+, and with the bottom-most
	// node +internal+ entries filtered.
	CreationStack() *[]*string
	// The agent runtime description.
	Description() *string
	SetDescription(val *string)
	Env() *interfaces.ResourceEnvironment
	// The environment variables for the agent.
	EnvironmentVariables() interface{}
	SetEnvironmentVariables(val interface{})
	// List of filesystem configurations.
	FilesystemConfigurations() interface{}
	SetFilesystemConfigurations(val interface{})
	// Lifecycle hooks that the platform runs at fixed points in the runtime's lifecycle.
	HooksConfiguration() interface{}
	SetHooksConfiguration(val interface{})
	// Configuration for managing the lifecycle of runtime sessions and resources.
	LifecycleConfiguration() interface{}
	SetLifecycleConfiguration(val interface{})
	// The logical ID for this CloudFormation stack element.
	//
	// The logical ID of the element
	// is calculated from the path of the resource node in the construct tree.
	//
	// To override this value, use `overrideLogicalId(newLogicalId)`.
	//
	// Returns: the logical ID as a stringified token. This value will only get
	// resolved during synthesis.
	LogicalId() *string
	// The network configuration.
	NetworkConfiguration() interface{}
	SetNetworkConfiguration(val interface{})
	// The tree node.
	Node() constructs.Node
	PlatformVersion() *string
	SetPlatformVersion(val *string)
	// The protocol configuration for an agent runtime.
	ProtocolConfiguration() *string
	SetProtocolConfiguration(val *string)
	// Return a string that will be resolved to a CloudFormation `{ Ref }` for this element.
	//
	// If, by any chance, the intrinsic reference of a resource is not a string, you could
	// coerce it to an IResolvable through `Lazy.any({ produce: resource.ref })`.
	Ref() *string
	// Configuration for HTTP request headers.
	RequestHeaderConfiguration() interface{}
	SetRequestHeaderConfiguration(val interface{})
	// List of resource configurations for an agent runtime.
	ResourceConfigurations() interface{}
	SetResourceConfigurations(val interface{})
	// The Amazon Resource Name (ARN) for for the role.
	RoleArn() *string
	SetRoleArn(val *string)
	// A reference to a Runtime resource.
	RuntimeRef() *interfacesawsbedrockagentcore.RuntimeReference
	// The stack in which this element is defined.
	//
	// CfnElements must be defined within a stack scope (directly or indirectly).
	Stack() awscdk.Stack
	// The tags for the agent.
	Tags() *map[string]*string
	SetTags(val *map[string]*string)
	// Deprecated.
	// Deprecated: use `updatedProperties`
	//
	// Return properties modified after initiation
	//
	// Resources that expose mutable properties should override this function to
	// collect and return the properties object for this resource.
	UpdatedProperites() *map[string]interface{}
	// Return properties modified after initiation.
	//
	// Resources that expose mutable properties should override this function to
	// collect and return the properties object for this resource.
	UpdatedProperties() *map[string]interface{}
	// ARN of the IAM workload identity template that the runtime's workload identity is issued from.
	WorkloadIdentityTemplateArn() *string
	SetWorkloadIdentityTemplateArn(val *string)
	// Syntactic sugar for `addOverride(path, undefined)`.
	AddDeletionOverride(path *string)
	// Indicates that this resource depends on another resource and cannot be provisioned unless the other resource has been successfully provisioned.
	//
	// This method has been renamed to `addResourceDependency` to more clearly
	// set it apart from `construct.node.addDependency`. See the documentation
	// of that function for more details.
	// Deprecated: Use `addResourceDependency` instead.
	AddDependency(target awscdk.CfnResource)
	// Indicates that this resource depends on another resource and cannot be provisioned unless the other resource has been successfully provisioned.
	//
	// This can be used for resources across stacks (or nested stack) boundaries
	// and the dependency will automatically be transferred to the relevant scope.
	//
	// This method has been renamed to `addResourceDependency`, which makes it
	// more clear that this method operates at a different level from the
	// construct-level `construct.node.addDependency()` mechanism.
	// Deprecated: Use `addResourceDependency` instead.
	AddDependsOn(target awscdk.CfnResource)
	// Add a value to the CloudFormation Resource Metadata.
	// See: https://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/metadata-section-structure.html
	//
	// Note that this is a different set of metadata from CDK node metadata; this
	// metadata ends up in the stack template under the resource, whereas CDK
	// node metadata ends up in the Cloud Assembly.
	//
	AddMetadata(key *string, value interface{})
	// Adds an override to the synthesized CloudFormation resource.
	//
	// To add a
	// property override, either use `addPropertyOverride` or prefix `path` with
	// "Properties." (i.e. `Properties.TopicName`).
	//
	// If the override is nested, separate each nested level using a dot (.) in the path parameter.
	// If there is an array as part of the nesting, specify the index in the path.
	//
	// To include a literal `.` in the property name, prefix with a `\`. In most
	// programming languages you will need to write this as `"\\."` because the
	// `\` itself will need to be escaped.
	//
	// For example,
	// ```typescript
	// cfnResource.addOverride('Properties.GlobalSecondaryIndexes.0.Projection.NonKeyAttributes', ['myattribute']);
	// cfnResource.addOverride('Properties.GlobalSecondaryIndexes.1.ProjectionType', 'INCLUDE');
	// ```
	// would add the overrides
	// ```json
	// "Properties": {
	//   "GlobalSecondaryIndexes": [
	//     {
	//       "Projection": {
	//         "NonKeyAttributes": [ "myattribute" ]
	//         ...
	//       }
	//       ...
	//     },
	//     {
	//       "ProjectionType": "INCLUDE"
	//       ...
	//     },
	//   ]
	//   ...
	// }
	// ```
	//
	// The `value` argument to `addOverride` will not be processed or translated
	// in any way. Pass raw JSON values in here with the correct capitalization
	// for CloudFormation. If you pass CDK classes or structs, they will be
	// rendered with lowercased key names, and CloudFormation will reject the
	// template.
	AddOverride(path *string, value interface{})
	// Adds an override that deletes the value of a property from the resource definition.
	AddPropertyDeletionOverride(propertyPath *string)
	// Adds an override to a resource property.
	//
	// Syntactic sugar for `addOverride("Properties.<...>", value)`.
	AddPropertyOverride(propertyPath *string, value interface{})
	// Indicates that this resource depends on another resource and cannot be provisioned unless the other resource has been successfully provisioned.
	//
	// This can be used for resources across stacks (or nested stack) boundaries
	// and the dependency will automatically be transferred to the relevant scope.
	//
	// This method only adds dependencies between L1 resources. If you are
	// looking for a generic construct-to-construct dependency mechanism that works
	// for all constructs including L2s, use `construct.node.addDependency` instead.
	AddResourceDependency(target awscdk.CfnResource, reason *string)
	// Sets the cross-stack reference strength for this resource.
	//
	// When set, any cross-stack reference to this resource will use the specified
	// strength instead of the global default from the consuming stack's context.
	ApplyCrossStackReferenceStrength(strength awscdk.ReferenceStrength)
	// Sets the deletion policy of the resource based on the removal policy specified.
	//
	// The Removal Policy controls what happens to this resource when it stops
	// being managed by CloudFormation, either because you've removed it from the
	// CDK application or because you've made a change that requires the resource
	// to be replaced.
	//
	// The resource can be deleted (`RemovalPolicy.DESTROY`), or left in your AWS
	// account for data recovery and cleanup later (`RemovalPolicy.RETAIN`). In some
	// cases, a snapshot can be taken of the resource prior to deletion
	// (`RemovalPolicy.SNAPSHOT`). A list of resources that support this policy
	// can be found in the following link:.
	// See: https://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-attribute-deletionpolicy.html#aws-attribute-deletionpolicy-options
	//
	ApplyRemovalPolicy(policy awscdk.RemovalPolicy, options *awscdk.RemovalPolicyOptions)
	CfnPropertyName(cdkPropertyName *string) *string
	// Returns a token for an runtime attribute of this resource.
	//
	// Ideally, use generated attribute accessors (e.g. `resource.arn`), but this can be used for future compatibility
	// in case there is no generated attribute.
	GetAtt(attributeName *string, typeHint awscdk.ResolutionTypeHint) awscdk.Reference
	// Retrieve a value value from the CloudFormation Resource Metadata.
	// See: https://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/metadata-section-structure.html
	//
	// Note that this is a different set of metadata from CDK node metadata; this
	// metadata ends up in the stack template under the resource, whereas CDK
	// node metadata ends up in the Cloud Assembly.
	//
	GetMetadata(key *string) interface{}
	// Examines the CloudFormation resource and discloses attributes.
	Inspect(inspector awscdk.TreeInspector)
	// Retrieves an array of resources and stacks this resource depends on.
	//
	// For resources depended on directly, returns the `CfnResource` object. For
	// dependencies on other stacks, returns the `Stack` object. The order of the
	// array is not guaranteed.
	ObtainDependencies() *[]interface{}
	// Overrides the auto-generated logical ID with a specific ID.
	OverrideLogicalId(newLogicalId *string)
	// Indicates that this resource no longer depends on another resource.
	//
	// This can be used for resources across stacks (including nested stacks)
	// and the dependency will automatically be removed from the relevant scope.
	// Deprecated: Use `removeResourceDependency` instead.
	RemoveDependency(target awscdk.CfnResource)
	// Indicates that this resource no longer depends on another resource.
	//
	// This can be used for resources across stacks (including nested stacks)
	// and the dependency will automatically be removed from the relevant scope.
	RemoveResourceDependency(target awscdk.CfnResource)
	RenderProperties(props *map[string]interface{}) *map[string]interface{}
	// Replaces one dependency with another.
	ReplaceDependency(target awscdk.CfnResource, newTarget awscdk.CfnResource)
	// Can be overridden by subclasses to determine if this resource will be rendered into the cloudformation template.
	//
	// Returns: `true` if the resource should be included or `false` is the resource
	// should be omitted.
	ShouldSynthesize() *bool
	// Returns a string representation of this construct.
	//
	// Returns: a string representation of this resource.
	ToString() *string
	ValidateProperties(_properties interface{})
	// Applies one or more mixins to this construct.
	//
	// Mixins are applied in order. The list of constructs is captured at the
	// start of the call, so constructs added by a mixin will not be visited.
	// Use multiple `with()` calls if subsequent mixins should apply to added
	// constructs.
	With(mixins ...constructs.IMixin) constructs.IConstruct
}

// The jsii proxy struct for CfnRuntime
type jsiiProxy_CfnRuntime struct {
	internal.Type__awscdkCfnResource
	internal.Type__awscdkIInspectable
	internal.Type__interfacesawsbedrockagentcoreIRuntimeRef
	internal.Type__awscdkITaggableV2
}

func (j *jsiiProxy_CfnRuntime) AgentRuntimeArtifact() interface{} {
	var returns interface{}
	_jsii_.Get(
		j,
		"agentRuntimeArtifact",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_CfnRuntime) AgentRuntimeName() *string {
	var returns *string
	_jsii_.Get(
		j,
		"agentRuntimeName",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_CfnRuntime) AttrAgentRuntimeArn() *string {
	var returns *string
	_jsii_.Get(
		j,
		"attrAgentRuntimeArn",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_CfnRuntime) AttrAgentRuntimeId() *string {
	var returns *string
	_jsii_.Get(
		j,
		"attrAgentRuntimeId",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_CfnRuntime) AttrAgentRuntimeVersion() *string {
	var returns *string
	_jsii_.Get(
		j,
		"attrAgentRuntimeVersion",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_CfnRuntime) AttrCreatedAt() *string {
	var returns *string
	_jsii_.Get(
		j,
		"attrCreatedAt",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_CfnRuntime) AttrFailureReason() *string {
	var returns *string
	_jsii_.Get(
		j,
		"attrFailureReason",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_CfnRuntime) AttrLastUpdatedAt() *string {
	var returns *string
	_jsii_.Get(
		j,
		"attrLastUpdatedAt",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_CfnRuntime) AttrStatus() *string {
	var returns *string
	_jsii_.Get(
		j,
		"attrStatus",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_CfnRuntime) AttrWorkloadIdentityDetails() awscdk.IResolvable {
	var returns awscdk.IResolvable
	_jsii_.Get(
		j,
		"attrWorkloadIdentityDetails",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_CfnRuntime) AuthorizerConfiguration() interface{} {
	var returns interface{}
	_jsii_.Get(
		j,
		"authorizerConfiguration",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_CfnRuntime) CapacityProviderConfiguration() interface{} {
	var returns interface{}
	_jsii_.Get(
		j,
		"capacityProviderConfiguration",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_CfnRuntime) CdkTagManager() awscdk.TagManager {
	var returns awscdk.TagManager
	_jsii_.Get(
		j,
		"cdkTagManager",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_CfnRuntime) CfnOptions() awscdk.ICfnResourceOptions {
	var returns awscdk.ICfnResourceOptions
	_jsii_.Get(
		j,
		"cfnOptions",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_CfnRuntime) CfnProperties() *map[string]interface{} {
	var returns *map[string]interface{}
	_jsii_.Get(
		j,
		"cfnProperties",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_CfnRuntime) CfnPropertyNames() *map[string]*string {
	var returns *map[string]*string
	_jsii_.Get(
		j,
		"cfnPropertyNames",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_CfnRuntime) CfnResourceType() *string {
	var returns *string
	_jsii_.Get(
		j,
		"cfnResourceType",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_CfnRuntime) CpuConfigurations() interface{} {
	var returns interface{}
	_jsii_.Get(
		j,
		"cpuConfigurations",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_CfnRuntime) CreationStack() *[]*string {
	var returns *[]*string
	_jsii_.Get(
		j,
		"creationStack",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_CfnRuntime) Description() *string {
	var returns *string
	_jsii_.Get(
		j,
		"description",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_CfnRuntime) Env() *interfaces.ResourceEnvironment {
	var returns *interfaces.ResourceEnvironment
	_jsii_.Get(
		j,
		"env",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_CfnRuntime) EnvironmentVariables() interface{} {
	var returns interface{}
	_jsii_.Get(
		j,
		"environmentVariables",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_CfnRuntime) FilesystemConfigurations() interface{} {
	var returns interface{}
	_jsii_.Get(
		j,
		"filesystemConfigurations",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_CfnRuntime) HooksConfiguration() interface{} {
	var returns interface{}
	_jsii_.Get(
		j,
		"hooksConfiguration",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_CfnRuntime) LifecycleConfiguration() interface{} {
	var returns interface{}
	_jsii_.Get(
		j,
		"lifecycleConfiguration",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_CfnRuntime) LogicalId() *string {
	var returns *string
	_jsii_.Get(
		j,
		"logicalId",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_CfnRuntime) NetworkConfiguration() interface{} {
	var returns interface{}
	_jsii_.Get(
		j,
		"networkConfiguration",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_CfnRuntime) Node() constructs.Node {
	var returns constructs.Node
	_jsii_.Get(
		j,
		"node",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_CfnRuntime) PlatformVersion() *string {
	var returns *string
	_jsii_.Get(
		j,
		"platformVersion",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_CfnRuntime) ProtocolConfiguration() *string {
	var returns *string
	_jsii_.Get(
		j,
		"protocolConfiguration",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_CfnRuntime) Ref() *string {
	var returns *string
	_jsii_.Get(
		j,
		"ref",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_CfnRuntime) RequestHeaderConfiguration() interface{} {
	var returns interface{}
	_jsii_.Get(
		j,
		"requestHeaderConfiguration",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_CfnRuntime) ResourceConfigurations() interface{} {
	var returns interface{}
	_jsii_.Get(
		j,
		"resourceConfigurations",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_CfnRuntime) RoleArn() *string {
	var returns *string
	_jsii_.Get(
		j,
		"roleArn",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_CfnRuntime) RuntimeRef() *interfacesawsbedrockagentcore.RuntimeReference {
	var returns *interfacesawsbedrockagentcore.RuntimeReference
	_jsii_.Get(
		j,
		"runtimeRef",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_CfnRuntime) Stack() awscdk.Stack {
	var returns awscdk.Stack
	_jsii_.Get(
		j,
		"stack",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_CfnRuntime) Tags() *map[string]*string {
	var returns *map[string]*string
	_jsii_.Get(
		j,
		"tags",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_CfnRuntime) UpdatedProperites() *map[string]interface{} {
	var returns *map[string]interface{}
	_jsii_.Get(
		j,
		"updatedProperites",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_CfnRuntime) UpdatedProperties() *map[string]interface{} {
	var returns *map[string]interface{}
	_jsii_.Get(
		j,
		"updatedProperties",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_CfnRuntime) WorkloadIdentityTemplateArn() *string {
	var returns *string
	_jsii_.Get(
		j,
		"workloadIdentityTemplateArn",
		&returns,
	)
	return returns
}


// Create a new `AWS::BedrockAgentCore::Runtime`.
func NewCfnRuntime(scope constructs.Construct, id *string, props *CfnRuntimeProps) CfnRuntime {
	_init_.Initialize()

	if err := validateNewCfnRuntimeParameters(scope, id, props); err != nil {
		panic(err)
	}
	j := jsiiProxy_CfnRuntime{}

	_jsii_.Create(
		"aws-cdk-lib.aws_bedrockagentcore.CfnRuntime",
		[]interface{}{scope, id, props},
		&j,
	)

	return &j
}

// Create a new `AWS::BedrockAgentCore::Runtime`.
func NewCfnRuntime_Override(c CfnRuntime, scope constructs.Construct, id *string, props *CfnRuntimeProps) {
	_init_.Initialize()

	_jsii_.Create(
		"aws-cdk-lib.aws_bedrockagentcore.CfnRuntime",
		[]interface{}{scope, id, props},
		c,
	)
}

func (j *jsiiProxy_CfnRuntime)SetAgentRuntimeArtifact(val interface{}) {
	if err := j.validateSetAgentRuntimeArtifactParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"agentRuntimeArtifact",
		val,
	)
}

func (j *jsiiProxy_CfnRuntime)SetAgentRuntimeName(val *string) {
	if err := j.validateSetAgentRuntimeNameParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"agentRuntimeName",
		val,
	)
}

func (j *jsiiProxy_CfnRuntime)SetAuthorizerConfiguration(val interface{}) {
	if err := j.validateSetAuthorizerConfigurationParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"authorizerConfiguration",
		val,
	)
}

func (j *jsiiProxy_CfnRuntime)SetCapacityProviderConfiguration(val interface{}) {
	if err := j.validateSetCapacityProviderConfigurationParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"capacityProviderConfiguration",
		val,
	)
}

func (j *jsiiProxy_CfnRuntime)SetCpuConfigurations(val interface{}) {
	if err := j.validateSetCpuConfigurationsParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"cpuConfigurations",
		val,
	)
}

func (j *jsiiProxy_CfnRuntime)SetDescription(val *string) {
	_jsii_.Set(
		j,
		"description",
		val,
	)
}

func (j *jsiiProxy_CfnRuntime)SetEnvironmentVariables(val interface{}) {
	if err := j.validateSetEnvironmentVariablesParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"environmentVariables",
		val,
	)
}

func (j *jsiiProxy_CfnRuntime)SetFilesystemConfigurations(val interface{}) {
	if err := j.validateSetFilesystemConfigurationsParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"filesystemConfigurations",
		val,
	)
}

func (j *jsiiProxy_CfnRuntime)SetHooksConfiguration(val interface{}) {
	if err := j.validateSetHooksConfigurationParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"hooksConfiguration",
		val,
	)
}

func (j *jsiiProxy_CfnRuntime)SetLifecycleConfiguration(val interface{}) {
	if err := j.validateSetLifecycleConfigurationParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"lifecycleConfiguration",
		val,
	)
}

func (j *jsiiProxy_CfnRuntime)SetNetworkConfiguration(val interface{}) {
	if err := j.validateSetNetworkConfigurationParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"networkConfiguration",
		val,
	)
}

func (j *jsiiProxy_CfnRuntime)SetPlatformVersion(val *string) {
	_jsii_.Set(
		j,
		"platformVersion",
		val,
	)
}

func (j *jsiiProxy_CfnRuntime)SetProtocolConfiguration(val *string) {
	_jsii_.Set(
		j,
		"protocolConfiguration",
		val,
	)
}

func (j *jsiiProxy_CfnRuntime)SetRequestHeaderConfiguration(val interface{}) {
	if err := j.validateSetRequestHeaderConfigurationParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"requestHeaderConfiguration",
		val,
	)
}

func (j *jsiiProxy_CfnRuntime)SetResourceConfigurations(val interface{}) {
	if err := j.validateSetResourceConfigurationsParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"resourceConfigurations",
		val,
	)
}

func (j *jsiiProxy_CfnRuntime)SetRoleArn(val *string) {
	if err := j.validateSetRoleArnParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"roleArn",
		val,
	)
}

func (j *jsiiProxy_CfnRuntime)SetTags(val *map[string]*string) {
	_jsii_.Set(
		j,
		"tags",
		val,
	)
}

func (j *jsiiProxy_CfnRuntime)SetWorkloadIdentityTemplateArn(val *string) {
	_jsii_.Set(
		j,
		"workloadIdentityTemplateArn",
		val,
	)
}

func CfnRuntime_ArnForRuntime(resource interfacesawsbedrockagentcore.IRuntimeRef) *string {
	_init_.Initialize()

	if err := validateCfnRuntime_ArnForRuntimeParameters(resource); err != nil {
		panic(err)
	}
	var returns *string

	_jsii_.StaticInvoke(
		"aws-cdk-lib.aws_bedrockagentcore.CfnRuntime",
		"arnForRuntime",
		[]interface{}{resource},
		&returns,
	)

	return returns
}

// Returns `true` if a construct is a stack element (i.e. part of the synthesized cloudformation template).
//
// Uses duck-typing instead of `instanceof` to allow stack elements from different
// versions of this library to be included in the same stack.
//
// Returns: The construct as a stack element or undefined if it is not a stack element.
func CfnRuntime_IsCfnElement(x interface{}) *bool {
	_init_.Initialize()

	if err := validateCfnRuntime_IsCfnElementParameters(x); err != nil {
		panic(err)
	}
	var returns *bool

	_jsii_.StaticInvoke(
		"aws-cdk-lib.aws_bedrockagentcore.CfnRuntime",
		"isCfnElement",
		[]interface{}{x},
		&returns,
	)

	return returns
}

// Check whether the given object is a CfnResource.
func CfnRuntime_IsCfnResource(x interface{}) *bool {
	_init_.Initialize()

	if err := validateCfnRuntime_IsCfnResourceParameters(x); err != nil {
		panic(err)
	}
	var returns *bool

	_jsii_.StaticInvoke(
		"aws-cdk-lib.aws_bedrockagentcore.CfnRuntime",
		"isCfnResource",
		[]interface{}{x},
		&returns,
	)

	return returns
}

// Checks whether the given object is a CfnRuntime.
func CfnRuntime_IsCfnRuntime(x interface{}) *bool {
	_init_.Initialize()

	if err := validateCfnRuntime_IsCfnRuntimeParameters(x); err != nil {
		panic(err)
	}
	var returns *bool

	_jsii_.StaticInvoke(
		"aws-cdk-lib.aws_bedrockagentcore.CfnRuntime",
		"isCfnRuntime",
		[]interface{}{x},
		&returns,
	)

	return returns
}

// Checks if `x` is a construct.
//
// Use this method instead of `instanceof` to properly detect `Construct`
// instances, even when the construct library is symlinked.
//
// Explanation: in JavaScript, multiple copies of the `constructs` library on
// disk are seen as independent, completely different libraries. As a
// consequence, the class `Construct` in each copy of the `constructs` library
// is seen as a different class, and an instance of one class will not test as
// `instanceof` the other class. `npm install` will not create installations
// like this, but users may manually symlink construct libraries together or
// use a monorepo tool: in those cases, multiple copies of the `constructs`
// library can be accidentally installed, and `instanceof` will behave
// unpredictably. It is safest to avoid using `instanceof`, and using
// this type-testing method instead.
//
// Returns: true if `x` is an object created from a class which extends `Construct`.
func CfnRuntime_IsConstruct(x interface{}) *bool {
	_init_.Initialize()

	if err := validateCfnRuntime_IsConstructParameters(x); err != nil {
		panic(err)
	}
	var returns *bool

	_jsii_.StaticInvoke(
		"aws-cdk-lib.aws_bedrockagentcore.CfnRuntime",
		"isConstruct",
		[]interface{}{x},
		&returns,
	)

	return returns
}

func CfnRuntime_CFN_RESOURCE_TYPE_NAME() *string {
	_init_.Initialize()
	var returns *string
	_jsii_.StaticGet(
		"aws-cdk-lib.aws_bedrockagentcore.CfnRuntime",
		"CFN_RESOURCE_TYPE_NAME",
		&returns,
	)
	return returns
}

func (c *jsiiProxy_CfnRuntime) AddDeletionOverride(path *string) {
	if err := c.validateAddDeletionOverrideParameters(path); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		c,
		"addDeletionOverride",
		[]interface{}{path},
	)
}

func (c *jsiiProxy_CfnRuntime) AddDependency(target awscdk.CfnResource) {
	if err := c.validateAddDependencyParameters(target); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		c,
		"addDependency",
		[]interface{}{target},
	)
}

func (c *jsiiProxy_CfnRuntime) AddDependsOn(target awscdk.CfnResource) {
	if err := c.validateAddDependsOnParameters(target); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		c,
		"addDependsOn",
		[]interface{}{target},
	)
}

func (c *jsiiProxy_CfnRuntime) AddMetadata(key *string, value interface{}) {
	if err := c.validateAddMetadataParameters(key, value); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		c,
		"addMetadata",
		[]interface{}{key, value},
	)
}

func (c *jsiiProxy_CfnRuntime) AddOverride(path *string, value interface{}) {
	if err := c.validateAddOverrideParameters(path, value); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		c,
		"addOverride",
		[]interface{}{path, value},
	)
}

func (c *jsiiProxy_CfnRuntime) AddPropertyDeletionOverride(propertyPath *string) {
	if err := c.validateAddPropertyDeletionOverrideParameters(propertyPath); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		c,
		"addPropertyDeletionOverride",
		[]interface{}{propertyPath},
	)
}

func (c *jsiiProxy_CfnRuntime) AddPropertyOverride(propertyPath *string, value interface{}) {
	if err := c.validateAddPropertyOverrideParameters(propertyPath, value); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		c,
		"addPropertyOverride",
		[]interface{}{propertyPath, value},
	)
}

func (c *jsiiProxy_CfnRuntime) AddResourceDependency(target awscdk.CfnResource, reason *string) {
	if err := c.validateAddResourceDependencyParameters(target); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		c,
		"addResourceDependency",
		[]interface{}{target, reason},
	)
}

func (c *jsiiProxy_CfnRuntime) ApplyCrossStackReferenceStrength(strength awscdk.ReferenceStrength) {
	if err := c.validateApplyCrossStackReferenceStrengthParameters(strength); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		c,
		"applyCrossStackReferenceStrength",
		[]interface{}{strength},
	)
}

func (c *jsiiProxy_CfnRuntime) ApplyRemovalPolicy(policy awscdk.RemovalPolicy, options *awscdk.RemovalPolicyOptions) {
	if err := c.validateApplyRemovalPolicyParameters(options); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		c,
		"applyRemovalPolicy",
		[]interface{}{policy, options},
	)
}

func (c *jsiiProxy_CfnRuntime) CfnPropertyName(cdkPropertyName *string) *string {
	if err := c.validateCfnPropertyNameParameters(cdkPropertyName); err != nil {
		panic(err)
	}
	var returns *string

	_jsii_.Invoke(
		c,
		"cfnPropertyName",
		[]interface{}{cdkPropertyName},
		&returns,
	)

	return returns
}

func (c *jsiiProxy_CfnRuntime) GetAtt(attributeName *string, typeHint awscdk.ResolutionTypeHint) awscdk.Reference {
	if err := c.validateGetAttParameters(attributeName); err != nil {
		panic(err)
	}
	var returns awscdk.Reference

	_jsii_.Invoke(
		c,
		"getAtt",
		[]interface{}{attributeName, typeHint},
		&returns,
	)

	return returns
}

func (c *jsiiProxy_CfnRuntime) GetMetadata(key *string) interface{} {
	if err := c.validateGetMetadataParameters(key); err != nil {
		panic(err)
	}
	var returns interface{}

	_jsii_.Invoke(
		c,
		"getMetadata",
		[]interface{}{key},
		&returns,
	)

	return returns
}

func (c *jsiiProxy_CfnRuntime) Inspect(inspector awscdk.TreeInspector) {
	if err := c.validateInspectParameters(inspector); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		c,
		"inspect",
		[]interface{}{inspector},
	)
}

func (c *jsiiProxy_CfnRuntime) ObtainDependencies() *[]interface{} {
	var returns *[]interface{}

	_jsii_.Invoke(
		c,
		"obtainDependencies",
		nil, // no parameters
		&returns,
	)

	return returns
}

func (c *jsiiProxy_CfnRuntime) OverrideLogicalId(newLogicalId *string) {
	if err := c.validateOverrideLogicalIdParameters(newLogicalId); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		c,
		"overrideLogicalId",
		[]interface{}{newLogicalId},
	)
}

func (c *jsiiProxy_CfnRuntime) RemoveDependency(target awscdk.CfnResource) {
	if err := c.validateRemoveDependencyParameters(target); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		c,
		"removeDependency",
		[]interface{}{target},
	)
}

func (c *jsiiProxy_CfnRuntime) RemoveResourceDependency(target awscdk.CfnResource) {
	if err := c.validateRemoveResourceDependencyParameters(target); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		c,
		"removeResourceDependency",
		[]interface{}{target},
	)
}

func (c *jsiiProxy_CfnRuntime) RenderProperties(props *map[string]interface{}) *map[string]interface{} {
	if err := c.validateRenderPropertiesParameters(props); err != nil {
		panic(err)
	}
	var returns *map[string]interface{}

	_jsii_.Invoke(
		c,
		"renderProperties",
		[]interface{}{props},
		&returns,
	)

	return returns
}

func (c *jsiiProxy_CfnRuntime) ReplaceDependency(target awscdk.CfnResource, newTarget awscdk.CfnResource) {
	if err := c.validateReplaceDependencyParameters(target, newTarget); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		c,
		"replaceDependency",
		[]interface{}{target, newTarget},
	)
}

func (c *jsiiProxy_CfnRuntime) ShouldSynthesize() *bool {
	var returns *bool

	_jsii_.Invoke(
		c,
		"shouldSynthesize",
		nil, // no parameters
		&returns,
	)

	return returns
}

func (c *jsiiProxy_CfnRuntime) ToString() *string {
	var returns *string

	_jsii_.Invoke(
		c,
		"toString",
		nil, // no parameters
		&returns,
	)

	return returns
}

func (c *jsiiProxy_CfnRuntime) ValidateProperties(_properties interface{}) {
	if err := c.validateValidatePropertiesParameters(_properties); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		c,
		"validateProperties",
		[]interface{}{_properties},
	)
}

func (c *jsiiProxy_CfnRuntime) With(mixins ...constructs.IMixin) constructs.IConstruct {
	args := []interface{}{}
	for _, a := range mixins {
		args = append(args, a)
	}

	var returns constructs.IConstruct

	_jsii_.Invoke(
		c,
		"with",
		args,
		&returns,
	)

	return returns
}

