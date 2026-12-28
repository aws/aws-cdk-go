package awsdlm

import (
	_init_ "github.com/aws/aws-cdk-go/awscdk/v2/jsii"
	_jsii_ "github.com/aws/jsii-runtime-go/runtime"

	"github.com/aws/aws-cdk-go/awscdk/v2"
	"github.com/aws/aws-cdk-go/awscdk/v2/awsdlm/internal"
	"github.com/aws/aws-cdk-go/awscdk/v2/interfaces"
	"github.com/aws/aws-cdk-go/awscdk/v2/interfaces/interfacesawsdlm"
	"github.com/aws/constructs-go/constructs/v10"
)

// Specifies a lifecycle policy, which is used to automate operations on Amazon EBS resources.
//
// The properties are required when you add a lifecycle policy and optional when you update a lifecycle policy.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import "github.com/aws/aws-cdk-go/awscdk"
//
//   cfnLifecyclePolicy := awscdk.Aws_dlm.NewCfnLifecyclePolicy(this, jsii.String("MyCfnLifecyclePolicy"), &CfnLifecyclePolicyProps{
//   	CopyTags: jsii.Boolean(false),
//   	CreateInterval: jsii.Number(123),
//   	CrossRegionCopyConfiguration: &CrossRegionCopyConfigurationProperty{
//   		CopyInterval: &CopyIntervalProperty{
//   			Interval: jsii.Number(123),
//   			IntervalUnit: jsii.String("intervalUnit"),
//   		},
//   		Destinations: &[]interface{}{
//   			&CrossRegionCopyTargetProperty{
//   				TargetRegion: jsii.String("targetRegion"),
//   			},
//   		},
//   	},
//   	CrossRegionCopyTargets: &[]interface{}{
//   		&CrossRegionCopyTargetProperty{
//   			TargetRegion: jsii.String("targetRegion"),
//   		},
//   	},
//   	DefaultPolicy: jsii.String("defaultPolicy"),
//   	Description: jsii.String("description"),
//   	Exclusions: &ExclusionsProperty{
//   		ExcludeBootVolumes: jsii.Boolean(false),
//   		ExcludeTags: &[]interface{}{
//   			&CfnTag{
//   				Key: jsii.String("key"),
//   				Value: jsii.String("value"),
//   			},
//   		},
//   		ExcludeVolumeTypes: &[]*string{
//   			jsii.String("excludeVolumeTypes"),
//   		},
//   	},
//   	ExecutionRoleArn: jsii.String("executionRoleArn"),
//   	ExtendDeletion: jsii.Boolean(false),
//   	PolicyClass: jsii.String("policyClass"),
//   	PolicyDetails: &PolicyDetailsProperty{
//   		Actions: &[]interface{}{
//   			&ActionProperty{
//   				CrossRegionCopy: &[]interface{}{
//   					&CrossRegionCopyActionProperty{
//   						EncryptionConfiguration: &EncryptionConfigurationProperty{
//   							Encrypted: jsii.Boolean(false),
//
//   							// the properties below are optional
//   							CmkArn: jsii.String("cmkArn"),
//   						},
//   						Target: jsii.String("target"),
//
//   						// the properties below are optional
//   						RetainRule: &CrossRegionCopyRetainRuleProperty{
//   							Interval: jsii.Number(123),
//   							IntervalUnit: jsii.String("intervalUnit"),
//   						},
//   					},
//   				},
//   				Name: jsii.String("name"),
//   			},
//   		},
//   		CopyTags: jsii.Boolean(false),
//   		CreateInterval: jsii.Number(123),
//   		CrossRegionCopyConfiguration: &CrossRegionCopyConfigurationProperty{
//   			CopyInterval: &CopyIntervalProperty{
//   				Interval: jsii.Number(123),
//   				IntervalUnit: jsii.String("intervalUnit"),
//   			},
//   			Destinations: &[]interface{}{
//   				&CrossRegionCopyTargetProperty{
//   					TargetRegion: jsii.String("targetRegion"),
//   				},
//   			},
//   		},
//   		CrossRegionCopyTargets: &[]interface{}{
//   			&CrossRegionCopyTargetProperty{
//   				TargetRegion: jsii.String("targetRegion"),
//   			},
//   		},
//   		EventSource: &EventSourceProperty{
//   			Type: jsii.String("type"),
//
//   			// the properties below are optional
//   			Parameters: &EventParametersProperty{
//   				EventType: jsii.String("eventType"),
//   				SnapshotOwner: &[]*string{
//   					jsii.String("snapshotOwner"),
//   				},
//
//   				// the properties below are optional
//   				DescriptionRegex: jsii.String("descriptionRegex"),
//   			},
//   		},
//   		Exclusions: &ExclusionsProperty{
//   			ExcludeBootVolumes: jsii.Boolean(false),
//   			ExcludeTags: &[]interface{}{
//   				&CfnTag{
//   					Key: jsii.String("key"),
//   					Value: jsii.String("value"),
//   				},
//   			},
//   			ExcludeVolumeTypes: &[]*string{
//   				jsii.String("excludeVolumeTypes"),
//   			},
//   		},
//   		ExtendDeletion: jsii.Boolean(false),
//   		Parameters: &ParametersProperty{
//   			ExcludeBootVolume: jsii.Boolean(false),
//   			ExcludeDataVolumeTags: &[]interface{}{
//   				&CfnTag{
//   					Key: jsii.String("key"),
//   					Value: jsii.String("value"),
//   				},
//   			},
//   			NoReboot: jsii.Boolean(false),
//   		},
//   		PolicyLanguage: jsii.String("policyLanguage"),
//   		PolicyType: jsii.String("policyType"),
//   		ResourceLocations: &[]*string{
//   			jsii.String("resourceLocations"),
//   		},
//   		ResourceType: jsii.String("resourceType"),
//   		ResourceTypes: &[]*string{
//   			jsii.String("resourceTypes"),
//   		},
//   		RetainInterval: jsii.Number(123),
//   		Schedules: &[]interface{}{
//   			&ScheduleProperty{
//   				ArchiveRule: &ArchiveRuleProperty{
//   					RetainRule: &ArchiveRetainRuleProperty{
//   						RetentionArchiveTier: &RetentionArchiveTierProperty{
//   							Count: jsii.Number(123),
//   							Interval: jsii.Number(123),
//   							IntervalUnit: jsii.String("intervalUnit"),
//   						},
//   					},
//   				},
//   				CopyTags: jsii.Boolean(false),
//   				CreateRule: &CreateRuleProperty{
//   					CronExpression: jsii.String("cronExpression"),
//   					Interval: jsii.Number(123),
//   					IntervalUnit: jsii.String("intervalUnit"),
//   					Location: jsii.String("location"),
//   					Scripts: &[]interface{}{
//   						&ScriptProperty{
//   							ExecuteOperationOnScriptFailure: jsii.Boolean(false),
//   							ExecutionHandler: jsii.String("executionHandler"),
//   							ExecutionHandlerService: jsii.String("executionHandlerService"),
//   							ExecutionTimeout: jsii.Number(123),
//   							MaximumRetryCount: jsii.Number(123),
//   							Stages: &[]*string{
//   								jsii.String("stages"),
//   							},
//   						},
//   					},
//   					Times: &[]*string{
//   						jsii.String("times"),
//   					},
//   				},
//   				CrossRegionCopyRules: &[]interface{}{
//   					&CrossRegionCopyRuleProperty{
//   						Encrypted: jsii.Boolean(false),
//
//   						// the properties below are optional
//   						CmkArn: jsii.String("cmkArn"),
//   						CopyTags: jsii.Boolean(false),
//   						DeprecateRule: &CrossRegionCopyDeprecateRuleProperty{
//   							Interval: jsii.Number(123),
//   							IntervalUnit: jsii.String("intervalUnit"),
//   						},
//   						RetainRule: &CrossRegionCopyRetainRuleProperty{
//   							Interval: jsii.Number(123),
//   							IntervalUnit: jsii.String("intervalUnit"),
//   						},
//   						Target: jsii.String("target"),
//   						TargetRegion: jsii.String("targetRegion"),
//   					},
//   				},
//   				DeprecateRule: &DeprecateRuleProperty{
//   					Count: jsii.Number(123),
//   					Interval: jsii.Number(123),
//   					IntervalUnit: jsii.String("intervalUnit"),
//   				},
//   				FastRestoreRule: &FastRestoreRuleProperty{
//   					AvailabilityZoneIds: &[]*string{
//   						jsii.String("availabilityZoneIds"),
//   					},
//   					AvailabilityZones: &[]*string{
//   						jsii.String("availabilityZones"),
//   					},
//   					Count: jsii.Number(123),
//   					Interval: jsii.Number(123),
//   					IntervalUnit: jsii.String("intervalUnit"),
//   				},
//   				Name: jsii.String("name"),
//   				RetainRule: &RetainRuleProperty{
//   					Count: jsii.Number(123),
//   					Interval: jsii.Number(123),
//   					IntervalUnit: jsii.String("intervalUnit"),
//   				},
//   				ShareRules: &[]interface{}{
//   					&ShareRuleProperty{
//   						TargetAccounts: &[]*string{
//   							jsii.String("targetAccounts"),
//   						},
//   						UnshareInterval: jsii.Number(123),
//   						UnshareIntervalUnit: jsii.String("unshareIntervalUnit"),
//   					},
//   				},
//   				TagsToAdd: &[]interface{}{
//   					&CfnTag{
//   						Key: jsii.String("key"),
//   						Value: jsii.String("value"),
//   					},
//   				},
//   				VariableTags: &[]interface{}{
//   					&CfnTag{
//   						Key: jsii.String("key"),
//   						Value: jsii.String("value"),
//   					},
//   				},
//   			},
//   		},
//   		TargetTags: &[]interface{}{
//   			&CfnTag{
//   				Key: jsii.String("key"),
//   				Value: jsii.String("value"),
//   			},
//   		},
//   	},
//   	RetainInterval: jsii.Number(123),
//   	State: jsii.String("state"),
//   	Tags: &[]CfnTag{
//   		&CfnTag{
//   			Key: jsii.String("key"),
//   			Value: jsii.String("value"),
//   		},
//   	},
//   })
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-dlm-lifecyclepolicy.html
//
type CfnLifecyclePolicy interface {
	awscdk.CfnResource
	awscdk.IInspectable
	interfacesawsdlm.ILifecyclePolicyRef
	awscdk.ITaggable
	// The Amazon Resource Name (ARN) of the lifecycle policy.
	AttrArn() *string
	// **[Multi-Availability Zone policies only]** Cross-Region copy configuration.
	//
	// Both `CopyInterval` and `Destinations` are required when set. Specify `{}` to disable cross-Region copying; omit to keep the current setting.
	AttrPolicyDetailsCrossRegionCopyConfiguration() awscdk.IResolvable
	// **[Multi-Availability Zone policies only]** Specifies how often the policy copies snapshots to the destination Regions.
	AttrPolicyDetailsCrossRegionCopyConfigurationCopyInterval() awscdk.IResolvable
	// The interval between cross-Region copies.
	//
	// The minimum is 1.
	AttrPolicyDetailsCrossRegionCopyConfigurationCopyIntervalInterval() *float64
	// The unit of time in which to measure the **Interval**.
	//
	// For example, to copy snapshots every 4 hours, specify `Interval=4` and `IntervalUnit=HOURS`.
	AttrPolicyDetailsCrossRegionCopyConfigurationCopyIntervalIntervalUnit() *string
	// The destination Regions for the snapshot copies.
	//
	// You can specify up to 3 destination Regions. Each Region can be specified only once.
	AttrPolicyDetailsCrossRegionCopyConfigurationDestinations() awscdk.IResolvable
	// The identifier of the lifecycle policy.
	AttrPolicyId() *string
	// Options for this resource, such as condition, update policy etc.
	CfnOptions() awscdk.ICfnResourceOptions
	CfnProperties() *map[string]interface{}
	CfnPropertyNames() *map[string]*string
	// AWS resource type.
	CfnResourceType() *string
	// *[Default policies only]* Indicates whether the policy should copy tags from the source resource to the snapshot or AMI.
	CopyTags() interface{}
	SetCopyTags(val interface{})
	// *[Default policies only]* Specifies how often the policy should run and create snapshots or AMIs.
	CreateInterval() *float64
	SetCreateInterval(val *float64)
	// Returns: the stack trace of the point where this Resource was created from, sourced
	// from the +metadata+ entry typed +aws:cdk:logicalId+, and with the bottom-most
	// node +internal+ entries filtered.
	CreationStack() *[]*string
	// **[Multi-Availability Zone policies only]** Cross-Region copy configuration.
	CrossRegionCopyConfiguration() interface{}
	SetCrossRegionCopyConfiguration(val interface{})
	// *[Default policies only]* Specifies destination Regions for snapshot or AMI copies.
	CrossRegionCopyTargets() interface{}
	SetCrossRegionCopyTargets(val interface{})
	// *[Default policies only]* Specify the type of default policy to create.
	DefaultPolicy() *string
	SetDefaultPolicy(val *string)
	// A description of the lifecycle policy.
	Description() *string
	SetDescription(val *string)
	Env() *interfaces.ResourceEnvironment
	// *[Default policies only]* Specifies exclusion parameters for volumes or instances for which you do not want to create snapshots or AMIs.
	Exclusions() interface{}
	SetExclusions(val interface{})
	// The Amazon Resource Name (ARN) of the IAM role used to run the operations specified by the lifecycle policy.
	ExecutionRoleArn() *string
	SetExecutionRoleArn(val *string)
	// *[Default policies only]* Defines the snapshot or AMI retention behavior for the policy if the source volume or instance is deleted, or if the policy enters the error, disabled, or deleted state.
	ExtendDeletion() interface{}
	SetExtendDeletion(val interface{})
	// A reference to a LifecyclePolicy resource.
	LifecyclePolicyRef() *interfacesawsdlm.LifecyclePolicyReference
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
	// The policy classification.
	//
	// Currently supported values:.
	PolicyClass() *string
	SetPolicyClass(val *string)
	// The configuration details of the lifecycle policy.
	PolicyDetails() interface{}
	SetPolicyDetails(val interface{})
	// Return a string that will be resolved to a CloudFormation `{ Ref }` for this element.
	//
	// If, by any chance, the intrinsic reference of a resource is not a string, you could
	// coerce it to an IResolvable through `Lazy.any({ produce: resource.ref })`.
	Ref() *string
	// *[Default policies only]* Specifies how long the policy should retain snapshots or AMIs before deleting them.
	RetainInterval() *float64
	SetRetainInterval(val *float64)
	// The stack in which this element is defined.
	//
	// CfnElements must be defined within a stack scope (directly or indirectly).
	Stack() awscdk.Stack
	// The activation state of the lifecycle policy.
	State() *string
	SetState(val *string)
	// Tag Manager which manages the tags for this resource.
	Tags() awscdk.TagManager
	// The tags to apply to the lifecycle policy during creation.
	TagsRaw() *[]*awscdk.CfnTag
	SetTagsRaw(val *[]*awscdk.CfnTag)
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

// The jsii proxy struct for CfnLifecyclePolicy
type jsiiProxy_CfnLifecyclePolicy struct {
	internal.Type__awscdkCfnResource
	internal.Type__awscdkIInspectable
	internal.Type__interfacesawsdlmILifecyclePolicyRef
	internal.Type__awscdkITaggable
}

func (j *jsiiProxy_CfnLifecyclePolicy) AttrArn() *string {
	var returns *string
	_jsii_.Get(
		j,
		"attrArn",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_CfnLifecyclePolicy) AttrPolicyDetailsCrossRegionCopyConfiguration() awscdk.IResolvable {
	var returns awscdk.IResolvable
	_jsii_.Get(
		j,
		"attrPolicyDetailsCrossRegionCopyConfiguration",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_CfnLifecyclePolicy) AttrPolicyDetailsCrossRegionCopyConfigurationCopyInterval() awscdk.IResolvable {
	var returns awscdk.IResolvable
	_jsii_.Get(
		j,
		"attrPolicyDetailsCrossRegionCopyConfigurationCopyInterval",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_CfnLifecyclePolicy) AttrPolicyDetailsCrossRegionCopyConfigurationCopyIntervalInterval() *float64 {
	var returns *float64
	_jsii_.Get(
		j,
		"attrPolicyDetailsCrossRegionCopyConfigurationCopyIntervalInterval",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_CfnLifecyclePolicy) AttrPolicyDetailsCrossRegionCopyConfigurationCopyIntervalIntervalUnit() *string {
	var returns *string
	_jsii_.Get(
		j,
		"attrPolicyDetailsCrossRegionCopyConfigurationCopyIntervalIntervalUnit",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_CfnLifecyclePolicy) AttrPolicyDetailsCrossRegionCopyConfigurationDestinations() awscdk.IResolvable {
	var returns awscdk.IResolvable
	_jsii_.Get(
		j,
		"attrPolicyDetailsCrossRegionCopyConfigurationDestinations",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_CfnLifecyclePolicy) AttrPolicyId() *string {
	var returns *string
	_jsii_.Get(
		j,
		"attrPolicyId",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_CfnLifecyclePolicy) CfnOptions() awscdk.ICfnResourceOptions {
	var returns awscdk.ICfnResourceOptions
	_jsii_.Get(
		j,
		"cfnOptions",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_CfnLifecyclePolicy) CfnProperties() *map[string]interface{} {
	var returns *map[string]interface{}
	_jsii_.Get(
		j,
		"cfnProperties",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_CfnLifecyclePolicy) CfnPropertyNames() *map[string]*string {
	var returns *map[string]*string
	_jsii_.Get(
		j,
		"cfnPropertyNames",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_CfnLifecyclePolicy) CfnResourceType() *string {
	var returns *string
	_jsii_.Get(
		j,
		"cfnResourceType",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_CfnLifecyclePolicy) CopyTags() interface{} {
	var returns interface{}
	_jsii_.Get(
		j,
		"copyTags",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_CfnLifecyclePolicy) CreateInterval() *float64 {
	var returns *float64
	_jsii_.Get(
		j,
		"createInterval",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_CfnLifecyclePolicy) CreationStack() *[]*string {
	var returns *[]*string
	_jsii_.Get(
		j,
		"creationStack",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_CfnLifecyclePolicy) CrossRegionCopyConfiguration() interface{} {
	var returns interface{}
	_jsii_.Get(
		j,
		"crossRegionCopyConfiguration",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_CfnLifecyclePolicy) CrossRegionCopyTargets() interface{} {
	var returns interface{}
	_jsii_.Get(
		j,
		"crossRegionCopyTargets",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_CfnLifecyclePolicy) DefaultPolicy() *string {
	var returns *string
	_jsii_.Get(
		j,
		"defaultPolicy",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_CfnLifecyclePolicy) Description() *string {
	var returns *string
	_jsii_.Get(
		j,
		"description",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_CfnLifecyclePolicy) Env() *interfaces.ResourceEnvironment {
	var returns *interfaces.ResourceEnvironment
	_jsii_.Get(
		j,
		"env",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_CfnLifecyclePolicy) Exclusions() interface{} {
	var returns interface{}
	_jsii_.Get(
		j,
		"exclusions",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_CfnLifecyclePolicy) ExecutionRoleArn() *string {
	var returns *string
	_jsii_.Get(
		j,
		"executionRoleArn",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_CfnLifecyclePolicy) ExtendDeletion() interface{} {
	var returns interface{}
	_jsii_.Get(
		j,
		"extendDeletion",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_CfnLifecyclePolicy) LifecyclePolicyRef() *interfacesawsdlm.LifecyclePolicyReference {
	var returns *interfacesawsdlm.LifecyclePolicyReference
	_jsii_.Get(
		j,
		"lifecyclePolicyRef",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_CfnLifecyclePolicy) LogicalId() *string {
	var returns *string
	_jsii_.Get(
		j,
		"logicalId",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_CfnLifecyclePolicy) Node() constructs.Node {
	var returns constructs.Node
	_jsii_.Get(
		j,
		"node",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_CfnLifecyclePolicy) PolicyClass() *string {
	var returns *string
	_jsii_.Get(
		j,
		"policyClass",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_CfnLifecyclePolicy) PolicyDetails() interface{} {
	var returns interface{}
	_jsii_.Get(
		j,
		"policyDetails",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_CfnLifecyclePolicy) Ref() *string {
	var returns *string
	_jsii_.Get(
		j,
		"ref",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_CfnLifecyclePolicy) RetainInterval() *float64 {
	var returns *float64
	_jsii_.Get(
		j,
		"retainInterval",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_CfnLifecyclePolicy) Stack() awscdk.Stack {
	var returns awscdk.Stack
	_jsii_.Get(
		j,
		"stack",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_CfnLifecyclePolicy) State() *string {
	var returns *string
	_jsii_.Get(
		j,
		"state",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_CfnLifecyclePolicy) Tags() awscdk.TagManager {
	var returns awscdk.TagManager
	_jsii_.Get(
		j,
		"tags",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_CfnLifecyclePolicy) TagsRaw() *[]*awscdk.CfnTag {
	var returns *[]*awscdk.CfnTag
	_jsii_.Get(
		j,
		"tagsRaw",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_CfnLifecyclePolicy) UpdatedProperites() *map[string]interface{} {
	var returns *map[string]interface{}
	_jsii_.Get(
		j,
		"updatedProperites",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_CfnLifecyclePolicy) UpdatedProperties() *map[string]interface{} {
	var returns *map[string]interface{}
	_jsii_.Get(
		j,
		"updatedProperties",
		&returns,
	)
	return returns
}


// Create a new `AWS::DLM::LifecyclePolicy`.
func NewCfnLifecyclePolicy(scope constructs.Construct, id *string, props *CfnLifecyclePolicyProps) CfnLifecyclePolicy {
	_init_.Initialize()

	if err := validateNewCfnLifecyclePolicyParameters(scope, id, props); err != nil {
		panic(err)
	}
	j := jsiiProxy_CfnLifecyclePolicy{}

	_jsii_.Create(
		"aws-cdk-lib.aws_dlm.CfnLifecyclePolicy",
		[]interface{}{scope, id, props},
		&j,
	)

	return &j
}

// Create a new `AWS::DLM::LifecyclePolicy`.
func NewCfnLifecyclePolicy_Override(c CfnLifecyclePolicy, scope constructs.Construct, id *string, props *CfnLifecyclePolicyProps) {
	_init_.Initialize()

	_jsii_.Create(
		"aws-cdk-lib.aws_dlm.CfnLifecyclePolicy",
		[]interface{}{scope, id, props},
		c,
	)
}

func (j *jsiiProxy_CfnLifecyclePolicy)SetCopyTags(val interface{}) {
	if err := j.validateSetCopyTagsParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"copyTags",
		val,
	)
}

func (j *jsiiProxy_CfnLifecyclePolicy)SetCreateInterval(val *float64) {
	_jsii_.Set(
		j,
		"createInterval",
		val,
	)
}

func (j *jsiiProxy_CfnLifecyclePolicy)SetCrossRegionCopyConfiguration(val interface{}) {
	if err := j.validateSetCrossRegionCopyConfigurationParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"crossRegionCopyConfiguration",
		val,
	)
}

func (j *jsiiProxy_CfnLifecyclePolicy)SetCrossRegionCopyTargets(val interface{}) {
	if err := j.validateSetCrossRegionCopyTargetsParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"crossRegionCopyTargets",
		val,
	)
}

func (j *jsiiProxy_CfnLifecyclePolicy)SetDefaultPolicy(val *string) {
	_jsii_.Set(
		j,
		"defaultPolicy",
		val,
	)
}

func (j *jsiiProxy_CfnLifecyclePolicy)SetDescription(val *string) {
	_jsii_.Set(
		j,
		"description",
		val,
	)
}

func (j *jsiiProxy_CfnLifecyclePolicy)SetExclusions(val interface{}) {
	if err := j.validateSetExclusionsParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"exclusions",
		val,
	)
}

func (j *jsiiProxy_CfnLifecyclePolicy)SetExecutionRoleArn(val *string) {
	_jsii_.Set(
		j,
		"executionRoleArn",
		val,
	)
}

func (j *jsiiProxy_CfnLifecyclePolicy)SetExtendDeletion(val interface{}) {
	if err := j.validateSetExtendDeletionParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"extendDeletion",
		val,
	)
}

func (j *jsiiProxy_CfnLifecyclePolicy)SetPolicyClass(val *string) {
	_jsii_.Set(
		j,
		"policyClass",
		val,
	)
}

func (j *jsiiProxy_CfnLifecyclePolicy)SetPolicyDetails(val interface{}) {
	if err := j.validateSetPolicyDetailsParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"policyDetails",
		val,
	)
}

func (j *jsiiProxy_CfnLifecyclePolicy)SetRetainInterval(val *float64) {
	_jsii_.Set(
		j,
		"retainInterval",
		val,
	)
}

func (j *jsiiProxy_CfnLifecyclePolicy)SetState(val *string) {
	_jsii_.Set(
		j,
		"state",
		val,
	)
}

func (j *jsiiProxy_CfnLifecyclePolicy)SetTagsRaw(val *[]*awscdk.CfnTag) {
	if err := j.validateSetTagsRawParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"tagsRaw",
		val,
	)
}

func CfnLifecyclePolicy_ArnForLifecyclePolicy(resource interfacesawsdlm.ILifecyclePolicyRef) *string {
	_init_.Initialize()

	if err := validateCfnLifecyclePolicy_ArnForLifecyclePolicyParameters(resource); err != nil {
		panic(err)
	}
	var returns *string

	_jsii_.StaticInvoke(
		"aws-cdk-lib.aws_dlm.CfnLifecyclePolicy",
		"arnForLifecyclePolicy",
		[]interface{}{resource},
		&returns,
	)

	return returns
}

// Creates a new ILifecyclePolicyRef from an ARN.
func CfnLifecyclePolicy_FromLifecyclePolicyArn(scope constructs.Construct, id *string, arn *string) interfacesawsdlm.ILifecyclePolicyRef {
	_init_.Initialize()

	if err := validateCfnLifecyclePolicy_FromLifecyclePolicyArnParameters(scope, id, arn); err != nil {
		panic(err)
	}
	var returns interfacesawsdlm.ILifecyclePolicyRef

	_jsii_.StaticInvoke(
		"aws-cdk-lib.aws_dlm.CfnLifecyclePolicy",
		"fromLifecyclePolicyArn",
		[]interface{}{scope, id, arn},
		&returns,
	)

	return returns
}

// Creates a new ILifecyclePolicyRef from a policyId.
func CfnLifecyclePolicy_FromPolicyId(scope constructs.Construct, id *string, policyId *string) interfacesawsdlm.ILifecyclePolicyRef {
	_init_.Initialize()

	if err := validateCfnLifecyclePolicy_FromPolicyIdParameters(scope, id, policyId); err != nil {
		panic(err)
	}
	var returns interfacesawsdlm.ILifecyclePolicyRef

	_jsii_.StaticInvoke(
		"aws-cdk-lib.aws_dlm.CfnLifecyclePolicy",
		"fromPolicyId",
		[]interface{}{scope, id, policyId},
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
func CfnLifecyclePolicy_IsCfnElement(x interface{}) *bool {
	_init_.Initialize()

	if err := validateCfnLifecyclePolicy_IsCfnElementParameters(x); err != nil {
		panic(err)
	}
	var returns *bool

	_jsii_.StaticInvoke(
		"aws-cdk-lib.aws_dlm.CfnLifecyclePolicy",
		"isCfnElement",
		[]interface{}{x},
		&returns,
	)

	return returns
}

// Checks whether the given object is a CfnLifecyclePolicy.
func CfnLifecyclePolicy_IsCfnLifecyclePolicy(x interface{}) *bool {
	_init_.Initialize()

	if err := validateCfnLifecyclePolicy_IsCfnLifecyclePolicyParameters(x); err != nil {
		panic(err)
	}
	var returns *bool

	_jsii_.StaticInvoke(
		"aws-cdk-lib.aws_dlm.CfnLifecyclePolicy",
		"isCfnLifecyclePolicy",
		[]interface{}{x},
		&returns,
	)

	return returns
}

// Check whether the given object is a CfnResource.
func CfnLifecyclePolicy_IsCfnResource(x interface{}) *bool {
	_init_.Initialize()

	if err := validateCfnLifecyclePolicy_IsCfnResourceParameters(x); err != nil {
		panic(err)
	}
	var returns *bool

	_jsii_.StaticInvoke(
		"aws-cdk-lib.aws_dlm.CfnLifecyclePolicy",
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
func CfnLifecyclePolicy_IsConstruct(x interface{}) *bool {
	_init_.Initialize()

	if err := validateCfnLifecyclePolicy_IsConstructParameters(x); err != nil {
		panic(err)
	}
	var returns *bool

	_jsii_.StaticInvoke(
		"aws-cdk-lib.aws_dlm.CfnLifecyclePolicy",
		"isConstruct",
		[]interface{}{x},
		&returns,
	)

	return returns
}

func CfnLifecyclePolicy_CFN_RESOURCE_TYPE_NAME() *string {
	_init_.Initialize()
	var returns *string
	_jsii_.StaticGet(
		"aws-cdk-lib.aws_dlm.CfnLifecyclePolicy",
		"CFN_RESOURCE_TYPE_NAME",
		&returns,
	)
	return returns
}

func (c *jsiiProxy_CfnLifecyclePolicy) AddDeletionOverride(path *string) {
	if err := c.validateAddDeletionOverrideParameters(path); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		c,
		"addDeletionOverride",
		[]interface{}{path},
	)
}

func (c *jsiiProxy_CfnLifecyclePolicy) AddDependency(target awscdk.CfnResource) {
	if err := c.validateAddDependencyParameters(target); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		c,
		"addDependency",
		[]interface{}{target},
	)
}

func (c *jsiiProxy_CfnLifecyclePolicy) AddDependsOn(target awscdk.CfnResource) {
	if err := c.validateAddDependsOnParameters(target); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		c,
		"addDependsOn",
		[]interface{}{target},
	)
}

func (c *jsiiProxy_CfnLifecyclePolicy) AddMetadata(key *string, value interface{}) {
	if err := c.validateAddMetadataParameters(key, value); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		c,
		"addMetadata",
		[]interface{}{key, value},
	)
}

func (c *jsiiProxy_CfnLifecyclePolicy) AddOverride(path *string, value interface{}) {
	if err := c.validateAddOverrideParameters(path, value); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		c,
		"addOverride",
		[]interface{}{path, value},
	)
}

func (c *jsiiProxy_CfnLifecyclePolicy) AddPropertyDeletionOverride(propertyPath *string) {
	if err := c.validateAddPropertyDeletionOverrideParameters(propertyPath); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		c,
		"addPropertyDeletionOverride",
		[]interface{}{propertyPath},
	)
}

func (c *jsiiProxy_CfnLifecyclePolicy) AddPropertyOverride(propertyPath *string, value interface{}) {
	if err := c.validateAddPropertyOverrideParameters(propertyPath, value); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		c,
		"addPropertyOverride",
		[]interface{}{propertyPath, value},
	)
}

func (c *jsiiProxy_CfnLifecyclePolicy) AddResourceDependency(target awscdk.CfnResource, reason *string) {
	if err := c.validateAddResourceDependencyParameters(target); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		c,
		"addResourceDependency",
		[]interface{}{target, reason},
	)
}

func (c *jsiiProxy_CfnLifecyclePolicy) ApplyCrossStackReferenceStrength(strength awscdk.ReferenceStrength) {
	if err := c.validateApplyCrossStackReferenceStrengthParameters(strength); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		c,
		"applyCrossStackReferenceStrength",
		[]interface{}{strength},
	)
}

func (c *jsiiProxy_CfnLifecyclePolicy) ApplyRemovalPolicy(policy awscdk.RemovalPolicy, options *awscdk.RemovalPolicyOptions) {
	if err := c.validateApplyRemovalPolicyParameters(options); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		c,
		"applyRemovalPolicy",
		[]interface{}{policy, options},
	)
}

func (c *jsiiProxy_CfnLifecyclePolicy) CfnPropertyName(cdkPropertyName *string) *string {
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

func (c *jsiiProxy_CfnLifecyclePolicy) GetAtt(attributeName *string, typeHint awscdk.ResolutionTypeHint) awscdk.Reference {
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

func (c *jsiiProxy_CfnLifecyclePolicy) GetMetadata(key *string) interface{} {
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

func (c *jsiiProxy_CfnLifecyclePolicy) Inspect(inspector awscdk.TreeInspector) {
	if err := c.validateInspectParameters(inspector); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		c,
		"inspect",
		[]interface{}{inspector},
	)
}

func (c *jsiiProxy_CfnLifecyclePolicy) ObtainDependencies() *[]interface{} {
	var returns *[]interface{}

	_jsii_.Invoke(
		c,
		"obtainDependencies",
		nil, // no parameters
		&returns,
	)

	return returns
}

func (c *jsiiProxy_CfnLifecyclePolicy) OverrideLogicalId(newLogicalId *string) {
	if err := c.validateOverrideLogicalIdParameters(newLogicalId); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		c,
		"overrideLogicalId",
		[]interface{}{newLogicalId},
	)
}

func (c *jsiiProxy_CfnLifecyclePolicy) RemoveDependency(target awscdk.CfnResource) {
	if err := c.validateRemoveDependencyParameters(target); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		c,
		"removeDependency",
		[]interface{}{target},
	)
}

func (c *jsiiProxy_CfnLifecyclePolicy) RemoveResourceDependency(target awscdk.CfnResource) {
	if err := c.validateRemoveResourceDependencyParameters(target); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		c,
		"removeResourceDependency",
		[]interface{}{target},
	)
}

func (c *jsiiProxy_CfnLifecyclePolicy) RenderProperties(props *map[string]interface{}) *map[string]interface{} {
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

func (c *jsiiProxy_CfnLifecyclePolicy) ReplaceDependency(target awscdk.CfnResource, newTarget awscdk.CfnResource) {
	if err := c.validateReplaceDependencyParameters(target, newTarget); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		c,
		"replaceDependency",
		[]interface{}{target, newTarget},
	)
}

func (c *jsiiProxy_CfnLifecyclePolicy) ShouldSynthesize() *bool {
	var returns *bool

	_jsii_.Invoke(
		c,
		"shouldSynthesize",
		nil, // no parameters
		&returns,
	)

	return returns
}

func (c *jsiiProxy_CfnLifecyclePolicy) ToString() *string {
	var returns *string

	_jsii_.Invoke(
		c,
		"toString",
		nil, // no parameters
		&returns,
	)

	return returns
}

func (c *jsiiProxy_CfnLifecyclePolicy) ValidateProperties(_properties interface{}) {
	if err := c.validateValidatePropertiesParameters(_properties); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		c,
		"validateProperties",
		[]interface{}{_properties},
	)
}

func (c *jsiiProxy_CfnLifecyclePolicy) With(mixins ...constructs.IMixin) constructs.IConstruct {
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

