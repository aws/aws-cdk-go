package awsmediaconnect

import (
	_init_ "github.com/aws/aws-cdk-go/awscdk/v2/jsii"
	_jsii_ "github.com/aws/jsii-runtime-go/runtime"

	"github.com/aws/aws-cdk-go/awscdk/v2"
	"github.com/aws/aws-cdk-go/awscdk/v2/awsmediaconnect/internal"
	"github.com/aws/aws-cdk-go/awscdk/v2/interfaces"
	"github.com/aws/aws-cdk-go/awscdk/v2/interfaces/interfacesawsmediaconnect"
	"github.com/aws/constructs-go/constructs/v10"
)

// Represents a router input in AWS Elemental MediaConnect that is used to ingest content to be transmitted to router outputs.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import "github.com/aws/aws-cdk-go/awscdk"
//
//   var automatic interface{}
//   var default_ interface{}
//
//   cfnRouterInput := awscdk.Aws_mediaconnect.NewCfnRouterInput(this, jsii.String("MyCfnRouterInput"), &CfnRouterInputProps{
//   	Configuration: &RouterInputConfigurationProperty{
//   		DestinationEndpoint: &DestinationEndpointRouterInputConfigurationProperty{
//   			EndpointLifecycleManagement: jsii.String("endpointLifecycleManagement"),
//   			SourceTransitDecryption: &EndpointEncryptionConfigurationProperty{
//   				Automatic: automatic,
//   				SecretsManager: &SecretsManagerEndpointEncryptionConfigurationProperty{
//   					EncryptionSecret: &EndpointEncryptionSecretConfigurationProperty{
//   						SecretArn: jsii.String("secretArn"),
//   					},
//
//   					// the properties below are optional
//   					EncryptionSecretType: jsii.String("encryptionSecretType"),
//   				},
//   			},
//
//   			// the properties below are optional
//   			SourceTransitDecryptionType: jsii.String("sourceTransitDecryptionType"),
//   		},
//   		Failover: &FailoverRouterInputConfigurationProperty{
//   			NetworkInterfaceArn: jsii.String("networkInterfaceArn"),
//   			ProtocolConfigurations: &[]interface{}{
//   				&FailoverRouterInputProtocolConfigurationProperty{
//   					Rist: &RistRouterInputConfigurationProperty{
//   						Port: jsii.Number(123),
//   						RecoveryLatencyMilliseconds: jsii.Number(123),
//   					},
//   					RtmpPush: &RtmpPushRouterInputConfigurationProperty{
//   						NamingConfiguration: &RtmpPushNamingConfigurationProperty{
//   							Automatic: automatic,
//   							Manual: &ManualRtmpPushNamingConfigurationProperty{
//   								ApplicationName: jsii.String("applicationName"),
//   								StreamName: jsii.String("streamName"),
//   							},
//   						},
//   						Port: jsii.Number(123),
//
//   						// the properties below are optional
//   						NamingType: jsii.String("namingType"),
//   					},
//   					Rtp: &RtpRouterInputConfigurationProperty{
//   						Port: jsii.Number(123),
//
//   						// the properties below are optional
//   						ForwardErrorCorrection: jsii.String("forwardErrorCorrection"),
//   					},
//   					SrtCaller: &SrtCallerRouterInputConfigurationProperty{
//   						MinimumLatencyMilliseconds: jsii.Number(123),
//   						SourceAddress: jsii.String("sourceAddress"),
//   						SourcePort: jsii.Number(123),
//
//   						// the properties below are optional
//   						DecryptionConfiguration: &SrtDecryptionConfigurationProperty{
//   							EncryptionKey: &SecretsManagerEncryptionKeyConfigurationProperty{
//   								RoleArn: jsii.String("roleArn"),
//   								SecretArn: jsii.String("secretArn"),
//   							},
//   						},
//   						StreamId: jsii.String("streamId"),
//   					},
//   					SrtListener: &SrtListenerRouterInputConfigurationProperty{
//   						MinimumLatencyMilliseconds: jsii.Number(123),
//   						Port: jsii.Number(123),
//
//   						// the properties below are optional
//   						DecryptionConfiguration: &SrtDecryptionConfigurationProperty{
//   							EncryptionKey: &SecretsManagerEncryptionKeyConfigurationProperty{
//   								RoleArn: jsii.String("roleArn"),
//   								SecretArn: jsii.String("secretArn"),
//   							},
//   						},
//   					},
//   				},
//   			},
//   			SourcePriorityMode: jsii.String("sourcePriorityMode"),
//
//   			// the properties below are optional
//   			PrimarySourceIndex: jsii.Number(123),
//   		},
//   		MediaConnectFlow: &MediaConnectFlowRouterInputConfigurationProperty{
//   			SourceTransitDecryption: &FlowTransitEncryptionProperty{
//   				EncryptionKeyConfiguration: &FlowTransitEncryptionKeyConfigurationProperty{
//   					Automatic: automatic,
//   					SecretsManager: &SecretsManagerEncryptionKeyConfigurationProperty{
//   						RoleArn: jsii.String("roleArn"),
//   						SecretArn: jsii.String("secretArn"),
//   					},
//   				},
//
//   				// the properties below are optional
//   				EncryptionKeyType: jsii.String("encryptionKeyType"),
//   			},
//
//   			// the properties below are optional
//   			FlowArn: jsii.String("flowArn"),
//   			FlowOutputArn: jsii.String("flowOutputArn"),
//   		},
//   		MediaLiveChannel: &MediaLiveChannelRouterInputConfigurationProperty{
//   			SourceTransitDecryption: &MediaLiveTransitEncryptionProperty{
//   				EncryptionKeyConfiguration: &MediaLiveTransitEncryptionKeyConfigurationProperty{
//   					Automatic: automatic,
//   					SecretsManager: &SecretsManagerEncryptionKeyConfigurationProperty{
//   						RoleArn: jsii.String("roleArn"),
//   						SecretArn: jsii.String("secretArn"),
//   					},
//   				},
//
//   				// the properties below are optional
//   				EncryptionKeyType: jsii.String("encryptionKeyType"),
//   			},
//
//   			// the properties below are optional
//   			MediaLiveChannelArn: jsii.String("mediaLiveChannelArn"),
//   			MediaLiveChannelOutputName: jsii.String("mediaLiveChannelOutputName"),
//   			MediaLivePipelineId: jsii.String("mediaLivePipelineId"),
//   		},
//   		Merge: &MergeRouterInputConfigurationProperty{
//   			MergeRecoveryWindowMilliseconds: jsii.Number(123),
//   			NetworkInterfaceArn: jsii.String("networkInterfaceArn"),
//   			ProtocolConfigurations: &[]interface{}{
//   				&MergeRouterInputProtocolConfigurationProperty{
//   					Rist: &RistRouterInputConfigurationProperty{
//   						Port: jsii.Number(123),
//   						RecoveryLatencyMilliseconds: jsii.Number(123),
//   					},
//   					Rtp: &RtpRouterInputConfigurationProperty{
//   						Port: jsii.Number(123),
//
//   						// the properties below are optional
//   						ForwardErrorCorrection: jsii.String("forwardErrorCorrection"),
//   					},
//   					SrtCaller: &SrtCallerRouterInputConfigurationProperty{
//   						MinimumLatencyMilliseconds: jsii.Number(123),
//   						SourceAddress: jsii.String("sourceAddress"),
//   						SourcePort: jsii.Number(123),
//
//   						// the properties below are optional
//   						DecryptionConfiguration: &SrtDecryptionConfigurationProperty{
//   							EncryptionKey: &SecretsManagerEncryptionKeyConfigurationProperty{
//   								RoleArn: jsii.String("roleArn"),
//   								SecretArn: jsii.String("secretArn"),
//   							},
//   						},
//   						StreamId: jsii.String("streamId"),
//   					},
//   					SrtListener: &SrtListenerRouterInputConfigurationProperty{
//   						MinimumLatencyMilliseconds: jsii.Number(123),
//   						Port: jsii.Number(123),
//
//   						// the properties below are optional
//   						DecryptionConfiguration: &SrtDecryptionConfigurationProperty{
//   							EncryptionKey: &SecretsManagerEncryptionKeyConfigurationProperty{
//   								RoleArn: jsii.String("roleArn"),
//   								SecretArn: jsii.String("secretArn"),
//   							},
//   						},
//   					},
//   				},
//   			},
//   		},
//   		Standard: &StandardRouterInputConfigurationProperty{
//   			NetworkInterfaceArn: jsii.String("networkInterfaceArn"),
//   			ProtocolConfiguration: &RouterInputProtocolConfigurationProperty{
//   				Rist: &RistRouterInputConfigurationProperty{
//   					Port: jsii.Number(123),
//   					RecoveryLatencyMilliseconds: jsii.Number(123),
//   				},
//   				RtmpPush: &RtmpPushRouterInputConfigurationProperty{
//   					NamingConfiguration: &RtmpPushNamingConfigurationProperty{
//   						Automatic: automatic,
//   						Manual: &ManualRtmpPushNamingConfigurationProperty{
//   							ApplicationName: jsii.String("applicationName"),
//   							StreamName: jsii.String("streamName"),
//   						},
//   					},
//   					Port: jsii.Number(123),
//
//   					// the properties below are optional
//   					NamingType: jsii.String("namingType"),
//   				},
//   				Rtp: &RtpRouterInputConfigurationProperty{
//   					Port: jsii.Number(123),
//
//   					// the properties below are optional
//   					ForwardErrorCorrection: jsii.String("forwardErrorCorrection"),
//   				},
//   				SrtCaller: &SrtCallerRouterInputConfigurationProperty{
//   					MinimumLatencyMilliseconds: jsii.Number(123),
//   					SourceAddress: jsii.String("sourceAddress"),
//   					SourcePort: jsii.Number(123),
//
//   					// the properties below are optional
//   					DecryptionConfiguration: &SrtDecryptionConfigurationProperty{
//   						EncryptionKey: &SecretsManagerEncryptionKeyConfigurationProperty{
//   							RoleArn: jsii.String("roleArn"),
//   							SecretArn: jsii.String("secretArn"),
//   						},
//   					},
//   					StreamId: jsii.String("streamId"),
//   				},
//   				SrtListener: &SrtListenerRouterInputConfigurationProperty{
//   					MinimumLatencyMilliseconds: jsii.Number(123),
//   					Port: jsii.Number(123),
//
//   					// the properties below are optional
//   					DecryptionConfiguration: &SrtDecryptionConfigurationProperty{
//   						EncryptionKey: &SecretsManagerEncryptionKeyConfigurationProperty{
//   							RoleArn: jsii.String("roleArn"),
//   							SecretArn: jsii.String("secretArn"),
//   						},
//   					},
//   				},
//   			},
//
//   			// the properties below are optional
//   			Protocol: jsii.String("protocol"),
//   		},
//   	},
//   	MaximumBitrate: jsii.Number(123),
//   	Name: jsii.String("name"),
//   	RoutingScope: jsii.String("routingScope"),
//   	Tier: jsii.String("tier"),
//
//   	// the properties below are optional
//   	AvailabilityZone: jsii.String("availabilityZone"),
//   	ContentQualityAnalysisConfiguration: &RouterContentQualityAnalysisConfigurationProperty{
//   		ContentLevel: &ContentQualityAnalysisFeatureConfigurationProperty{
//   			BlackFrames: &BlackFramesConfigurationProperty{
//   				State: jsii.String("state"),
//   				ThresholdSeconds: jsii.Number(123),
//   			},
//   			FrozenFrames: &FrozenFramesConfigurationProperty{
//   				State: jsii.String("state"),
//   				ThresholdSeconds: jsii.Number(123),
//   			},
//   			SilentAudio: &SilentAudioConfigurationProperty{
//   				State: jsii.String("state"),
//   				ThresholdSeconds: jsii.Number(123),
//   			},
//   		},
//   	},
//   	MaintenanceConfiguration: &MaintenanceConfigurationProperty{
//   		Default: default_,
//   		PreferredDayTime: &PreferredDayTimeMaintenanceConfigurationProperty{
//   			Day: jsii.String("day"),
//   			Time: jsii.String("time"),
//   		},
//   	},
//   	RegionName: jsii.String("regionName"),
//   	Tags: &[]CfnTag{
//   		&CfnTag{
//   			Key: jsii.String("key"),
//   			Value: jsii.String("value"),
//   		},
//   	},
//   	TransitEncryption: &RouterInputTransitEncryptionProperty{
//   		EncryptionKeyConfiguration: &RouterInputTransitEncryptionKeyConfigurationProperty{
//   			Automatic: automatic,
//   			SecretsManager: &SecretsManagerEncryptionKeyConfigurationProperty{
//   				RoleArn: jsii.String("roleArn"),
//   				SecretArn: jsii.String("secretArn"),
//   			},
//   		},
//
//   		// the properties below are optional
//   		EncryptionKeyType: jsii.String("encryptionKeyType"),
//   	},
//   })
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-mediaconnect-routerinput.html
//
type CfnRouterInput interface {
	awscdk.CfnResource
	awscdk.IInspectable
	interfacesawsmediaconnect.IRouterInputRef
	awscdk.ITaggableV2
	// The Amazon Resource Name (ARN) of the router input.
	AttrArn() *string
	// The Amazon Resource Names (ARNs) of one or more destination endpoints that are associated with this router input.
	AttrAssociatedDestinationEndpointArns() *[]*string
	AttrContentQualityAnalysisType() *string
	// The timestamp when the router input was created.
	AttrCreatedAt() *string
	// The unique identifier of the router input.
	AttrId() *string
	// The type of the router input.
	AttrInputType() *string
	// The IP address of the router input.
	AttrIpAddress() *string
	// The type of maintenance configuration applied to this router input.
	AttrMaintenanceType() *string
	// The number of router outputs associated with the router input.
	AttrRoutedOutputs() *float64
	// The current state of the router input.
	AttrState() *string
	// Configuration details for the router input stream.
	AttrStreamDetails() awscdk.IResolvable
	// The name of the RTMP application.
	AttrStreamDetailsFailoverSourceIndexOneStreamDetailsRtmpPushApplicationName() *string
	// The name of the RTMP stream.
	AttrStreamDetailsFailoverSourceIndexOneStreamDetailsRtmpPushStreamName() *string
	// The name of the RTMP application.
	AttrStreamDetailsFailoverSourceIndexZeroStreamDetailsRtmpPushApplicationName() *string
	// The name of the RTMP stream.
	AttrStreamDetailsFailoverSourceIndexZeroStreamDetailsRtmpPushStreamName() *string
	// The name of the RTMP application.
	AttrStreamDetailsStandardRtmpPushApplicationName() *string
	// The name of the RTMP stream.
	AttrStreamDetailsStandardRtmpPushStreamName() *string
	// The timestamp when the router input was last updated.
	AttrUpdatedAt() *string
	// The Availability Zone of the router input.
	AvailabilityZone() *string
	SetAvailabilityZone(val *string)
	// Tag Manager which manages the tags for this resource.
	CdkTagManager() awscdk.TagManager
	// Options for this resource, such as condition, update policy etc.
	CfnOptions() awscdk.ICfnResourceOptions
	CfnProperties() *map[string]interface{}
	CfnPropertyNames() *map[string]*string
	// AWS resource type.
	CfnResourceType() *string
	// The configuration settings for a router input.
	Configuration() interface{}
	SetConfiguration(val interface{})
	// The content quality analysis configuration for the router input.
	ContentQualityAnalysisConfiguration() interface{}
	SetContentQualityAnalysisConfiguration(val interface{})
	// Returns: the stack trace of the point where this Resource was created from, sourced
	// from the +metadata+ entry typed +aws:cdk:logicalId+, and with the bottom-most
	// node +internal+ entries filtered.
	CreationStack() *[]*string
	Env() *interfaces.ResourceEnvironment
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
	// The maintenance configuration settings applied to this router input.
	MaintenanceConfiguration() interface{}
	SetMaintenanceConfiguration(val interface{})
	// The maximum bitrate for the router input.
	MaximumBitrate() *float64
	SetMaximumBitrate(val *float64)
	// The name of the router input.
	Name() *string
	SetName(val *string)
	// The tree node.
	Node() constructs.Node
	// Return a string that will be resolved to a CloudFormation `{ Ref }` for this element.
	//
	// If, by any chance, the intrinsic reference of a resource is not a string, you could
	// coerce it to an IResolvable through `Lazy.any({ produce: resource.ref })`.
	Ref() *string
	// The AWS Region where the router input is located.
	RegionName() *string
	SetRegionName(val *string)
	// A reference to a RouterInput resource.
	RouterInputRef() *interfacesawsmediaconnect.RouterInputReference
	// Indicates whether the router input is configured for Regional or global routing.
	RoutingScope() *string
	SetRoutingScope(val *string)
	// The stack in which this element is defined.
	//
	// CfnElements must be defined within a stack scope (directly or indirectly).
	Stack() awscdk.Stack
	// Key-value pairs that can be used to tag and organize this router input.
	Tags() *[]*awscdk.CfnTag
	SetTags(val *[]*awscdk.CfnTag)
	// The tier level of the router input.
	Tier() *string
	SetTier(val *string)
	// Encryption information.
	TransitEncryption() interface{}
	SetTransitEncryption(val interface{})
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

// The jsii proxy struct for CfnRouterInput
type jsiiProxy_CfnRouterInput struct {
	internal.Type__awscdkCfnResource
	internal.Type__awscdkIInspectable
	internal.Type__interfacesawsmediaconnectIRouterInputRef
	internal.Type__awscdkITaggableV2
}

func (j *jsiiProxy_CfnRouterInput) AttrArn() *string {
	var returns *string
	_jsii_.Get(
		j,
		"attrArn",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_CfnRouterInput) AttrAssociatedDestinationEndpointArns() *[]*string {
	var returns *[]*string
	_jsii_.Get(
		j,
		"attrAssociatedDestinationEndpointArns",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_CfnRouterInput) AttrContentQualityAnalysisType() *string {
	var returns *string
	_jsii_.Get(
		j,
		"attrContentQualityAnalysisType",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_CfnRouterInput) AttrCreatedAt() *string {
	var returns *string
	_jsii_.Get(
		j,
		"attrCreatedAt",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_CfnRouterInput) AttrId() *string {
	var returns *string
	_jsii_.Get(
		j,
		"attrId",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_CfnRouterInput) AttrInputType() *string {
	var returns *string
	_jsii_.Get(
		j,
		"attrInputType",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_CfnRouterInput) AttrIpAddress() *string {
	var returns *string
	_jsii_.Get(
		j,
		"attrIpAddress",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_CfnRouterInput) AttrMaintenanceType() *string {
	var returns *string
	_jsii_.Get(
		j,
		"attrMaintenanceType",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_CfnRouterInput) AttrRoutedOutputs() *float64 {
	var returns *float64
	_jsii_.Get(
		j,
		"attrRoutedOutputs",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_CfnRouterInput) AttrState() *string {
	var returns *string
	_jsii_.Get(
		j,
		"attrState",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_CfnRouterInput) AttrStreamDetails() awscdk.IResolvable {
	var returns awscdk.IResolvable
	_jsii_.Get(
		j,
		"attrStreamDetails",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_CfnRouterInput) AttrStreamDetailsFailoverSourceIndexOneStreamDetailsRtmpPushApplicationName() *string {
	var returns *string
	_jsii_.Get(
		j,
		"attrStreamDetailsFailoverSourceIndexOneStreamDetailsRtmpPushApplicationName",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_CfnRouterInput) AttrStreamDetailsFailoverSourceIndexOneStreamDetailsRtmpPushStreamName() *string {
	var returns *string
	_jsii_.Get(
		j,
		"attrStreamDetailsFailoverSourceIndexOneStreamDetailsRtmpPushStreamName",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_CfnRouterInput) AttrStreamDetailsFailoverSourceIndexZeroStreamDetailsRtmpPushApplicationName() *string {
	var returns *string
	_jsii_.Get(
		j,
		"attrStreamDetailsFailoverSourceIndexZeroStreamDetailsRtmpPushApplicationName",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_CfnRouterInput) AttrStreamDetailsFailoverSourceIndexZeroStreamDetailsRtmpPushStreamName() *string {
	var returns *string
	_jsii_.Get(
		j,
		"attrStreamDetailsFailoverSourceIndexZeroStreamDetailsRtmpPushStreamName",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_CfnRouterInput) AttrStreamDetailsStandardRtmpPushApplicationName() *string {
	var returns *string
	_jsii_.Get(
		j,
		"attrStreamDetailsStandardRtmpPushApplicationName",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_CfnRouterInput) AttrStreamDetailsStandardRtmpPushStreamName() *string {
	var returns *string
	_jsii_.Get(
		j,
		"attrStreamDetailsStandardRtmpPushStreamName",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_CfnRouterInput) AttrUpdatedAt() *string {
	var returns *string
	_jsii_.Get(
		j,
		"attrUpdatedAt",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_CfnRouterInput) AvailabilityZone() *string {
	var returns *string
	_jsii_.Get(
		j,
		"availabilityZone",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_CfnRouterInput) CdkTagManager() awscdk.TagManager {
	var returns awscdk.TagManager
	_jsii_.Get(
		j,
		"cdkTagManager",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_CfnRouterInput) CfnOptions() awscdk.ICfnResourceOptions {
	var returns awscdk.ICfnResourceOptions
	_jsii_.Get(
		j,
		"cfnOptions",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_CfnRouterInput) CfnProperties() *map[string]interface{} {
	var returns *map[string]interface{}
	_jsii_.Get(
		j,
		"cfnProperties",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_CfnRouterInput) CfnPropertyNames() *map[string]*string {
	var returns *map[string]*string
	_jsii_.Get(
		j,
		"cfnPropertyNames",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_CfnRouterInput) CfnResourceType() *string {
	var returns *string
	_jsii_.Get(
		j,
		"cfnResourceType",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_CfnRouterInput) Configuration() interface{} {
	var returns interface{}
	_jsii_.Get(
		j,
		"configuration",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_CfnRouterInput) ContentQualityAnalysisConfiguration() interface{} {
	var returns interface{}
	_jsii_.Get(
		j,
		"contentQualityAnalysisConfiguration",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_CfnRouterInput) CreationStack() *[]*string {
	var returns *[]*string
	_jsii_.Get(
		j,
		"creationStack",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_CfnRouterInput) Env() *interfaces.ResourceEnvironment {
	var returns *interfaces.ResourceEnvironment
	_jsii_.Get(
		j,
		"env",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_CfnRouterInput) LogicalId() *string {
	var returns *string
	_jsii_.Get(
		j,
		"logicalId",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_CfnRouterInput) MaintenanceConfiguration() interface{} {
	var returns interface{}
	_jsii_.Get(
		j,
		"maintenanceConfiguration",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_CfnRouterInput) MaximumBitrate() *float64 {
	var returns *float64
	_jsii_.Get(
		j,
		"maximumBitrate",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_CfnRouterInput) Name() *string {
	var returns *string
	_jsii_.Get(
		j,
		"name",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_CfnRouterInput) Node() constructs.Node {
	var returns constructs.Node
	_jsii_.Get(
		j,
		"node",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_CfnRouterInput) Ref() *string {
	var returns *string
	_jsii_.Get(
		j,
		"ref",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_CfnRouterInput) RegionName() *string {
	var returns *string
	_jsii_.Get(
		j,
		"regionName",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_CfnRouterInput) RouterInputRef() *interfacesawsmediaconnect.RouterInputReference {
	var returns *interfacesawsmediaconnect.RouterInputReference
	_jsii_.Get(
		j,
		"routerInputRef",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_CfnRouterInput) RoutingScope() *string {
	var returns *string
	_jsii_.Get(
		j,
		"routingScope",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_CfnRouterInput) Stack() awscdk.Stack {
	var returns awscdk.Stack
	_jsii_.Get(
		j,
		"stack",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_CfnRouterInput) Tags() *[]*awscdk.CfnTag {
	var returns *[]*awscdk.CfnTag
	_jsii_.Get(
		j,
		"tags",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_CfnRouterInput) Tier() *string {
	var returns *string
	_jsii_.Get(
		j,
		"tier",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_CfnRouterInput) TransitEncryption() interface{} {
	var returns interface{}
	_jsii_.Get(
		j,
		"transitEncryption",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_CfnRouterInput) UpdatedProperites() *map[string]interface{} {
	var returns *map[string]interface{}
	_jsii_.Get(
		j,
		"updatedProperites",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_CfnRouterInput) UpdatedProperties() *map[string]interface{} {
	var returns *map[string]interface{}
	_jsii_.Get(
		j,
		"updatedProperties",
		&returns,
	)
	return returns
}


// Create a new `AWS::MediaConnect::RouterInput`.
func NewCfnRouterInput(scope constructs.Construct, id *string, props *CfnRouterInputProps) CfnRouterInput {
	_init_.Initialize()

	if err := validateNewCfnRouterInputParameters(scope, id, props); err != nil {
		panic(err)
	}
	j := jsiiProxy_CfnRouterInput{}

	_jsii_.Create(
		"aws-cdk-lib.aws_mediaconnect.CfnRouterInput",
		[]interface{}{scope, id, props},
		&j,
	)

	return &j
}

// Create a new `AWS::MediaConnect::RouterInput`.
func NewCfnRouterInput_Override(c CfnRouterInput, scope constructs.Construct, id *string, props *CfnRouterInputProps) {
	_init_.Initialize()

	_jsii_.Create(
		"aws-cdk-lib.aws_mediaconnect.CfnRouterInput",
		[]interface{}{scope, id, props},
		c,
	)
}

func (j *jsiiProxy_CfnRouterInput)SetAvailabilityZone(val *string) {
	_jsii_.Set(
		j,
		"availabilityZone",
		val,
	)
}

func (j *jsiiProxy_CfnRouterInput)SetConfiguration(val interface{}) {
	if err := j.validateSetConfigurationParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"configuration",
		val,
	)
}

func (j *jsiiProxy_CfnRouterInput)SetContentQualityAnalysisConfiguration(val interface{}) {
	if err := j.validateSetContentQualityAnalysisConfigurationParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"contentQualityAnalysisConfiguration",
		val,
	)
}

func (j *jsiiProxy_CfnRouterInput)SetMaintenanceConfiguration(val interface{}) {
	if err := j.validateSetMaintenanceConfigurationParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"maintenanceConfiguration",
		val,
	)
}

func (j *jsiiProxy_CfnRouterInput)SetMaximumBitrate(val *float64) {
	if err := j.validateSetMaximumBitrateParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"maximumBitrate",
		val,
	)
}

func (j *jsiiProxy_CfnRouterInput)SetName(val *string) {
	if err := j.validateSetNameParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"name",
		val,
	)
}

func (j *jsiiProxy_CfnRouterInput)SetRegionName(val *string) {
	_jsii_.Set(
		j,
		"regionName",
		val,
	)
}

func (j *jsiiProxy_CfnRouterInput)SetRoutingScope(val *string) {
	if err := j.validateSetRoutingScopeParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"routingScope",
		val,
	)
}

func (j *jsiiProxy_CfnRouterInput)SetTags(val *[]*awscdk.CfnTag) {
	if err := j.validateSetTagsParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"tags",
		val,
	)
}

func (j *jsiiProxy_CfnRouterInput)SetTier(val *string) {
	if err := j.validateSetTierParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"tier",
		val,
	)
}

func (j *jsiiProxy_CfnRouterInput)SetTransitEncryption(val interface{}) {
	if err := j.validateSetTransitEncryptionParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"transitEncryption",
		val,
	)
}

func CfnRouterInput_ArnForRouterInput(resource interfacesawsmediaconnect.IRouterInputRef) *string {
	_init_.Initialize()

	if err := validateCfnRouterInput_ArnForRouterInputParameters(resource); err != nil {
		panic(err)
	}
	var returns *string

	_jsii_.StaticInvoke(
		"aws-cdk-lib.aws_mediaconnect.CfnRouterInput",
		"arnForRouterInput",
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
func CfnRouterInput_IsCfnElement(x interface{}) *bool {
	_init_.Initialize()

	if err := validateCfnRouterInput_IsCfnElementParameters(x); err != nil {
		panic(err)
	}
	var returns *bool

	_jsii_.StaticInvoke(
		"aws-cdk-lib.aws_mediaconnect.CfnRouterInput",
		"isCfnElement",
		[]interface{}{x},
		&returns,
	)

	return returns
}

// Check whether the given object is a CfnResource.
func CfnRouterInput_IsCfnResource(x interface{}) *bool {
	_init_.Initialize()

	if err := validateCfnRouterInput_IsCfnResourceParameters(x); err != nil {
		panic(err)
	}
	var returns *bool

	_jsii_.StaticInvoke(
		"aws-cdk-lib.aws_mediaconnect.CfnRouterInput",
		"isCfnResource",
		[]interface{}{x},
		&returns,
	)

	return returns
}

// Checks whether the given object is a CfnRouterInput.
func CfnRouterInput_IsCfnRouterInput(x interface{}) *bool {
	_init_.Initialize()

	if err := validateCfnRouterInput_IsCfnRouterInputParameters(x); err != nil {
		panic(err)
	}
	var returns *bool

	_jsii_.StaticInvoke(
		"aws-cdk-lib.aws_mediaconnect.CfnRouterInput",
		"isCfnRouterInput",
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
func CfnRouterInput_IsConstruct(x interface{}) *bool {
	_init_.Initialize()

	if err := validateCfnRouterInput_IsConstructParameters(x); err != nil {
		panic(err)
	}
	var returns *bool

	_jsii_.StaticInvoke(
		"aws-cdk-lib.aws_mediaconnect.CfnRouterInput",
		"isConstruct",
		[]interface{}{x},
		&returns,
	)

	return returns
}

func CfnRouterInput_CFN_RESOURCE_TYPE_NAME() *string {
	_init_.Initialize()
	var returns *string
	_jsii_.StaticGet(
		"aws-cdk-lib.aws_mediaconnect.CfnRouterInput",
		"CFN_RESOURCE_TYPE_NAME",
		&returns,
	)
	return returns
}

func (c *jsiiProxy_CfnRouterInput) AddDeletionOverride(path *string) {
	if err := c.validateAddDeletionOverrideParameters(path); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		c,
		"addDeletionOverride",
		[]interface{}{path},
	)
}

func (c *jsiiProxy_CfnRouterInput) AddDependency(target awscdk.CfnResource) {
	if err := c.validateAddDependencyParameters(target); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		c,
		"addDependency",
		[]interface{}{target},
	)
}

func (c *jsiiProxy_CfnRouterInput) AddDependsOn(target awscdk.CfnResource) {
	if err := c.validateAddDependsOnParameters(target); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		c,
		"addDependsOn",
		[]interface{}{target},
	)
}

func (c *jsiiProxy_CfnRouterInput) AddMetadata(key *string, value interface{}) {
	if err := c.validateAddMetadataParameters(key, value); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		c,
		"addMetadata",
		[]interface{}{key, value},
	)
}

func (c *jsiiProxy_CfnRouterInput) AddOverride(path *string, value interface{}) {
	if err := c.validateAddOverrideParameters(path, value); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		c,
		"addOverride",
		[]interface{}{path, value},
	)
}

func (c *jsiiProxy_CfnRouterInput) AddPropertyDeletionOverride(propertyPath *string) {
	if err := c.validateAddPropertyDeletionOverrideParameters(propertyPath); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		c,
		"addPropertyDeletionOverride",
		[]interface{}{propertyPath},
	)
}

func (c *jsiiProxy_CfnRouterInput) AddPropertyOverride(propertyPath *string, value interface{}) {
	if err := c.validateAddPropertyOverrideParameters(propertyPath, value); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		c,
		"addPropertyOverride",
		[]interface{}{propertyPath, value},
	)
}

func (c *jsiiProxy_CfnRouterInput) AddResourceDependency(target awscdk.CfnResource, reason *string) {
	if err := c.validateAddResourceDependencyParameters(target); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		c,
		"addResourceDependency",
		[]interface{}{target, reason},
	)
}

func (c *jsiiProxy_CfnRouterInput) ApplyCrossStackReferenceStrength(strength awscdk.ReferenceStrength) {
	if err := c.validateApplyCrossStackReferenceStrengthParameters(strength); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		c,
		"applyCrossStackReferenceStrength",
		[]interface{}{strength},
	)
}

func (c *jsiiProxy_CfnRouterInput) ApplyRemovalPolicy(policy awscdk.RemovalPolicy, options *awscdk.RemovalPolicyOptions) {
	if err := c.validateApplyRemovalPolicyParameters(options); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		c,
		"applyRemovalPolicy",
		[]interface{}{policy, options},
	)
}

func (c *jsiiProxy_CfnRouterInput) CfnPropertyName(cdkPropertyName *string) *string {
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

func (c *jsiiProxy_CfnRouterInput) GetAtt(attributeName *string, typeHint awscdk.ResolutionTypeHint) awscdk.Reference {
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

func (c *jsiiProxy_CfnRouterInput) GetMetadata(key *string) interface{} {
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

func (c *jsiiProxy_CfnRouterInput) Inspect(inspector awscdk.TreeInspector) {
	if err := c.validateInspectParameters(inspector); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		c,
		"inspect",
		[]interface{}{inspector},
	)
}

func (c *jsiiProxy_CfnRouterInput) ObtainDependencies() *[]interface{} {
	var returns *[]interface{}

	_jsii_.Invoke(
		c,
		"obtainDependencies",
		nil, // no parameters
		&returns,
	)

	return returns
}

func (c *jsiiProxy_CfnRouterInput) OverrideLogicalId(newLogicalId *string) {
	if err := c.validateOverrideLogicalIdParameters(newLogicalId); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		c,
		"overrideLogicalId",
		[]interface{}{newLogicalId},
	)
}

func (c *jsiiProxy_CfnRouterInput) RemoveDependency(target awscdk.CfnResource) {
	if err := c.validateRemoveDependencyParameters(target); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		c,
		"removeDependency",
		[]interface{}{target},
	)
}

func (c *jsiiProxy_CfnRouterInput) RemoveResourceDependency(target awscdk.CfnResource) {
	if err := c.validateRemoveResourceDependencyParameters(target); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		c,
		"removeResourceDependency",
		[]interface{}{target},
	)
}

func (c *jsiiProxy_CfnRouterInput) RenderProperties(props *map[string]interface{}) *map[string]interface{} {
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

func (c *jsiiProxy_CfnRouterInput) ReplaceDependency(target awscdk.CfnResource, newTarget awscdk.CfnResource) {
	if err := c.validateReplaceDependencyParameters(target, newTarget); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		c,
		"replaceDependency",
		[]interface{}{target, newTarget},
	)
}

func (c *jsiiProxy_CfnRouterInput) ShouldSynthesize() *bool {
	var returns *bool

	_jsii_.Invoke(
		c,
		"shouldSynthesize",
		nil, // no parameters
		&returns,
	)

	return returns
}

func (c *jsiiProxy_CfnRouterInput) ToString() *string {
	var returns *string

	_jsii_.Invoke(
		c,
		"toString",
		nil, // no parameters
		&returns,
	)

	return returns
}

func (c *jsiiProxy_CfnRouterInput) ValidateProperties(_properties interface{}) {
	if err := c.validateValidatePropertiesParameters(_properties); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		c,
		"validateProperties",
		[]interface{}{_properties},
	)
}

func (c *jsiiProxy_CfnRouterInput) With(mixins ...constructs.IMixin) constructs.IConstruct {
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

