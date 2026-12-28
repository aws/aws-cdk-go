package awsagentregistry

import (
	_init_ "github.com/aws/aws-cdk-go/awscdk/v2/jsii"
	_jsii_ "github.com/aws/jsii-runtime-go/runtime"

	"github.com/aws/aws-cdk-go/awscdk/v2"
	"github.com/aws/aws-cdk-go/awscdk/v2/awsagentregistry/internal"
	"github.com/aws/aws-cdk-go/awscdk/v2/interfaces"
	"github.com/aws/aws-cdk-go/awscdk/v2/interfaces/interfacesawsagentregistry"
	"github.com/aws/constructs-go/constructs/v10"
)

// Definition of AWS::AgentRegistry::RegistryRecord Resource Type.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import "github.com/aws/aws-cdk-go/awscdk"
//
//   var customMetadata interface{}
//
//   cfnRegistryRecord := awscdk.Aws_agentregistry.NewCfnRegistryRecord(this, jsii.String("MyCfnRegistryRecord"), &CfnRegistryRecordProps{
//   	Descriptors: &DescriptorsProperty{
//   		A2AAgentCard: &A2aAgentCardDescriptorProperty{
//   			Data: jsii.String("data"),
//   			DataSchemaVersion: jsii.String("dataSchemaVersion"),
//   			Source: &DescriptorSourceProperty{
//   				FromUrl: &DescriptorSourceFromUrlProperty{
//   					Url: jsii.String("url"),
//
//   					// the properties below are optional
//   					CredentialProviderConfigurations: &[]interface{}{
//   						&RegistryRecordCredentialProviderConfigurationProperty{
//   							CredentialProvider: &RegistryRecordCredentialProviderUnionProperty{
//   								IamCredentialProvider: &RegistryRecordIamCredentialProviderProperty{
//   									Region: jsii.String("region"),
//   									RoleArn: jsii.String("roleArn"),
//   									Service: jsii.String("service"),
//   								},
//   								OauthCredentialProvider: &RegistryRecordOAuthCredentialProviderProperty{
//   									ProviderArn: jsii.String("providerArn"),
//
//   									// the properties below are optional
//   									CustomParameters: map[string]*string{
//   										"customParametersKey": jsii.String("customParameters"),
//   									},
//   									GrantType: jsii.String("grantType"),
//   									Scopes: &[]*string{
//   										jsii.String("scopes"),
//   									},
//   								},
//   							},
//   							CredentialProviderType: jsii.String("credentialProviderType"),
//   						},
//   					},
//   				},
//   			},
//   		},
//   		AgentSkillsDefinition: &AgentSkillsDefinitionDescriptorProperty{
//   			AdditionalData: &AgentSkillsAdditionalDataProperty{
//   				SkillMd: &AgentSkillsMdDescriptorProperty{
//   					Data: jsii.String("data"),
//   					DataSchemaVersion: jsii.String("dataSchemaVersion"),
//   					Source: &SkillMdSourceProperty{
//   						FromUrl: &SkillMdSourceFromUrlProperty{
//   							Url: jsii.String("url"),
//
//   							// the properties below are optional
//   							CredentialProviderConfigurations: &[]interface{}{
//   								&SkillSourceCredentialProviderConfigurationProperty{
//   									CredentialProvider: &SkillSourceCredentialProviderUnionProperty{
//   										IamCredentialProvider: &RegistryRecordIamCredentialProviderProperty{
//   											Region: jsii.String("region"),
//   											RoleArn: jsii.String("roleArn"),
//   											Service: jsii.String("service"),
//   										},
//   									},
//   									CredentialProviderType: jsii.String("credentialProviderType"),
//   								},
//   							},
//   						},
//   					},
//   				},
//   				SkillPackage: &AgentSkillsPackageDescriptorProperty{
//   					Source: &SkillMdSourceProperty{
//   						FromUrl: &SkillMdSourceFromUrlProperty{
//   							Url: jsii.String("url"),
//
//   							// the properties below are optional
//   							CredentialProviderConfigurations: &[]interface{}{
//   								&SkillSourceCredentialProviderConfigurationProperty{
//   									CredentialProvider: &SkillSourceCredentialProviderUnionProperty{
//   										IamCredentialProvider: &RegistryRecordIamCredentialProviderProperty{
//   											Region: jsii.String("region"),
//   											RoleArn: jsii.String("roleArn"),
//   											Service: jsii.String("service"),
//   										},
//   									},
//   									CredentialProviderType: jsii.String("credentialProviderType"),
//   								},
//   							},
//   						},
//   					},
//   				},
//   				SourceConfiguration: &AgentSkillsSourceConfigurationProperty{
//   					S3: &S3SourceConfigurationProperty{
//   						BucketOwnerAccountId: jsii.String("bucketOwnerAccountId"),
//   					},
//   				},
//   			},
//   			Data: jsii.String("data"),
//   			DataSchemaVersion: jsii.String("dataSchemaVersion"),
//   		},
//   		Agui: &AgUiDescriptorProperty{
//   			Source: &SourceOnlyDescriptorSourceProperty{
//   				FromUrl: &SourceOnlyDescriptorSourceFromUrlProperty{
//   					Url: jsii.String("url"),
//   				},
//   			},
//   		},
//   		Custom: &CustomDescriptorProperty{
//   			Data: jsii.String("data"),
//   		},
//   		Http: &HttpDescriptorProperty{
//   			Source: &SourceOnlyDescriptorSourceProperty{
//   				FromUrl: &SourceOnlyDescriptorSourceFromUrlProperty{
//   					Url: jsii.String("url"),
//   				},
//   			},
//   		},
//   		McpServer: &McpServerDescriptorProperty{
//   			AdditionalData: &McpServerAdditionalDataProperty{
//   				Tools: &McpToolsDescriptorProperty{
//   					Data: jsii.String("data"),
//   					DataSchemaVersion: jsii.String("dataSchemaVersion"),
//   				},
//   			},
//   			Data: jsii.String("data"),
//   			DataSchemaVersion: jsii.String("dataSchemaVersion"),
//   			Source: &DescriptorSourceProperty{
//   				FromUrl: &DescriptorSourceFromUrlProperty{
//   					Url: jsii.String("url"),
//
//   					// the properties below are optional
//   					CredentialProviderConfigurations: &[]interface{}{
//   						&RegistryRecordCredentialProviderConfigurationProperty{
//   							CredentialProvider: &RegistryRecordCredentialProviderUnionProperty{
//   								IamCredentialProvider: &RegistryRecordIamCredentialProviderProperty{
//   									Region: jsii.String("region"),
//   									RoleArn: jsii.String("roleArn"),
//   									Service: jsii.String("service"),
//   								},
//   								OauthCredentialProvider: &RegistryRecordOAuthCredentialProviderProperty{
//   									ProviderArn: jsii.String("providerArn"),
//
//   									// the properties below are optional
//   									CustomParameters: map[string]*string{
//   										"customParametersKey": jsii.String("customParameters"),
//   									},
//   									GrantType: jsii.String("grantType"),
//   									Scopes: &[]*string{
//   										jsii.String("scopes"),
//   									},
//   								},
//   							},
//   							CredentialProviderType: jsii.String("credentialProviderType"),
//   						},
//   					},
//   				},
//   			},
//   		},
//   	},
//   	Name: jsii.String("name"),
//   	RecordType: jsii.String("recordType"),
//
//   	// the properties below are optional
//   	CustomMetadata: customMetadata,
//   	Description: jsii.String("description"),
//   	DisplayName: jsii.String("displayName"),
//   	RecordVersion: jsii.String("recordVersion"),
//   	RegistryId: jsii.String("registryId"),
//   	Tags: &[]CfnTag{
//   		&CfnTag{
//   			Key: jsii.String("key"),
//   			Value: jsii.String("value"),
//   		},
//   	},
//   })
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-agentregistry-registryrecord.html
//
type CfnRegistryRecord interface {
	awscdk.CfnResource
	awscdk.IInspectable
	interfacesawsagentregistry.IRegistryRecordRef
	awscdk.ITaggableV2
	// The skill package that the registry stores for the record.
	AttrArtifact() awscdk.IResolvable
	// The timestamp when the registry record was created.
	AttrCreatedAt() *string
	// The identifier of the AWS account that created the registry record.
	AttrCreatedBy() *string
	// The timestamp when the workload was quarantined.
	AttrQuarantinedAt() *string
	// The AWS account ID that quarantined the workload.
	AttrQuarantinedBy() *string
	// The quarantine status of the workload that the record describes.
	AttrQuarantineStatus() *string
	// The Amazon Resource Name (ARN) of the registry record.
	AttrRecordArn() *string
	// The unique identifier of the registry record.
	AttrRecordId() *string
	// The Amazon Resource Name (ARN) of the registry containing the record.
	AttrRegistryArn() *string
	// The lifecycle status of the registry record.
	//
	// CREATE_PENDING_AUTH and UPDATE_PENDING_AUTH mean that the record waits for a user to authorize access to a GitHub source. CloudFormation doesn't support GitHub sources, so a create or update that reaches one of these states fails.
	AttrStatus() *string
	// The source that the registry last synchronized the record's skill content from.
	AttrSynchronizedSource() awscdk.IResolvable
	// The timestamp when the registry record was last updated.
	AttrUpdatedAt() *string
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
	// The custom metadata to attach to the registry record.
	CustomMetadata() interface{}
	SetCustomMetadata(val interface{})
	// The description of the registry record.
	Description() *string
	SetDescription(val *string)
	// The typed set of descriptors for a registry record.
	Descriptors() interface{}
	SetDescriptors(val interface{})
	// The human-readable display name of the registry record.
	DisplayName() *string
	SetDisplayName(val *string)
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
	// The name of the registry record.
	Name() *string
	SetName(val *string)
	// The tree node.
	Node() constructs.Node
	// The type of the registry record.
	RecordType() *string
	SetRecordType(val *string)
	// The version of the registry record.
	RecordVersion() *string
	SetRecordVersion(val *string)
	// Return a string that will be resolved to a CloudFormation `{ Ref }` for this element.
	//
	// If, by any chance, the intrinsic reference of a resource is not a string, you could
	// coerce it to an IResolvable through `Lazy.any({ produce: resource.ref })`.
	Ref() *string
	// The identifier of the registry in which to create the record.
	RegistryId() *string
	SetRegistryId(val *string)
	// A reference to a RegistryRecord resource.
	RegistryRecordRef() *interfacesawsagentregistry.RegistryRecordReference
	// The stack in which this element is defined.
	//
	// CfnElements must be defined within a stack scope (directly or indirectly).
	Stack() awscdk.Stack
	// Tags to assign to the registry record.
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

// The jsii proxy struct for CfnRegistryRecord
type jsiiProxy_CfnRegistryRecord struct {
	internal.Type__awscdkCfnResource
	internal.Type__awscdkIInspectable
	internal.Type__interfacesawsagentregistryIRegistryRecordRef
	internal.Type__awscdkITaggableV2
}

func (j *jsiiProxy_CfnRegistryRecord) AttrArtifact() awscdk.IResolvable {
	var returns awscdk.IResolvable
	_jsii_.Get(
		j,
		"attrArtifact",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_CfnRegistryRecord) AttrCreatedAt() *string {
	var returns *string
	_jsii_.Get(
		j,
		"attrCreatedAt",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_CfnRegistryRecord) AttrCreatedBy() *string {
	var returns *string
	_jsii_.Get(
		j,
		"attrCreatedBy",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_CfnRegistryRecord) AttrQuarantinedAt() *string {
	var returns *string
	_jsii_.Get(
		j,
		"attrQuarantinedAt",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_CfnRegistryRecord) AttrQuarantinedBy() *string {
	var returns *string
	_jsii_.Get(
		j,
		"attrQuarantinedBy",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_CfnRegistryRecord) AttrQuarantineStatus() *string {
	var returns *string
	_jsii_.Get(
		j,
		"attrQuarantineStatus",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_CfnRegistryRecord) AttrRecordArn() *string {
	var returns *string
	_jsii_.Get(
		j,
		"attrRecordArn",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_CfnRegistryRecord) AttrRecordId() *string {
	var returns *string
	_jsii_.Get(
		j,
		"attrRecordId",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_CfnRegistryRecord) AttrRegistryArn() *string {
	var returns *string
	_jsii_.Get(
		j,
		"attrRegistryArn",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_CfnRegistryRecord) AttrStatus() *string {
	var returns *string
	_jsii_.Get(
		j,
		"attrStatus",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_CfnRegistryRecord) AttrSynchronizedSource() awscdk.IResolvable {
	var returns awscdk.IResolvable
	_jsii_.Get(
		j,
		"attrSynchronizedSource",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_CfnRegistryRecord) AttrUpdatedAt() *string {
	var returns *string
	_jsii_.Get(
		j,
		"attrUpdatedAt",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_CfnRegistryRecord) CdkTagManager() awscdk.TagManager {
	var returns awscdk.TagManager
	_jsii_.Get(
		j,
		"cdkTagManager",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_CfnRegistryRecord) CfnOptions() awscdk.ICfnResourceOptions {
	var returns awscdk.ICfnResourceOptions
	_jsii_.Get(
		j,
		"cfnOptions",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_CfnRegistryRecord) CfnProperties() *map[string]interface{} {
	var returns *map[string]interface{}
	_jsii_.Get(
		j,
		"cfnProperties",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_CfnRegistryRecord) CfnPropertyNames() *map[string]*string {
	var returns *map[string]*string
	_jsii_.Get(
		j,
		"cfnPropertyNames",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_CfnRegistryRecord) CfnResourceType() *string {
	var returns *string
	_jsii_.Get(
		j,
		"cfnResourceType",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_CfnRegistryRecord) CreationStack() *[]*string {
	var returns *[]*string
	_jsii_.Get(
		j,
		"creationStack",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_CfnRegistryRecord) CustomMetadata() interface{} {
	var returns interface{}
	_jsii_.Get(
		j,
		"customMetadata",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_CfnRegistryRecord) Description() *string {
	var returns *string
	_jsii_.Get(
		j,
		"description",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_CfnRegistryRecord) Descriptors() interface{} {
	var returns interface{}
	_jsii_.Get(
		j,
		"descriptors",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_CfnRegistryRecord) DisplayName() *string {
	var returns *string
	_jsii_.Get(
		j,
		"displayName",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_CfnRegistryRecord) Env() *interfaces.ResourceEnvironment {
	var returns *interfaces.ResourceEnvironment
	_jsii_.Get(
		j,
		"env",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_CfnRegistryRecord) LogicalId() *string {
	var returns *string
	_jsii_.Get(
		j,
		"logicalId",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_CfnRegistryRecord) Name() *string {
	var returns *string
	_jsii_.Get(
		j,
		"name",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_CfnRegistryRecord) Node() constructs.Node {
	var returns constructs.Node
	_jsii_.Get(
		j,
		"node",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_CfnRegistryRecord) RecordType() *string {
	var returns *string
	_jsii_.Get(
		j,
		"recordType",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_CfnRegistryRecord) RecordVersion() *string {
	var returns *string
	_jsii_.Get(
		j,
		"recordVersion",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_CfnRegistryRecord) Ref() *string {
	var returns *string
	_jsii_.Get(
		j,
		"ref",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_CfnRegistryRecord) RegistryId() *string {
	var returns *string
	_jsii_.Get(
		j,
		"registryId",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_CfnRegistryRecord) RegistryRecordRef() *interfacesawsagentregistry.RegistryRecordReference {
	var returns *interfacesawsagentregistry.RegistryRecordReference
	_jsii_.Get(
		j,
		"registryRecordRef",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_CfnRegistryRecord) Stack() awscdk.Stack {
	var returns awscdk.Stack
	_jsii_.Get(
		j,
		"stack",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_CfnRegistryRecord) Tags() *[]*awscdk.CfnTag {
	var returns *[]*awscdk.CfnTag
	_jsii_.Get(
		j,
		"tags",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_CfnRegistryRecord) UpdatedProperites() *map[string]interface{} {
	var returns *map[string]interface{}
	_jsii_.Get(
		j,
		"updatedProperites",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_CfnRegistryRecord) UpdatedProperties() *map[string]interface{} {
	var returns *map[string]interface{}
	_jsii_.Get(
		j,
		"updatedProperties",
		&returns,
	)
	return returns
}


// Create a new `AWS::AgentRegistry::RegistryRecord`.
func NewCfnRegistryRecord(scope constructs.Construct, id *string, props *CfnRegistryRecordProps) CfnRegistryRecord {
	_init_.Initialize()

	if err := validateNewCfnRegistryRecordParameters(scope, id, props); err != nil {
		panic(err)
	}
	j := jsiiProxy_CfnRegistryRecord{}

	_jsii_.Create(
		"aws-cdk-lib.aws_agentregistry.CfnRegistryRecord",
		[]interface{}{scope, id, props},
		&j,
	)

	return &j
}

// Create a new `AWS::AgentRegistry::RegistryRecord`.
func NewCfnRegistryRecord_Override(c CfnRegistryRecord, scope constructs.Construct, id *string, props *CfnRegistryRecordProps) {
	_init_.Initialize()

	_jsii_.Create(
		"aws-cdk-lib.aws_agentregistry.CfnRegistryRecord",
		[]interface{}{scope, id, props},
		c,
	)
}

func (j *jsiiProxy_CfnRegistryRecord)SetCustomMetadata(val interface{}) {
	if err := j.validateSetCustomMetadataParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"customMetadata",
		val,
	)
}

func (j *jsiiProxy_CfnRegistryRecord)SetDescription(val *string) {
	_jsii_.Set(
		j,
		"description",
		val,
	)
}

func (j *jsiiProxy_CfnRegistryRecord)SetDescriptors(val interface{}) {
	if err := j.validateSetDescriptorsParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"descriptors",
		val,
	)
}

func (j *jsiiProxy_CfnRegistryRecord)SetDisplayName(val *string) {
	_jsii_.Set(
		j,
		"displayName",
		val,
	)
}

func (j *jsiiProxy_CfnRegistryRecord)SetName(val *string) {
	if err := j.validateSetNameParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"name",
		val,
	)
}

func (j *jsiiProxy_CfnRegistryRecord)SetRecordType(val *string) {
	if err := j.validateSetRecordTypeParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"recordType",
		val,
	)
}

func (j *jsiiProxy_CfnRegistryRecord)SetRecordVersion(val *string) {
	_jsii_.Set(
		j,
		"recordVersion",
		val,
	)
}

func (j *jsiiProxy_CfnRegistryRecord)SetRegistryId(val *string) {
	_jsii_.Set(
		j,
		"registryId",
		val,
	)
}

func (j *jsiiProxy_CfnRegistryRecord)SetTags(val *[]*awscdk.CfnTag) {
	if err := j.validateSetTagsParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"tags",
		val,
	)
}

// Returns `true` if a construct is a stack element (i.e. part of the synthesized cloudformation template).
//
// Uses duck-typing instead of `instanceof` to allow stack elements from different
// versions of this library to be included in the same stack.
//
// Returns: The construct as a stack element or undefined if it is not a stack element.
func CfnRegistryRecord_IsCfnElement(x interface{}) *bool {
	_init_.Initialize()

	if err := validateCfnRegistryRecord_IsCfnElementParameters(x); err != nil {
		panic(err)
	}
	var returns *bool

	_jsii_.StaticInvoke(
		"aws-cdk-lib.aws_agentregistry.CfnRegistryRecord",
		"isCfnElement",
		[]interface{}{x},
		&returns,
	)

	return returns
}

// Checks whether the given object is a CfnRegistryRecord.
func CfnRegistryRecord_IsCfnRegistryRecord(x interface{}) *bool {
	_init_.Initialize()

	if err := validateCfnRegistryRecord_IsCfnRegistryRecordParameters(x); err != nil {
		panic(err)
	}
	var returns *bool

	_jsii_.StaticInvoke(
		"aws-cdk-lib.aws_agentregistry.CfnRegistryRecord",
		"isCfnRegistryRecord",
		[]interface{}{x},
		&returns,
	)

	return returns
}

// Check whether the given object is a CfnResource.
func CfnRegistryRecord_IsCfnResource(x interface{}) *bool {
	_init_.Initialize()

	if err := validateCfnRegistryRecord_IsCfnResourceParameters(x); err != nil {
		panic(err)
	}
	var returns *bool

	_jsii_.StaticInvoke(
		"aws-cdk-lib.aws_agentregistry.CfnRegistryRecord",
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
func CfnRegistryRecord_IsConstruct(x interface{}) *bool {
	_init_.Initialize()

	if err := validateCfnRegistryRecord_IsConstructParameters(x); err != nil {
		panic(err)
	}
	var returns *bool

	_jsii_.StaticInvoke(
		"aws-cdk-lib.aws_agentregistry.CfnRegistryRecord",
		"isConstruct",
		[]interface{}{x},
		&returns,
	)

	return returns
}

func CfnRegistryRecord_CFN_RESOURCE_TYPE_NAME() *string {
	_init_.Initialize()
	var returns *string
	_jsii_.StaticGet(
		"aws-cdk-lib.aws_agentregistry.CfnRegistryRecord",
		"CFN_RESOURCE_TYPE_NAME",
		&returns,
	)
	return returns
}

func (c *jsiiProxy_CfnRegistryRecord) AddDeletionOverride(path *string) {
	if err := c.validateAddDeletionOverrideParameters(path); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		c,
		"addDeletionOverride",
		[]interface{}{path},
	)
}

func (c *jsiiProxy_CfnRegistryRecord) AddDependency(target awscdk.CfnResource) {
	if err := c.validateAddDependencyParameters(target); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		c,
		"addDependency",
		[]interface{}{target},
	)
}

func (c *jsiiProxy_CfnRegistryRecord) AddDependsOn(target awscdk.CfnResource) {
	if err := c.validateAddDependsOnParameters(target); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		c,
		"addDependsOn",
		[]interface{}{target},
	)
}

func (c *jsiiProxy_CfnRegistryRecord) AddMetadata(key *string, value interface{}) {
	if err := c.validateAddMetadataParameters(key, value); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		c,
		"addMetadata",
		[]interface{}{key, value},
	)
}

func (c *jsiiProxy_CfnRegistryRecord) AddOverride(path *string, value interface{}) {
	if err := c.validateAddOverrideParameters(path, value); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		c,
		"addOverride",
		[]interface{}{path, value},
	)
}

func (c *jsiiProxy_CfnRegistryRecord) AddPropertyDeletionOverride(propertyPath *string) {
	if err := c.validateAddPropertyDeletionOverrideParameters(propertyPath); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		c,
		"addPropertyDeletionOverride",
		[]interface{}{propertyPath},
	)
}

func (c *jsiiProxy_CfnRegistryRecord) AddPropertyOverride(propertyPath *string, value interface{}) {
	if err := c.validateAddPropertyOverrideParameters(propertyPath, value); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		c,
		"addPropertyOverride",
		[]interface{}{propertyPath, value},
	)
}

func (c *jsiiProxy_CfnRegistryRecord) AddResourceDependency(target awscdk.CfnResource, reason *string) {
	if err := c.validateAddResourceDependencyParameters(target); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		c,
		"addResourceDependency",
		[]interface{}{target, reason},
	)
}

func (c *jsiiProxy_CfnRegistryRecord) ApplyCrossStackReferenceStrength(strength awscdk.ReferenceStrength) {
	if err := c.validateApplyCrossStackReferenceStrengthParameters(strength); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		c,
		"applyCrossStackReferenceStrength",
		[]interface{}{strength},
	)
}

func (c *jsiiProxy_CfnRegistryRecord) ApplyRemovalPolicy(policy awscdk.RemovalPolicy, options *awscdk.RemovalPolicyOptions) {
	if err := c.validateApplyRemovalPolicyParameters(options); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		c,
		"applyRemovalPolicy",
		[]interface{}{policy, options},
	)
}

func (c *jsiiProxy_CfnRegistryRecord) CfnPropertyName(cdkPropertyName *string) *string {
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

func (c *jsiiProxy_CfnRegistryRecord) GetAtt(attributeName *string, typeHint awscdk.ResolutionTypeHint) awscdk.Reference {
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

func (c *jsiiProxy_CfnRegistryRecord) GetMetadata(key *string) interface{} {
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

func (c *jsiiProxy_CfnRegistryRecord) Inspect(inspector awscdk.TreeInspector) {
	if err := c.validateInspectParameters(inspector); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		c,
		"inspect",
		[]interface{}{inspector},
	)
}

func (c *jsiiProxy_CfnRegistryRecord) ObtainDependencies() *[]interface{} {
	var returns *[]interface{}

	_jsii_.Invoke(
		c,
		"obtainDependencies",
		nil, // no parameters
		&returns,
	)

	return returns
}

func (c *jsiiProxy_CfnRegistryRecord) OverrideLogicalId(newLogicalId *string) {
	if err := c.validateOverrideLogicalIdParameters(newLogicalId); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		c,
		"overrideLogicalId",
		[]interface{}{newLogicalId},
	)
}

func (c *jsiiProxy_CfnRegistryRecord) RemoveDependency(target awscdk.CfnResource) {
	if err := c.validateRemoveDependencyParameters(target); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		c,
		"removeDependency",
		[]interface{}{target},
	)
}

func (c *jsiiProxy_CfnRegistryRecord) RemoveResourceDependency(target awscdk.CfnResource) {
	if err := c.validateRemoveResourceDependencyParameters(target); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		c,
		"removeResourceDependency",
		[]interface{}{target},
	)
}

func (c *jsiiProxy_CfnRegistryRecord) RenderProperties(props *map[string]interface{}) *map[string]interface{} {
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

func (c *jsiiProxy_CfnRegistryRecord) ReplaceDependency(target awscdk.CfnResource, newTarget awscdk.CfnResource) {
	if err := c.validateReplaceDependencyParameters(target, newTarget); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		c,
		"replaceDependency",
		[]interface{}{target, newTarget},
	)
}

func (c *jsiiProxy_CfnRegistryRecord) ShouldSynthesize() *bool {
	var returns *bool

	_jsii_.Invoke(
		c,
		"shouldSynthesize",
		nil, // no parameters
		&returns,
	)

	return returns
}

func (c *jsiiProxy_CfnRegistryRecord) ToString() *string {
	var returns *string

	_jsii_.Invoke(
		c,
		"toString",
		nil, // no parameters
		&returns,
	)

	return returns
}

func (c *jsiiProxy_CfnRegistryRecord) ValidateProperties(_properties interface{}) {
	if err := c.validateValidatePropertiesParameters(_properties); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		c,
		"validateProperties",
		[]interface{}{_properties},
	)
}

func (c *jsiiProxy_CfnRegistryRecord) With(mixins ...constructs.IMixin) constructs.IConstruct {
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

