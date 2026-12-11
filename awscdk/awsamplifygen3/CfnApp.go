package awsamplifygen3

import (
	_init_ "github.com/aws/aws-cdk-go/awscdk/v2/jsii"
	_jsii_ "github.com/aws/jsii-runtime-go/runtime"

	"github.com/aws/aws-cdk-go/awscdk/v2"
	"github.com/aws/aws-cdk-go/awscdk/v2/awsamplifygen3/internal"
	"github.com/aws/aws-cdk-go/awscdk/v2/interfaces"
	"github.com/aws/aws-cdk-go/awscdk/v2/interfaces/interfacesawsamplifygen3"
	"github.com/aws/constructs-go/constructs/v10"
)

// Resource Type definition for AWS::AmplifyGen3::App, an AWS Amplify Gen 3 app with its production and preview environments.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import "github.com/aws/aws-cdk-go/awscdk"
//
//   var auth interface{}
//
//   cfnApp := awscdk.Aws_amplifygen3.NewCfnApp(this, jsii.String("MyCfnApp"), &CfnAppProps{
//   	AppName: jsii.String("appName"),
//   	PreviewEnvironment: &PrescribedEnvironmentProperty{
//   		EnvironmentRoleArn: jsii.String("environmentRoleArn"),
//
//   		// the properties below are optional
//   		Backend: &EnvironmentBackendProperty{
//   			Auth: auth,
//   			Database: &DatabaseConfigProperty{
//   				BackupRetentionDays: jsii.Number(123),
//   				MaxBackendCapacityUnits: jsii.Number(123),
//   			},
//   			DatabaseLogConfig: &DatabaseLogConfigProperty{
//   				CloudWatchLogsConfig: &DatabaseCloudWatchLogsConfigProperty{
//   					Status: jsii.String("status"),
//
//   					// the properties below are optional
//   					LogGroupArn: jsii.String("logGroupArn"),
//   					SamplingRate: jsii.Number(123),
//   				},
//   				S3Config: &DatabaseS3ConfigProperty{
//   					Status: jsii.String("status"),
//
//   					// the properties below are optional
//   					BucketArn: jsii.String("bucketArn"),
//   					SamplingRate: jsii.Number(123),
//   				},
//   			},
//   		},
//   		CreatedAt: jsii.String("createdAt"),
//   		EnvironmentArn: jsii.String("environmentArn"),
//   		EnvironmentName: jsii.String("environmentName"),
//   		EnvironmentRolePermissionMode: jsii.String("environmentRolePermissionMode"),
//   		EnvironmentVariables: &[]interface{}{
//   			&EnvironmentVariableProperty{
//   				Key: jsii.String("key"),
//   				Type: jsii.String("type"),
//
//   				// the properties below are optional
//   				Comment: jsii.String("comment"),
//   				Scope: jsii.String("scope"),
//   				Value: jsii.String("value"),
//   			},
//   		},
//   		GradualRolloutConfig: &GradualRolloutConfigProperty{
//   			PresetConfig: &PresetConfigProperty{
//   				Preset: jsii.String("preset"),
//   			},
//   		},
//   		NetworkConfig: &NetworkConfigProperty{
//   			BuildNetworkConnectorArn: jsii.String("buildNetworkConnectorArn"),
//   			ComputeNetworkConnectorArn: jsii.String("computeNetworkConnectorArn"),
//   		},
//   		SourceConfig: &EnvironmentSourceConfigProperty{
//   			GitSource: &GitSourceProperty{
//   				BranchMatchPatterns: &[]*string{
//   					jsii.String("branchMatchPatterns"),
//   				},
//
//   				// the properties below are optional
//   				DeploymentTriggerEvents: &[]*string{
//   					jsii.String("deploymentTriggerEvents"),
//   				},
//   			},
//   		},
//   		WafLogConfigs: &[]interface{}{
//   			&WafLogConfigProperty{
//   				CloudWatchLogsConfig: &WafCloudWatchLogsConfigProperty{
//   					Status: jsii.String("status"),
//
//   					// the properties below are optional
//   					LogGroupArn: jsii.String("logGroupArn"),
//   					SamplingRate: jsii.Number(123),
//   					Scope: jsii.String("scope"),
//   				},
//   				S3Config: &WafS3ConfigProperty{
//   					Status: jsii.String("status"),
//
//   					// the properties below are optional
//   					BucketArn: jsii.String("bucketArn"),
//   					SamplingRate: jsii.Number(123),
//   					Scope: jsii.String("scope"),
//   				},
//   			},
//   		},
//   		Web: &EnvironmentWebProperty{
//   			AccessLogConfig: &AccessLogConfigProperty{
//   				CloudWatchLogsConfig: &AccessLogCloudWatchLogsConfigProperty{
//   					Status: jsii.String("status"),
//
//   					// the properties below are optional
//   					LogGroupArn: jsii.String("logGroupArn"),
//   					SamplingRate: jsii.Number(123),
//   				},
//   				S3Config: &AccessLogS3ConfigProperty{
//   					Status: jsii.String("status"),
//
//   					// the properties below are optional
//   					BucketArn: jsii.String("bucketArn"),
//   					SamplingRate: jsii.Number(123),
//   				},
//   			},
//   			EnvironmentAliasConfig: &EnvironmentAliasConfigProperty{
//   				RoutingMode: jsii.String("routingMode"),
//   			},
//   			SkewProtectionConfig: &SkewProtectionConfigProperty{
//   				CookieMaxAgeSeconds: jsii.Number(123),
//   				Status: jsii.String("status"),
//   			},
//   		},
//   	},
//   	ProductionEnvironment: &PrescribedEnvironmentProperty{
//   		EnvironmentRoleArn: jsii.String("environmentRoleArn"),
//
//   		// the properties below are optional
//   		Backend: &EnvironmentBackendProperty{
//   			Auth: auth,
//   			Database: &DatabaseConfigProperty{
//   				BackupRetentionDays: jsii.Number(123),
//   				MaxBackendCapacityUnits: jsii.Number(123),
//   			},
//   			DatabaseLogConfig: &DatabaseLogConfigProperty{
//   				CloudWatchLogsConfig: &DatabaseCloudWatchLogsConfigProperty{
//   					Status: jsii.String("status"),
//
//   					// the properties below are optional
//   					LogGroupArn: jsii.String("logGroupArn"),
//   					SamplingRate: jsii.Number(123),
//   				},
//   				S3Config: &DatabaseS3ConfigProperty{
//   					Status: jsii.String("status"),
//
//   					// the properties below are optional
//   					BucketArn: jsii.String("bucketArn"),
//   					SamplingRate: jsii.Number(123),
//   				},
//   			},
//   		},
//   		CreatedAt: jsii.String("createdAt"),
//   		EnvironmentArn: jsii.String("environmentArn"),
//   		EnvironmentName: jsii.String("environmentName"),
//   		EnvironmentRolePermissionMode: jsii.String("environmentRolePermissionMode"),
//   		EnvironmentVariables: &[]interface{}{
//   			&EnvironmentVariableProperty{
//   				Key: jsii.String("key"),
//   				Type: jsii.String("type"),
//
//   				// the properties below are optional
//   				Comment: jsii.String("comment"),
//   				Scope: jsii.String("scope"),
//   				Value: jsii.String("value"),
//   			},
//   		},
//   		GradualRolloutConfig: &GradualRolloutConfigProperty{
//   			PresetConfig: &PresetConfigProperty{
//   				Preset: jsii.String("preset"),
//   			},
//   		},
//   		NetworkConfig: &NetworkConfigProperty{
//   			BuildNetworkConnectorArn: jsii.String("buildNetworkConnectorArn"),
//   			ComputeNetworkConnectorArn: jsii.String("computeNetworkConnectorArn"),
//   		},
//   		SourceConfig: &EnvironmentSourceConfigProperty{
//   			GitSource: &GitSourceProperty{
//   				BranchMatchPatterns: &[]*string{
//   					jsii.String("branchMatchPatterns"),
//   				},
//
//   				// the properties below are optional
//   				DeploymentTriggerEvents: &[]*string{
//   					jsii.String("deploymentTriggerEvents"),
//   				},
//   			},
//   		},
//   		WafLogConfigs: &[]interface{}{
//   			&WafLogConfigProperty{
//   				CloudWatchLogsConfig: &WafCloudWatchLogsConfigProperty{
//   					Status: jsii.String("status"),
//
//   					// the properties below are optional
//   					LogGroupArn: jsii.String("logGroupArn"),
//   					SamplingRate: jsii.Number(123),
//   					Scope: jsii.String("scope"),
//   				},
//   				S3Config: &WafS3ConfigProperty{
//   					Status: jsii.String("status"),
//
//   					// the properties below are optional
//   					BucketArn: jsii.String("bucketArn"),
//   					SamplingRate: jsii.Number(123),
//   					Scope: jsii.String("scope"),
//   				},
//   			},
//   		},
//   		Web: &EnvironmentWebProperty{
//   			AccessLogConfig: &AccessLogConfigProperty{
//   				CloudWatchLogsConfig: &AccessLogCloudWatchLogsConfigProperty{
//   					Status: jsii.String("status"),
//
//   					// the properties below are optional
//   					LogGroupArn: jsii.String("logGroupArn"),
//   					SamplingRate: jsii.Number(123),
//   				},
//   				S3Config: &AccessLogS3ConfigProperty{
//   					Status: jsii.String("status"),
//
//   					// the properties below are optional
//   					BucketArn: jsii.String("bucketArn"),
//   					SamplingRate: jsii.Number(123),
//   				},
//   			},
//   			EnvironmentAliasConfig: &EnvironmentAliasConfigProperty{
//   				RoutingMode: jsii.String("routingMode"),
//   			},
//   			SkewProtectionConfig: &SkewProtectionConfigProperty{
//   				CookieMaxAgeSeconds: jsii.Number(123),
//   				Status: jsii.String("status"),
//   			},
//   		},
//   	},
//
//   	// the properties below are optional
//   	Backend: &AppBackendProperty{
//   		MigrationsDirectory: jsii.String("migrationsDirectory"),
//   	},
//   	SourceConfig: &AppSourceConfigProperty{
//   		GitHubSource: &GitHubSourceProperty{
//   			ProductionBranch: jsii.String("productionBranch"),
//   			RepositoryUrl: jsii.String("repositoryUrl"),
//   		},
//   		GitLabSource: &GitLabSourceProperty{
//   			Owner: jsii.String("owner"),
//   			ProductionBranch: jsii.String("productionBranch"),
//   			RepositoryUrl: jsii.String("repositoryUrl"),
//   		},
//   	},
//   	Tags: &[]CfnTag{
//   		&CfnTag{
//   			Key: jsii.String("key"),
//   			Value: jsii.String("value"),
//   		},
//   	},
//   	Web: &AppWebProperty{
//   		BuildConfig: &BuildConfigProperty{
//   			BuildCommand: jsii.String("buildCommand"),
//   			InstallCommand: jsii.String("installCommand"),
//   			OutputDirectory: jsii.String("outputDirectory"),
//
//   			// the properties below are optional
//   			RootDirectory: jsii.String("rootDirectory"),
//   		},
//   	},
//   })
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-amplifygen3-app.html
//
type CfnApp interface {
	awscdk.CfnResource
	awscdk.IInspectable
	interfacesawsamplifygen3.IAppRef
	awscdk.ITaggableV2
	// The name of the app.
	AppName() *string
	SetAppName(val *string)
	// A reference to a App resource.
	AppRef() *interfacesawsamplifygen3.AppReference
	// The ARN of the app.
	AttrAppArn() *string
	// When the app was created.
	AttrCreatedAt() *string
	// The ARN of the log group that receives the logs.
	AttrPreviewEnvironmentBackendDatabaseLogConfigCloudWatchLogsConfigLogGroupArn() *string
	// When the environment was created.
	AttrPreviewEnvironmentCreatedAt() *string
	// The ARN of the environment.
	AttrPreviewEnvironmentEnvironmentArn() *string
	// The name of the environment.
	AttrPreviewEnvironmentEnvironmentName() *string
	// The ARN of the log group that receives the logs.
	AttrPreviewEnvironmentWebAccessLogConfigCloudWatchLogsConfigLogGroupArn() *string
	// The ARN of the log group that receives the logs.
	AttrProductionEnvironmentBackendDatabaseLogConfigCloudWatchLogsConfigLogGroupArn() *string
	// When the environment was created.
	AttrProductionEnvironmentCreatedAt() *string
	// The ARN of the environment.
	AttrProductionEnvironmentEnvironmentArn() *string
	// The name of the environment.
	AttrProductionEnvironmentEnvironmentName() *string
	// The ARN of the log group that receives the logs.
	AttrProductionEnvironmentWebAccessLogConfigCloudWatchLogsConfigLogGroupArn() *string
	// The app's backend.
	Backend() interface{}
	SetBackend(val interface{})
	// Tag Manager which manages the tags for this resource.
	CdkTagManager() awscdk.TagManager
	// Options for this resource, such as condition, update policy etc.
	CfnOptions() awscdk.ICfnResourceOptions
	CfnProperties() *map[string]interface{}
	CfnPropertyNames() *map[string]*string
	// AWS resource type.
	CfnResourceType() *string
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
	// The tree node.
	Node() constructs.Node
	// Configuration of one of the two environments that every app has.
	PreviewEnvironment() interface{}
	SetPreviewEnvironment(val interface{})
	// Configuration of one of the two environments that every app has.
	ProductionEnvironment() interface{}
	SetProductionEnvironment(val interface{})
	// Return a string that will be resolved to a CloudFormation `{ Ref }` for this element.
	//
	// If, by any chance, the intrinsic reference of a resource is not a string, you could
	// coerce it to an IResolvable through `Lazy.any({ produce: resource.ref })`.
	Ref() *string
	// The Git repository the app builds from.
	SourceConfig() interface{}
	SetSourceConfig(val interface{})
	// The stack in which this element is defined.
	//
	// CfnElements must be defined within a stack scope (directly or indirectly).
	Stack() awscdk.Stack
	// Tags to apply to the resource.
	Tags() *[]*awscdk.CfnTag
	SetTags(val *[]*awscdk.CfnTag)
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
	// Web hosting settings for the app.
	Web() interface{}
	SetWeb(val interface{})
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

// The jsii proxy struct for CfnApp
type jsiiProxy_CfnApp struct {
	internal.Type__awscdkCfnResource
	internal.Type__awscdkIInspectable
	internal.Type__interfacesawsamplifygen3IAppRef
	internal.Type__awscdkITaggableV2
}

func (j *jsiiProxy_CfnApp) AppName() *string {
	var returns *string
	_jsii_.Get(
		j,
		"appName",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_CfnApp) AppRef() *interfacesawsamplifygen3.AppReference {
	var returns *interfacesawsamplifygen3.AppReference
	_jsii_.Get(
		j,
		"appRef",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_CfnApp) AttrAppArn() *string {
	var returns *string
	_jsii_.Get(
		j,
		"attrAppArn",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_CfnApp) AttrCreatedAt() *string {
	var returns *string
	_jsii_.Get(
		j,
		"attrCreatedAt",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_CfnApp) AttrPreviewEnvironmentBackendDatabaseLogConfigCloudWatchLogsConfigLogGroupArn() *string {
	var returns *string
	_jsii_.Get(
		j,
		"attrPreviewEnvironmentBackendDatabaseLogConfigCloudWatchLogsConfigLogGroupArn",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_CfnApp) AttrPreviewEnvironmentCreatedAt() *string {
	var returns *string
	_jsii_.Get(
		j,
		"attrPreviewEnvironmentCreatedAt",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_CfnApp) AttrPreviewEnvironmentEnvironmentArn() *string {
	var returns *string
	_jsii_.Get(
		j,
		"attrPreviewEnvironmentEnvironmentArn",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_CfnApp) AttrPreviewEnvironmentEnvironmentName() *string {
	var returns *string
	_jsii_.Get(
		j,
		"attrPreviewEnvironmentEnvironmentName",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_CfnApp) AttrPreviewEnvironmentWebAccessLogConfigCloudWatchLogsConfigLogGroupArn() *string {
	var returns *string
	_jsii_.Get(
		j,
		"attrPreviewEnvironmentWebAccessLogConfigCloudWatchLogsConfigLogGroupArn",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_CfnApp) AttrProductionEnvironmentBackendDatabaseLogConfigCloudWatchLogsConfigLogGroupArn() *string {
	var returns *string
	_jsii_.Get(
		j,
		"attrProductionEnvironmentBackendDatabaseLogConfigCloudWatchLogsConfigLogGroupArn",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_CfnApp) AttrProductionEnvironmentCreatedAt() *string {
	var returns *string
	_jsii_.Get(
		j,
		"attrProductionEnvironmentCreatedAt",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_CfnApp) AttrProductionEnvironmentEnvironmentArn() *string {
	var returns *string
	_jsii_.Get(
		j,
		"attrProductionEnvironmentEnvironmentArn",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_CfnApp) AttrProductionEnvironmentEnvironmentName() *string {
	var returns *string
	_jsii_.Get(
		j,
		"attrProductionEnvironmentEnvironmentName",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_CfnApp) AttrProductionEnvironmentWebAccessLogConfigCloudWatchLogsConfigLogGroupArn() *string {
	var returns *string
	_jsii_.Get(
		j,
		"attrProductionEnvironmentWebAccessLogConfigCloudWatchLogsConfigLogGroupArn",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_CfnApp) Backend() interface{} {
	var returns interface{}
	_jsii_.Get(
		j,
		"backend",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_CfnApp) CdkTagManager() awscdk.TagManager {
	var returns awscdk.TagManager
	_jsii_.Get(
		j,
		"cdkTagManager",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_CfnApp) CfnOptions() awscdk.ICfnResourceOptions {
	var returns awscdk.ICfnResourceOptions
	_jsii_.Get(
		j,
		"cfnOptions",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_CfnApp) CfnProperties() *map[string]interface{} {
	var returns *map[string]interface{}
	_jsii_.Get(
		j,
		"cfnProperties",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_CfnApp) CfnPropertyNames() *map[string]*string {
	var returns *map[string]*string
	_jsii_.Get(
		j,
		"cfnPropertyNames",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_CfnApp) CfnResourceType() *string {
	var returns *string
	_jsii_.Get(
		j,
		"cfnResourceType",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_CfnApp) CreationStack() *[]*string {
	var returns *[]*string
	_jsii_.Get(
		j,
		"creationStack",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_CfnApp) Env() *interfaces.ResourceEnvironment {
	var returns *interfaces.ResourceEnvironment
	_jsii_.Get(
		j,
		"env",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_CfnApp) LogicalId() *string {
	var returns *string
	_jsii_.Get(
		j,
		"logicalId",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_CfnApp) Node() constructs.Node {
	var returns constructs.Node
	_jsii_.Get(
		j,
		"node",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_CfnApp) PreviewEnvironment() interface{} {
	var returns interface{}
	_jsii_.Get(
		j,
		"previewEnvironment",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_CfnApp) ProductionEnvironment() interface{} {
	var returns interface{}
	_jsii_.Get(
		j,
		"productionEnvironment",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_CfnApp) Ref() *string {
	var returns *string
	_jsii_.Get(
		j,
		"ref",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_CfnApp) SourceConfig() interface{} {
	var returns interface{}
	_jsii_.Get(
		j,
		"sourceConfig",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_CfnApp) Stack() awscdk.Stack {
	var returns awscdk.Stack
	_jsii_.Get(
		j,
		"stack",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_CfnApp) Tags() *[]*awscdk.CfnTag {
	var returns *[]*awscdk.CfnTag
	_jsii_.Get(
		j,
		"tags",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_CfnApp) UpdatedProperites() *map[string]interface{} {
	var returns *map[string]interface{}
	_jsii_.Get(
		j,
		"updatedProperites",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_CfnApp) UpdatedProperties() *map[string]interface{} {
	var returns *map[string]interface{}
	_jsii_.Get(
		j,
		"updatedProperties",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_CfnApp) Web() interface{} {
	var returns interface{}
	_jsii_.Get(
		j,
		"web",
		&returns,
	)
	return returns
}


// Create a new `AWS::AmplifyGen3::App`.
func NewCfnApp(scope constructs.Construct, id *string, props *CfnAppProps) CfnApp {
	_init_.Initialize()

	if err := validateNewCfnAppParameters(scope, id, props); err != nil {
		panic(err)
	}
	j := jsiiProxy_CfnApp{}

	_jsii_.Create(
		"aws-cdk-lib.aws_amplifygen3.CfnApp",
		[]interface{}{scope, id, props},
		&j,
	)

	return &j
}

// Create a new `AWS::AmplifyGen3::App`.
func NewCfnApp_Override(c CfnApp, scope constructs.Construct, id *string, props *CfnAppProps) {
	_init_.Initialize()

	_jsii_.Create(
		"aws-cdk-lib.aws_amplifygen3.CfnApp",
		[]interface{}{scope, id, props},
		c,
	)
}

func (j *jsiiProxy_CfnApp)SetAppName(val *string) {
	if err := j.validateSetAppNameParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"appName",
		val,
	)
}

func (j *jsiiProxy_CfnApp)SetBackend(val interface{}) {
	if err := j.validateSetBackendParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"backend",
		val,
	)
}

func (j *jsiiProxy_CfnApp)SetPreviewEnvironment(val interface{}) {
	if err := j.validateSetPreviewEnvironmentParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"previewEnvironment",
		val,
	)
}

func (j *jsiiProxy_CfnApp)SetProductionEnvironment(val interface{}) {
	if err := j.validateSetProductionEnvironmentParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"productionEnvironment",
		val,
	)
}

func (j *jsiiProxy_CfnApp)SetSourceConfig(val interface{}) {
	if err := j.validateSetSourceConfigParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"sourceConfig",
		val,
	)
}

func (j *jsiiProxy_CfnApp)SetTags(val *[]*awscdk.CfnTag) {
	if err := j.validateSetTagsParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"tags",
		val,
	)
}

func (j *jsiiProxy_CfnApp)SetWeb(val interface{}) {
	if err := j.validateSetWebParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"web",
		val,
	)
}

func CfnApp_ArnForApp(resource interfacesawsamplifygen3.IAppRef) *string {
	_init_.Initialize()

	if err := validateCfnApp_ArnForAppParameters(resource); err != nil {
		panic(err)
	}
	var returns *string

	_jsii_.StaticInvoke(
		"aws-cdk-lib.aws_amplifygen3.CfnApp",
		"arnForApp",
		[]interface{}{resource},
		&returns,
	)

	return returns
}

// Checks whether the given object is a CfnApp.
func CfnApp_IsCfnApp(x interface{}) *bool {
	_init_.Initialize()

	if err := validateCfnApp_IsCfnAppParameters(x); err != nil {
		panic(err)
	}
	var returns *bool

	_jsii_.StaticInvoke(
		"aws-cdk-lib.aws_amplifygen3.CfnApp",
		"isCfnApp",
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
func CfnApp_IsCfnElement(x interface{}) *bool {
	_init_.Initialize()

	if err := validateCfnApp_IsCfnElementParameters(x); err != nil {
		panic(err)
	}
	var returns *bool

	_jsii_.StaticInvoke(
		"aws-cdk-lib.aws_amplifygen3.CfnApp",
		"isCfnElement",
		[]interface{}{x},
		&returns,
	)

	return returns
}

// Check whether the given object is a CfnResource.
func CfnApp_IsCfnResource(x interface{}) *bool {
	_init_.Initialize()

	if err := validateCfnApp_IsCfnResourceParameters(x); err != nil {
		panic(err)
	}
	var returns *bool

	_jsii_.StaticInvoke(
		"aws-cdk-lib.aws_amplifygen3.CfnApp",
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
func CfnApp_IsConstruct(x interface{}) *bool {
	_init_.Initialize()

	if err := validateCfnApp_IsConstructParameters(x); err != nil {
		panic(err)
	}
	var returns *bool

	_jsii_.StaticInvoke(
		"aws-cdk-lib.aws_amplifygen3.CfnApp",
		"isConstruct",
		[]interface{}{x},
		&returns,
	)

	return returns
}

func CfnApp_CFN_RESOURCE_TYPE_NAME() *string {
	_init_.Initialize()
	var returns *string
	_jsii_.StaticGet(
		"aws-cdk-lib.aws_amplifygen3.CfnApp",
		"CFN_RESOURCE_TYPE_NAME",
		&returns,
	)
	return returns
}

func (c *jsiiProxy_CfnApp) AddDeletionOverride(path *string) {
	if err := c.validateAddDeletionOverrideParameters(path); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		c,
		"addDeletionOverride",
		[]interface{}{path},
	)
}

func (c *jsiiProxy_CfnApp) AddDependency(target awscdk.CfnResource) {
	if err := c.validateAddDependencyParameters(target); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		c,
		"addDependency",
		[]interface{}{target},
	)
}

func (c *jsiiProxy_CfnApp) AddDependsOn(target awscdk.CfnResource) {
	if err := c.validateAddDependsOnParameters(target); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		c,
		"addDependsOn",
		[]interface{}{target},
	)
}

func (c *jsiiProxy_CfnApp) AddMetadata(key *string, value interface{}) {
	if err := c.validateAddMetadataParameters(key, value); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		c,
		"addMetadata",
		[]interface{}{key, value},
	)
}

func (c *jsiiProxy_CfnApp) AddOverride(path *string, value interface{}) {
	if err := c.validateAddOverrideParameters(path, value); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		c,
		"addOverride",
		[]interface{}{path, value},
	)
}

func (c *jsiiProxy_CfnApp) AddPropertyDeletionOverride(propertyPath *string) {
	if err := c.validateAddPropertyDeletionOverrideParameters(propertyPath); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		c,
		"addPropertyDeletionOverride",
		[]interface{}{propertyPath},
	)
}

func (c *jsiiProxy_CfnApp) AddPropertyOverride(propertyPath *string, value interface{}) {
	if err := c.validateAddPropertyOverrideParameters(propertyPath, value); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		c,
		"addPropertyOverride",
		[]interface{}{propertyPath, value},
	)
}

func (c *jsiiProxy_CfnApp) AddResourceDependency(target awscdk.CfnResource, reason *string) {
	if err := c.validateAddResourceDependencyParameters(target); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		c,
		"addResourceDependency",
		[]interface{}{target, reason},
	)
}

func (c *jsiiProxy_CfnApp) ApplyCrossStackReferenceStrength(strength awscdk.ReferenceStrength) {
	if err := c.validateApplyCrossStackReferenceStrengthParameters(strength); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		c,
		"applyCrossStackReferenceStrength",
		[]interface{}{strength},
	)
}

func (c *jsiiProxy_CfnApp) ApplyRemovalPolicy(policy awscdk.RemovalPolicy, options *awscdk.RemovalPolicyOptions) {
	if err := c.validateApplyRemovalPolicyParameters(options); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		c,
		"applyRemovalPolicy",
		[]interface{}{policy, options},
	)
}

func (c *jsiiProxy_CfnApp) CfnPropertyName(cdkPropertyName *string) *string {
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

func (c *jsiiProxy_CfnApp) GetAtt(attributeName *string, typeHint awscdk.ResolutionTypeHint) awscdk.Reference {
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

func (c *jsiiProxy_CfnApp) GetMetadata(key *string) interface{} {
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

func (c *jsiiProxy_CfnApp) Inspect(inspector awscdk.TreeInspector) {
	if err := c.validateInspectParameters(inspector); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		c,
		"inspect",
		[]interface{}{inspector},
	)
}

func (c *jsiiProxy_CfnApp) ObtainDependencies() *[]interface{} {
	var returns *[]interface{}

	_jsii_.Invoke(
		c,
		"obtainDependencies",
		nil, // no parameters
		&returns,
	)

	return returns
}

func (c *jsiiProxy_CfnApp) OverrideLogicalId(newLogicalId *string) {
	if err := c.validateOverrideLogicalIdParameters(newLogicalId); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		c,
		"overrideLogicalId",
		[]interface{}{newLogicalId},
	)
}

func (c *jsiiProxy_CfnApp) RemoveDependency(target awscdk.CfnResource) {
	if err := c.validateRemoveDependencyParameters(target); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		c,
		"removeDependency",
		[]interface{}{target},
	)
}

func (c *jsiiProxy_CfnApp) RemoveResourceDependency(target awscdk.CfnResource) {
	if err := c.validateRemoveResourceDependencyParameters(target); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		c,
		"removeResourceDependency",
		[]interface{}{target},
	)
}

func (c *jsiiProxy_CfnApp) RenderProperties(props *map[string]interface{}) *map[string]interface{} {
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

func (c *jsiiProxy_CfnApp) ReplaceDependency(target awscdk.CfnResource, newTarget awscdk.CfnResource) {
	if err := c.validateReplaceDependencyParameters(target, newTarget); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		c,
		"replaceDependency",
		[]interface{}{target, newTarget},
	)
}

func (c *jsiiProxy_CfnApp) ShouldSynthesize() *bool {
	var returns *bool

	_jsii_.Invoke(
		c,
		"shouldSynthesize",
		nil, // no parameters
		&returns,
	)

	return returns
}

func (c *jsiiProxy_CfnApp) ToString() *string {
	var returns *string

	_jsii_.Invoke(
		c,
		"toString",
		nil, // no parameters
		&returns,
	)

	return returns
}

func (c *jsiiProxy_CfnApp) ValidateProperties(_properties interface{}) {
	if err := c.validateValidatePropertiesParameters(_properties); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		c,
		"validateProperties",
		[]interface{}{_properties},
	)
}

func (c *jsiiProxy_CfnApp) With(mixins ...constructs.IMixin) constructs.IConstruct {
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

