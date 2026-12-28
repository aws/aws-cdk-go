package awssagemaker

import (
	_init_ "github.com/aws/aws-cdk-go/awscdk/v2/jsii"
	_jsii_ "github.com/aws/jsii-runtime-go/runtime"

	"github.com/aws/aws-cdk-go/awscdk/v2"
	"github.com/aws/aws-cdk-go/awscdk/v2/awssagemaker/internal"
	"github.com/aws/aws-cdk-go/awscdk/v2/interfaces"
	"github.com/aws/aws-cdk-go/awscdk/v2/interfaces/interfacesawssagemaker"
	"github.com/aws/constructs-go/constructs/v10"
)

// Creates an Amazon SageMaker HyperPod cluster.
//
// SageMaker HyperPod is a capability of SageMaker for creating and managing persistent clusters for developing large machine learning models, such as large language models (LLMs) and diffusion models. To learn more, see [Amazon SageMaker HyperPod](https://docs.aws.amazon.com/sagemaker/latest/dg/sagemaker-hyperpod.html) in the *Amazon SageMaker Developer Guide* .
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import "github.com/aws/aws-cdk-go/awscdk"
//
//   var onDemand interface{}
//   var spot interface{}
//
//   cfnCluster := awscdk.Aws_sagemaker.NewCfnCluster(this, jsii.String("MyCfnCluster"), &CfnClusterProps{
//   	AutoScaling: &ClusterAutoScalingConfigProperty{
//   		Mode: jsii.String("mode"),
//
//   		// the properties below are optional
//   		AutoScalerType: jsii.String("autoScalerType"),
//   	},
//   	ClusterName: jsii.String("clusterName"),
//   	ClusterRole: jsii.String("clusterRole"),
//   	InstanceGroups: &[]interface{}{
//   		&ClusterInstanceGroupProperty{
//   			ExecutionRole: jsii.String("executionRole"),
//   			InstanceCount: jsii.Number(123),
//   			InstanceGroupName: jsii.String("instanceGroupName"),
//
//   			// the properties below are optional
//   			AutoPatchConfig: &AutoPatchConfigProperty{
//   				PatchingStrategy: jsii.String("patchingStrategy"),
//
//   				// the properties below are optional
//   				DeploymentConfig: &DeploymentConfigProperty{
//   					AutoRollbackConfiguration: &[]interface{}{
//   						&AlarmDetailsProperty{
//   							AlarmName: jsii.String("alarmName"),
//   						},
//   					},
//   					RollingUpdatePolicy: &RollingUpdatePolicyProperty{
//   						MaximumBatchSize: &CapacitySizeConfigProperty{
//   							Type: jsii.String("type"),
//   							Value: jsii.Number(123),
//   						},
//
//   						// the properties below are optional
//   						RollbackMaximumBatchSize: &CapacitySizeConfigProperty{
//   							Type: jsii.String("type"),
//   							Value: jsii.Number(123),
//   						},
//   					},
//   					WaitIntervalInSeconds: jsii.Number(123),
//   				},
//   				DrainPolicy: &DrainPolicyProperty{
//   					DrainTimeoutInSeconds: jsii.Number(123),
//   					OnDrainTimeout: jsii.String("onDrainTimeout"),
//   				},
//   				IdleWaitWindowInSeconds: jsii.Number(123),
//   				PatchSchedule: &PatchScheduleProperty{
//   					NextPatchDate: jsii.String("nextPatchDate"),
//   				},
//   			},
//   			CapacityRequirements: &ClusterCapacityRequirementsProperty{
//   				OnDemand: onDemand,
//   				Spot: spot,
//   			},
//   			CurrentCount: jsii.Number(123),
//   			DeploymentConfig: &DeploymentConfigProperty{
//   				AutoRollbackConfiguration: &[]interface{}{
//   					&AlarmDetailsProperty{
//   						AlarmName: jsii.String("alarmName"),
//   					},
//   				},
//   				RollingUpdatePolicy: &RollingUpdatePolicyProperty{
//   					MaximumBatchSize: &CapacitySizeConfigProperty{
//   						Type: jsii.String("type"),
//   						Value: jsii.Number(123),
//   					},
//
//   					// the properties below are optional
//   					RollbackMaximumBatchSize: &CapacitySizeConfigProperty{
//   						Type: jsii.String("type"),
//   						Value: jsii.Number(123),
//   					},
//   				},
//   				WaitIntervalInSeconds: jsii.Number(123),
//   			},
//   			ImageId: jsii.String("imageId"),
//   			ImageReleaseVersion: jsii.String("imageReleaseVersion"),
//   			InstanceRequirements: &InstanceRequirementsProperty{
//   				InstanceTypes: &[]*string{
//   					jsii.String("instanceTypes"),
//   				},
//   			},
//   			InstanceStorageConfigs: &[]interface{}{
//   				&ClusterInstanceStorageConfigProperty{
//   					EbsVolumeConfig: &ClusterEbsVolumeConfigProperty{
//   						RootVolume: jsii.Boolean(false),
//   						VolumeKmsKeyId: jsii.String("volumeKmsKeyId"),
//   						VolumeSizeInGb: jsii.Number(123),
//   					},
//   					FsxLustreConfig: &ClusterFsxLustreConfigProperty{
//   						DnsName: jsii.String("dnsName"),
//   						MountName: jsii.String("mountName"),
//
//   						// the properties below are optional
//   						MountPath: jsii.String("mountPath"),
//   					},
//   					FsxOpenZfsConfig: &ClusterFsxOpenZfsConfigProperty{
//   						DnsName: jsii.String("dnsName"),
//
//   						// the properties below are optional
//   						MountPath: jsii.String("mountPath"),
//   					},
//   				},
//   			},
//   			InstanceType: jsii.String("instanceType"),
//   			KubernetesConfig: &ClusterKubernetesConfigProperty{
//   				Labels: map[string]*string{
//   					"labelsKey": jsii.String("labels"),
//   				},
//   				Taints: &[]interface{}{
//   					&ClusterKubernetesTaintProperty{
//   						Effect: jsii.String("effect"),
//   						Key: jsii.String("key"),
//
//   						// the properties below are optional
//   						Value: jsii.String("value"),
//   					},
//   				},
//   			},
//   			LifeCycleConfig: &ClusterLifeCycleConfigProperty{
//   				OnCreate: jsii.String("onCreate"),
//   				OnInitComplete: jsii.String("onInitComplete"),
//   				SourceS3Uri: jsii.String("sourceS3Uri"),
//   			},
//   			MinInstanceCount: jsii.Number(123),
//   			NetworkInterface: &ClusterNetworkInterfaceProperty{
//   				InterfaceType: jsii.String("interfaceType"),
//   			},
//   			OnStartDeepHealthChecks: &[]*string{
//   				jsii.String("onStartDeepHealthChecks"),
//   			},
//   			OverrideVpcConfig: &VpcConfigProperty{
//   				SecurityGroupIds: &[]*string{
//   					jsii.String("securityGroupIds"),
//   				},
//   				Subnets: &[]*string{
//   					jsii.String("subnets"),
//   				},
//   			},
//   			ScheduledUpdateConfig: &ScheduledUpdateConfigProperty{
//   				ScheduleExpression: jsii.String("scheduleExpression"),
//
//   				// the properties below are optional
//   				DeploymentConfig: &DeploymentConfigProperty{
//   					AutoRollbackConfiguration: &[]interface{}{
//   						&AlarmDetailsProperty{
//   							AlarmName: jsii.String("alarmName"),
//   						},
//   					},
//   					RollingUpdatePolicy: &RollingUpdatePolicyProperty{
//   						MaximumBatchSize: &CapacitySizeConfigProperty{
//   							Type: jsii.String("type"),
//   							Value: jsii.Number(123),
//   						},
//
//   						// the properties below are optional
//   						RollbackMaximumBatchSize: &CapacitySizeConfigProperty{
//   							Type: jsii.String("type"),
//   							Value: jsii.Number(123),
//   						},
//   					},
//   					WaitIntervalInSeconds: jsii.Number(123),
//   				},
//   			},
//   			SlurmConfig: &ClusterSlurmConfigProperty{
//   				NodeType: jsii.String("nodeType"),
//
//   				// the properties below are optional
//   				PartitionNames: &[]*string{
//   					jsii.String("partitionNames"),
//   				},
//   			},
//   			ThreadsPerCore: jsii.Number(123),
//   			TrainingPlanArn: jsii.String("trainingPlanArn"),
//   		},
//   	},
//   	NodeProvisioningMode: jsii.String("nodeProvisioningMode"),
//   	NodeRecovery: jsii.String("nodeRecovery"),
//   	Orchestrator: &OrchestratorProperty{
//   		Eks: &ClusterOrchestratorEksConfigProperty{
//   			ClusterArn: jsii.String("clusterArn"),
//   		},
//   		Slurm: &ClusterOrchestratorSlurmConfigProperty{
//   			AccountingDatabase: &ClusterAccountingDatabaseProperty{
//   				Endpoint: jsii.String("endpoint"),
//   				SecretArn: jsii.String("secretArn"),
//
//   				// the properties below are optional
//   				Name: jsii.String("name"),
//   				Port: jsii.Number(123),
//   			},
//   			SlurmConfigStrategy: jsii.String("slurmConfigStrategy"),
//   		},
//   	},
//   	RestrictedInstanceGroups: &[]interface{}{
//   		&ClusterRestrictedInstanceGroupProperty{
//   			ExecutionRole: jsii.String("executionRole"),
//   			InstanceCount: jsii.Number(123),
//   			InstanceGroupName: jsii.String("instanceGroupName"),
//   			InstanceType: jsii.String("instanceType"),
//
//   			// the properties below are optional
//   			CurrentCount: jsii.Number(123),
//   			EnvironmentConfig: &EnvironmentConfigProperty{
//   				FSxLustreConfig: &FSxLustreConfigProperty{
//   					PerUnitStorageThroughput: jsii.Number(123),
//   					SizeInGiB: jsii.Number(123),
//   				},
//   			},
//   			InstanceStorageConfigs: &[]interface{}{
//   				&ClusterInstanceStorageConfigProperty{
//   					EbsVolumeConfig: &ClusterEbsVolumeConfigProperty{
//   						RootVolume: jsii.Boolean(false),
//   						VolumeKmsKeyId: jsii.String("volumeKmsKeyId"),
//   						VolumeSizeInGb: jsii.Number(123),
//   					},
//   					FsxLustreConfig: &ClusterFsxLustreConfigProperty{
//   						DnsName: jsii.String("dnsName"),
//   						MountName: jsii.String("mountName"),
//
//   						// the properties below are optional
//   						MountPath: jsii.String("mountPath"),
//   					},
//   					FsxOpenZfsConfig: &ClusterFsxOpenZfsConfigProperty{
//   						DnsName: jsii.String("dnsName"),
//
//   						// the properties below are optional
//   						MountPath: jsii.String("mountPath"),
//   					},
//   				},
//   			},
//   			OnStartDeepHealthChecks: &[]*string{
//   				jsii.String("onStartDeepHealthChecks"),
//   			},
//   			OverrideVpcConfig: &VpcConfigProperty{
//   				SecurityGroupIds: &[]*string{
//   					jsii.String("securityGroupIds"),
//   				},
//   				Subnets: &[]*string{
//   					jsii.String("subnets"),
//   				},
//   			},
//   			ThreadsPerCore: jsii.Number(123),
//   			TrainingPlanArn: jsii.String("trainingPlanArn"),
//   		},
//   	},
//   	RestrictedInstanceGroupsConfig: &RestrictedInstanceGroupsConfigProperty{
//   		SharedEnvironmentConfig: &SharedEnvironmentConfigProperty{
//   			FSxLustreDeletionPolicy: jsii.String("fSxLustreDeletionPolicy"),
//
//   			// the properties below are optional
//   			FSxLustreConfig: &FSxLustreConfigProperty{
//   				PerUnitStorageThroughput: jsii.Number(123),
//   				SizeInGiB: jsii.Number(123),
//   			},
//   		},
//   	},
//   	Tags: &[]CfnTag{
//   		&CfnTag{
//   			Key: jsii.String("key"),
//   			Value: jsii.String("value"),
//   		},
//   	},
//   	TieredStorageConfig: &TieredStorageConfigProperty{
//   		Mode: jsii.String("mode"),
//
//   		// the properties below are optional
//   		InstanceMemoryAllocationPercentage: jsii.Number(123),
//   	},
//   	VpcConfig: &VpcConfigProperty{
//   		SecurityGroupIds: &[]*string{
//   			jsii.String("securityGroupIds"),
//   		},
//   		Subnets: &[]*string{
//   			jsii.String("subnets"),
//   		},
//   	},
//   })
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-sagemaker-cluster.html
//
type CfnCluster interface {
	awscdk.CfnResource
	awscdk.IInspectable
	interfacesawssagemaker.IClusterRef
	awscdk.ITaggableV2
	// The Amazon Resource Name (ARN) of the SageMaker HyperPod cluster.
	AttrClusterArn() *string
	// The status of the SageMaker HyperPod cluster.
	AttrClusterStatus() *string
	// The time when the SageMaker HyperPod cluster is created.
	AttrCreationTime() *string
	// The failure message of the SageMaker HyperPod cluster.
	AttrFailureMessage() *string
	// Configuration for cluster auto-scaling.
	AutoScaling() interface{}
	SetAutoScaling(val interface{})
	// Tag Manager which manages the tags for this resource.
	CdkTagManager() awscdk.TagManager
	// Options for this resource, such as condition, update policy etc.
	CfnOptions() awscdk.ICfnResourceOptions
	CfnProperties() *map[string]interface{}
	CfnPropertyNames() *map[string]*string
	// AWS resource type.
	CfnResourceType() *string
	// The name of the SageMaker HyperPod cluster.
	ClusterName() *string
	SetClusterName(val *string)
	// A reference to a Cluster resource.
	ClusterRef() *interfacesawssagemaker.ClusterReference
	// The cluster role for the autoscaler to assume.
	ClusterRole() *string
	SetClusterRole(val *string)
	// Returns: the stack trace of the point where this Resource was created from, sourced
	// from the +metadata+ entry typed +aws:cdk:logicalId+, and with the bottom-most
	// node +internal+ entries filtered.
	CreationStack() *[]*string
	Env() *interfaces.ResourceEnvironment
	// The instance groups of the SageMaker HyperPod cluster.
	InstanceGroups() interface{}
	SetInstanceGroups(val interface{})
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
	// The tree node.
	Node() constructs.Node
	// Determines the scaling strategy for the SageMaker HyperPod cluster.
	NodeProvisioningMode() *string
	SetNodeProvisioningMode(val *string)
	// Specifies whether to enable or disable the automatic node recovery feature of SageMaker HyperPod.
	NodeRecovery() *string
	SetNodeRecovery(val *string)
	// The orchestrator type for the SageMaker HyperPod cluster.
	Orchestrator() interface{}
	SetOrchestrator(val interface{})
	// Return a string that will be resolved to a CloudFormation `{ Ref }` for this element.
	//
	// If, by any chance, the intrinsic reference of a resource is not a string, you could
	// coerce it to an IResolvable through `Lazy.any({ produce: resource.ref })`.
	Ref() *string
	// The restricted instance groups of the SageMaker HyperPod cluster.
	RestrictedInstanceGroups() interface{}
	SetRestrictedInstanceGroups(val interface{})
	// The cluster-level configuration for restricted instance groups, including shared environment settings for inter-RIG communication and FSx Lustre sharing.
	RestrictedInstanceGroupsConfig() interface{}
	SetRestrictedInstanceGroupsConfig(val interface{})
	// The stack in which this element is defined.
	//
	// CfnElements must be defined within a stack scope (directly or indirectly).
	Stack() awscdk.Stack
	// A tag object that consists of a key and an optional value, used to manage metadata for SageMaker AWS resources.
	Tags() *[]*awscdk.CfnTag
	SetTags(val *[]*awscdk.CfnTag)
	// Configuration for tiered storage in the SageMaker HyperPod cluster.
	TieredStorageConfig() interface{}
	SetTieredStorageConfig(val interface{})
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
	// Specifies an Amazon Virtual Private Cloud (VPC) that your SageMaker jobs, hosted models, and compute resources have access to.
	VpcConfig() interface{}
	SetVpcConfig(val interface{})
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

// The jsii proxy struct for CfnCluster
type jsiiProxy_CfnCluster struct {
	internal.Type__awscdkCfnResource
	internal.Type__awscdkIInspectable
	internal.Type__interfacesawssagemakerIClusterRef
	internal.Type__awscdkITaggableV2
}

func (j *jsiiProxy_CfnCluster) AttrClusterArn() *string {
	var returns *string
	_jsii_.Get(
		j,
		"attrClusterArn",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_CfnCluster) AttrClusterStatus() *string {
	var returns *string
	_jsii_.Get(
		j,
		"attrClusterStatus",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_CfnCluster) AttrCreationTime() *string {
	var returns *string
	_jsii_.Get(
		j,
		"attrCreationTime",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_CfnCluster) AttrFailureMessage() *string {
	var returns *string
	_jsii_.Get(
		j,
		"attrFailureMessage",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_CfnCluster) AutoScaling() interface{} {
	var returns interface{}
	_jsii_.Get(
		j,
		"autoScaling",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_CfnCluster) CdkTagManager() awscdk.TagManager {
	var returns awscdk.TagManager
	_jsii_.Get(
		j,
		"cdkTagManager",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_CfnCluster) CfnOptions() awscdk.ICfnResourceOptions {
	var returns awscdk.ICfnResourceOptions
	_jsii_.Get(
		j,
		"cfnOptions",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_CfnCluster) CfnProperties() *map[string]interface{} {
	var returns *map[string]interface{}
	_jsii_.Get(
		j,
		"cfnProperties",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_CfnCluster) CfnPropertyNames() *map[string]*string {
	var returns *map[string]*string
	_jsii_.Get(
		j,
		"cfnPropertyNames",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_CfnCluster) CfnResourceType() *string {
	var returns *string
	_jsii_.Get(
		j,
		"cfnResourceType",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_CfnCluster) ClusterName() *string {
	var returns *string
	_jsii_.Get(
		j,
		"clusterName",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_CfnCluster) ClusterRef() *interfacesawssagemaker.ClusterReference {
	var returns *interfacesawssagemaker.ClusterReference
	_jsii_.Get(
		j,
		"clusterRef",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_CfnCluster) ClusterRole() *string {
	var returns *string
	_jsii_.Get(
		j,
		"clusterRole",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_CfnCluster) CreationStack() *[]*string {
	var returns *[]*string
	_jsii_.Get(
		j,
		"creationStack",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_CfnCluster) Env() *interfaces.ResourceEnvironment {
	var returns *interfaces.ResourceEnvironment
	_jsii_.Get(
		j,
		"env",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_CfnCluster) InstanceGroups() interface{} {
	var returns interface{}
	_jsii_.Get(
		j,
		"instanceGroups",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_CfnCluster) LogicalId() *string {
	var returns *string
	_jsii_.Get(
		j,
		"logicalId",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_CfnCluster) Node() constructs.Node {
	var returns constructs.Node
	_jsii_.Get(
		j,
		"node",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_CfnCluster) NodeProvisioningMode() *string {
	var returns *string
	_jsii_.Get(
		j,
		"nodeProvisioningMode",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_CfnCluster) NodeRecovery() *string {
	var returns *string
	_jsii_.Get(
		j,
		"nodeRecovery",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_CfnCluster) Orchestrator() interface{} {
	var returns interface{}
	_jsii_.Get(
		j,
		"orchestrator",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_CfnCluster) Ref() *string {
	var returns *string
	_jsii_.Get(
		j,
		"ref",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_CfnCluster) RestrictedInstanceGroups() interface{} {
	var returns interface{}
	_jsii_.Get(
		j,
		"restrictedInstanceGroups",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_CfnCluster) RestrictedInstanceGroupsConfig() interface{} {
	var returns interface{}
	_jsii_.Get(
		j,
		"restrictedInstanceGroupsConfig",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_CfnCluster) Stack() awscdk.Stack {
	var returns awscdk.Stack
	_jsii_.Get(
		j,
		"stack",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_CfnCluster) Tags() *[]*awscdk.CfnTag {
	var returns *[]*awscdk.CfnTag
	_jsii_.Get(
		j,
		"tags",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_CfnCluster) TieredStorageConfig() interface{} {
	var returns interface{}
	_jsii_.Get(
		j,
		"tieredStorageConfig",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_CfnCluster) UpdatedProperites() *map[string]interface{} {
	var returns *map[string]interface{}
	_jsii_.Get(
		j,
		"updatedProperites",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_CfnCluster) UpdatedProperties() *map[string]interface{} {
	var returns *map[string]interface{}
	_jsii_.Get(
		j,
		"updatedProperties",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_CfnCluster) VpcConfig() interface{} {
	var returns interface{}
	_jsii_.Get(
		j,
		"vpcConfig",
		&returns,
	)
	return returns
}


// Create a new `AWS::SageMaker::Cluster`.
func NewCfnCluster(scope constructs.Construct, id *string, props *CfnClusterProps) CfnCluster {
	_init_.Initialize()

	if err := validateNewCfnClusterParameters(scope, id, props); err != nil {
		panic(err)
	}
	j := jsiiProxy_CfnCluster{}

	_jsii_.Create(
		"aws-cdk-lib.aws_sagemaker.CfnCluster",
		[]interface{}{scope, id, props},
		&j,
	)

	return &j
}

// Create a new `AWS::SageMaker::Cluster`.
func NewCfnCluster_Override(c CfnCluster, scope constructs.Construct, id *string, props *CfnClusterProps) {
	_init_.Initialize()

	_jsii_.Create(
		"aws-cdk-lib.aws_sagemaker.CfnCluster",
		[]interface{}{scope, id, props},
		c,
	)
}

func (j *jsiiProxy_CfnCluster)SetAutoScaling(val interface{}) {
	if err := j.validateSetAutoScalingParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"autoScaling",
		val,
	)
}

func (j *jsiiProxy_CfnCluster)SetClusterName(val *string) {
	_jsii_.Set(
		j,
		"clusterName",
		val,
	)
}

func (j *jsiiProxy_CfnCluster)SetClusterRole(val *string) {
	_jsii_.Set(
		j,
		"clusterRole",
		val,
	)
}

func (j *jsiiProxy_CfnCluster)SetInstanceGroups(val interface{}) {
	if err := j.validateSetInstanceGroupsParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"instanceGroups",
		val,
	)
}

func (j *jsiiProxy_CfnCluster)SetNodeProvisioningMode(val *string) {
	_jsii_.Set(
		j,
		"nodeProvisioningMode",
		val,
	)
}

func (j *jsiiProxy_CfnCluster)SetNodeRecovery(val *string) {
	_jsii_.Set(
		j,
		"nodeRecovery",
		val,
	)
}

func (j *jsiiProxy_CfnCluster)SetOrchestrator(val interface{}) {
	if err := j.validateSetOrchestratorParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"orchestrator",
		val,
	)
}

func (j *jsiiProxy_CfnCluster)SetRestrictedInstanceGroups(val interface{}) {
	if err := j.validateSetRestrictedInstanceGroupsParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"restrictedInstanceGroups",
		val,
	)
}

func (j *jsiiProxy_CfnCluster)SetRestrictedInstanceGroupsConfig(val interface{}) {
	if err := j.validateSetRestrictedInstanceGroupsConfigParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"restrictedInstanceGroupsConfig",
		val,
	)
}

func (j *jsiiProxy_CfnCluster)SetTags(val *[]*awscdk.CfnTag) {
	if err := j.validateSetTagsParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"tags",
		val,
	)
}

func (j *jsiiProxy_CfnCluster)SetTieredStorageConfig(val interface{}) {
	if err := j.validateSetTieredStorageConfigParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"tieredStorageConfig",
		val,
	)
}

func (j *jsiiProxy_CfnCluster)SetVpcConfig(val interface{}) {
	if err := j.validateSetVpcConfigParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"vpcConfig",
		val,
	)
}

func CfnCluster_ArnForCluster(resource interfacesawssagemaker.IClusterRef) *string {
	_init_.Initialize()

	if err := validateCfnCluster_ArnForClusterParameters(resource); err != nil {
		panic(err)
	}
	var returns *string

	_jsii_.StaticInvoke(
		"aws-cdk-lib.aws_sagemaker.CfnCluster",
		"arnForCluster",
		[]interface{}{resource},
		&returns,
	)

	return returns
}

// Checks whether the given object is a CfnCluster.
func CfnCluster_IsCfnCluster(x interface{}) *bool {
	_init_.Initialize()

	if err := validateCfnCluster_IsCfnClusterParameters(x); err != nil {
		panic(err)
	}
	var returns *bool

	_jsii_.StaticInvoke(
		"aws-cdk-lib.aws_sagemaker.CfnCluster",
		"isCfnCluster",
		[]interface{}{x},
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
func CfnCluster_IsCfnElement(x interface{}) *bool {
	_init_.Initialize()

	if err := validateCfnCluster_IsCfnElementParameters(x); err != nil {
		panic(err)
	}
	var returns *bool

	_jsii_.StaticInvoke(
		"aws-cdk-lib.aws_sagemaker.CfnCluster",
		"isCfnElement",
		[]interface{}{x},
		&returns,
	)

	return returns
}

// Check whether the given object is a CfnResource.
func CfnCluster_IsCfnResource(x interface{}) *bool {
	_init_.Initialize()

	if err := validateCfnCluster_IsCfnResourceParameters(x); err != nil {
		panic(err)
	}
	var returns *bool

	_jsii_.StaticInvoke(
		"aws-cdk-lib.aws_sagemaker.CfnCluster",
		"isCfnResource",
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
func CfnCluster_IsConstruct(x interface{}) *bool {
	_init_.Initialize()

	if err := validateCfnCluster_IsConstructParameters(x); err != nil {
		panic(err)
	}
	var returns *bool

	_jsii_.StaticInvoke(
		"aws-cdk-lib.aws_sagemaker.CfnCluster",
		"isConstruct",
		[]interface{}{x},
		&returns,
	)

	return returns
}

func CfnCluster_CFN_RESOURCE_TYPE_NAME() *string {
	_init_.Initialize()
	var returns *string
	_jsii_.StaticGet(
		"aws-cdk-lib.aws_sagemaker.CfnCluster",
		"CFN_RESOURCE_TYPE_NAME",
		&returns,
	)
	return returns
}

func (c *jsiiProxy_CfnCluster) AddDeletionOverride(path *string) {
	if err := c.validateAddDeletionOverrideParameters(path); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		c,
		"addDeletionOverride",
		[]interface{}{path},
	)
}

func (c *jsiiProxy_CfnCluster) AddDependency(target awscdk.CfnResource) {
	if err := c.validateAddDependencyParameters(target); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		c,
		"addDependency",
		[]interface{}{target},
	)
}

func (c *jsiiProxy_CfnCluster) AddDependsOn(target awscdk.CfnResource) {
	if err := c.validateAddDependsOnParameters(target); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		c,
		"addDependsOn",
		[]interface{}{target},
	)
}

func (c *jsiiProxy_CfnCluster) AddMetadata(key *string, value interface{}) {
	if err := c.validateAddMetadataParameters(key, value); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		c,
		"addMetadata",
		[]interface{}{key, value},
	)
}

func (c *jsiiProxy_CfnCluster) AddOverride(path *string, value interface{}) {
	if err := c.validateAddOverrideParameters(path, value); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		c,
		"addOverride",
		[]interface{}{path, value},
	)
}

func (c *jsiiProxy_CfnCluster) AddPropertyDeletionOverride(propertyPath *string) {
	if err := c.validateAddPropertyDeletionOverrideParameters(propertyPath); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		c,
		"addPropertyDeletionOverride",
		[]interface{}{propertyPath},
	)
}

func (c *jsiiProxy_CfnCluster) AddPropertyOverride(propertyPath *string, value interface{}) {
	if err := c.validateAddPropertyOverrideParameters(propertyPath, value); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		c,
		"addPropertyOverride",
		[]interface{}{propertyPath, value},
	)
}

func (c *jsiiProxy_CfnCluster) AddResourceDependency(target awscdk.CfnResource, reason *string) {
	if err := c.validateAddResourceDependencyParameters(target); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		c,
		"addResourceDependency",
		[]interface{}{target, reason},
	)
}

func (c *jsiiProxy_CfnCluster) ApplyCrossStackReferenceStrength(strength awscdk.ReferenceStrength) {
	if err := c.validateApplyCrossStackReferenceStrengthParameters(strength); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		c,
		"applyCrossStackReferenceStrength",
		[]interface{}{strength},
	)
}

func (c *jsiiProxy_CfnCluster) ApplyRemovalPolicy(policy awscdk.RemovalPolicy, options *awscdk.RemovalPolicyOptions) {
	if err := c.validateApplyRemovalPolicyParameters(options); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		c,
		"applyRemovalPolicy",
		[]interface{}{policy, options},
	)
}

func (c *jsiiProxy_CfnCluster) CfnPropertyName(cdkPropertyName *string) *string {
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

func (c *jsiiProxy_CfnCluster) GetAtt(attributeName *string, typeHint awscdk.ResolutionTypeHint) awscdk.Reference {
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

func (c *jsiiProxy_CfnCluster) GetMetadata(key *string) interface{} {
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

func (c *jsiiProxy_CfnCluster) Inspect(inspector awscdk.TreeInspector) {
	if err := c.validateInspectParameters(inspector); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		c,
		"inspect",
		[]interface{}{inspector},
	)
}

func (c *jsiiProxy_CfnCluster) ObtainDependencies() *[]interface{} {
	var returns *[]interface{}

	_jsii_.Invoke(
		c,
		"obtainDependencies",
		nil, // no parameters
		&returns,
	)

	return returns
}

func (c *jsiiProxy_CfnCluster) OverrideLogicalId(newLogicalId *string) {
	if err := c.validateOverrideLogicalIdParameters(newLogicalId); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		c,
		"overrideLogicalId",
		[]interface{}{newLogicalId},
	)
}

func (c *jsiiProxy_CfnCluster) RemoveDependency(target awscdk.CfnResource) {
	if err := c.validateRemoveDependencyParameters(target); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		c,
		"removeDependency",
		[]interface{}{target},
	)
}

func (c *jsiiProxy_CfnCluster) RemoveResourceDependency(target awscdk.CfnResource) {
	if err := c.validateRemoveResourceDependencyParameters(target); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		c,
		"removeResourceDependency",
		[]interface{}{target},
	)
}

func (c *jsiiProxy_CfnCluster) RenderProperties(props *map[string]interface{}) *map[string]interface{} {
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

func (c *jsiiProxy_CfnCluster) ReplaceDependency(target awscdk.CfnResource, newTarget awscdk.CfnResource) {
	if err := c.validateReplaceDependencyParameters(target, newTarget); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		c,
		"replaceDependency",
		[]interface{}{target, newTarget},
	)
}

func (c *jsiiProxy_CfnCluster) ShouldSynthesize() *bool {
	var returns *bool

	_jsii_.Invoke(
		c,
		"shouldSynthesize",
		nil, // no parameters
		&returns,
	)

	return returns
}

func (c *jsiiProxy_CfnCluster) ToString() *string {
	var returns *string

	_jsii_.Invoke(
		c,
		"toString",
		nil, // no parameters
		&returns,
	)

	return returns
}

func (c *jsiiProxy_CfnCluster) ValidateProperties(_properties interface{}) {
	if err := c.validateValidatePropertiesParameters(_properties); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		c,
		"validateProperties",
		[]interface{}{_properties},
	)
}

func (c *jsiiProxy_CfnCluster) With(mixins ...constructs.IMixin) constructs.IConstruct {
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

