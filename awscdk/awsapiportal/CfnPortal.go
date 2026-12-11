package awsapiportal

import (
	_init_ "github.com/aws/aws-cdk-go/awscdk/v2/jsii"
	_jsii_ "github.com/aws/jsii-runtime-go/runtime"

	"github.com/aws/aws-cdk-go/awscdk/v2"
	"github.com/aws/aws-cdk-go/awscdk/v2/awsapiportal/internal"
	"github.com/aws/aws-cdk-go/awscdk/v2/interfaces"
	"github.com/aws/aws-cdk-go/awscdk/v2/interfaces/interfacesawsapiportal"
	"github.com/aws/constructs-go/constructs/v10"
)

// Resource Type definition for AWS::APIPortal::Portal.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import "github.com/aws/aws-cdk-go/awscdk"
//
//   var none interface{}
//
//   cfnPortal := awscdk.Aws_apiportal.NewCfnPortal(this, jsii.String("MyCfnPortal"), &CfnPortalProps{
//   	Authorization: &AuthorizationProperty{
//   		AuthorizationConfig: &AuthorizationConfigProperty{
//   			CognitoConfig: &CognitoConfigProperty{
//   				AppClientId: jsii.String("appClientId"),
//   				UserPoolArn: jsii.String("userPoolArn"),
//   				UserPoolDomain: jsii.String("userPoolDomain"),
//   			},
//   			None: none,
//   		},
//   		FineGrainedAccessControl: jsii.String("fineGrainedAccessControl"),
//   	},
//   	EndpointConfiguration: &EndpointConfigurationProperty{
//   		AcmManaged: &ACMManagedProperty{
//   			CertificateArn: jsii.String("certificateArn"),
//   			DomainName: jsii.String("domainName"),
//   		},
//   		CertificateArn: jsii.String("certificateArn"),
//   		DomainName: jsii.String("domainName"),
//   		None: none,
//   		PortalDefaultDomainName: jsii.String("portalDefaultDomainName"),
//   		PortalDomainHostedZoneId: jsii.String("portalDomainHostedZoneId"),
//   	},
//   	PortalContent: &PortalContentProperty{
//   		DisplayName: jsii.String("displayName"),
//   		Theme: &PortalThemeProperty{
//   			CustomColors: &CustomColorsProperty{
//   				AccentColor: jsii.String("accentColor"),
//   				BackgroundColor: jsii.String("backgroundColor"),
//   				ErrorValidationColor: jsii.String("errorValidationColor"),
//   				HeaderColor: jsii.String("headerColor"),
//   				NavigationColor: jsii.String("navigationColor"),
//   				TextColor: jsii.String("textColor"),
//   			},
//
//   			// the properties below are optional
//   			LogoUploadedAt: jsii.String("logoUploadedAt"),
//   		},
//
//   		// the properties below are optional
//   		Description: jsii.String("description"),
//   	},
//
//   	// the properties below are optional
//   	IncludedProductArns: &[]*string{
//   		jsii.String("includedProductArns"),
//   	},
//   	LogoUri: jsii.String("logoUri"),
//   	RumAppMonitorName: jsii.String("rumAppMonitorName"),
//   	Tags: &[]CfnTag{
//   		&CfnTag{
//   			Key: jsii.String("key"),
//   			Value: jsii.String("value"),
//   		},
//   	},
//   })
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-apiportal-portal.html
//
type CfnPortal interface {
	awscdk.CfnResource
	awscdk.IInspectable
	interfacesawsapiportal.IPortalRef
	awscdk.ITaggableV2
	// The ARN of the ACM certificate.
	AttrEndpointConfigurationCertificateArn() *string
	// The domain name.
	AttrEndpointConfigurationDomainName() *string
	// The portal default domain name.
	//
	// Generated and managed by API Portal.
	AttrEndpointConfigurationPortalDefaultDomainName() *string
	// The portal domain hosted zone identifier.
	AttrEndpointConfigurationPortalDomainHostedZoneId() *string
	// The ARN of the portal.
	AttrPortalArn() *string
	// The timestamp when the logo was last uploaded.
	AttrPortalContentThemeLogoUploadedAt() *string
	// The portal identifier.
	AttrPortalId() *string
	// A user-written description of the changes made in the last published version of the portal.
	AttrPublishDescription() *string
	// The timestamp when the portal was last published.
	AttrPublishedAt() *string
	// The current publishing status of the portal.
	AttrPublishStatus() *string
	// Failure detail for the portal's publish status.
	AttrStatusException() awscdk.IResolvable
	// The reason the portal's last publish or disable failed.
	AttrStatusExceptionException() *string
	AttrStatusExceptionMessage() *string
	// The timestamp when the portal configuration was last modified.
	AttrUpdatedAt() *string
	// Represents an authorization configuration for a portal.
	Authorization() interface{}
	SetAuthorization(val interface{})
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
	// Represents an endpoint configuration for a portal.
	EndpointConfiguration() interface{}
	SetEndpointConfiguration(val interface{})
	Env() *interfaces.ResourceEnvironment
	// The ARNs of the products included in the portal.
	IncludedProductArns() *[]*string
	SetIncludedProductArns(val *[]*string)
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
	// The logo URI.
	LogoUri() *string
	SetLogoUri(val *string)
	// The tree node.
	Node() constructs.Node
	// Contains the content that is visible to portal consumers including the themes, display names, and description.
	PortalContent() interface{}
	SetPortalContent(val interface{})
	// A reference to a Portal resource.
	PortalRef() *interfacesawsapiportal.PortalReference
	// Return a string that will be resolved to a CloudFormation `{ Ref }` for this element.
	//
	// If, by any chance, the intrinsic reference of a resource is not a string, you could
	// coerce it to an IResolvable through `Lazy.any({ produce: resource.ref })`.
	Ref() *string
	// The name of the Amazon CloudWatch RUM app monitor.
	RumAppMonitorName() *string
	SetRumAppMonitorName(val *string)
	// The stack in which this element is defined.
	//
	// CfnElements must be defined within a stack scope (directly or indirectly).
	Stack() awscdk.Stack
	// The tags associated with a portal.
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

// The jsii proxy struct for CfnPortal
type jsiiProxy_CfnPortal struct {
	internal.Type__awscdkCfnResource
	internal.Type__awscdkIInspectable
	internal.Type__interfacesawsapiportalIPortalRef
	internal.Type__awscdkITaggableV2
}

func (j *jsiiProxy_CfnPortal) AttrEndpointConfigurationCertificateArn() *string {
	var returns *string
	_jsii_.Get(
		j,
		"attrEndpointConfigurationCertificateArn",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_CfnPortal) AttrEndpointConfigurationDomainName() *string {
	var returns *string
	_jsii_.Get(
		j,
		"attrEndpointConfigurationDomainName",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_CfnPortal) AttrEndpointConfigurationPortalDefaultDomainName() *string {
	var returns *string
	_jsii_.Get(
		j,
		"attrEndpointConfigurationPortalDefaultDomainName",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_CfnPortal) AttrEndpointConfigurationPortalDomainHostedZoneId() *string {
	var returns *string
	_jsii_.Get(
		j,
		"attrEndpointConfigurationPortalDomainHostedZoneId",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_CfnPortal) AttrPortalArn() *string {
	var returns *string
	_jsii_.Get(
		j,
		"attrPortalArn",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_CfnPortal) AttrPortalContentThemeLogoUploadedAt() *string {
	var returns *string
	_jsii_.Get(
		j,
		"attrPortalContentThemeLogoUploadedAt",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_CfnPortal) AttrPortalId() *string {
	var returns *string
	_jsii_.Get(
		j,
		"attrPortalId",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_CfnPortal) AttrPublishDescription() *string {
	var returns *string
	_jsii_.Get(
		j,
		"attrPublishDescription",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_CfnPortal) AttrPublishedAt() *string {
	var returns *string
	_jsii_.Get(
		j,
		"attrPublishedAt",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_CfnPortal) AttrPublishStatus() *string {
	var returns *string
	_jsii_.Get(
		j,
		"attrPublishStatus",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_CfnPortal) AttrStatusException() awscdk.IResolvable {
	var returns awscdk.IResolvable
	_jsii_.Get(
		j,
		"attrStatusException",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_CfnPortal) AttrStatusExceptionException() *string {
	var returns *string
	_jsii_.Get(
		j,
		"attrStatusExceptionException",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_CfnPortal) AttrStatusExceptionMessage() *string {
	var returns *string
	_jsii_.Get(
		j,
		"attrStatusExceptionMessage",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_CfnPortal) AttrUpdatedAt() *string {
	var returns *string
	_jsii_.Get(
		j,
		"attrUpdatedAt",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_CfnPortal) Authorization() interface{} {
	var returns interface{}
	_jsii_.Get(
		j,
		"authorization",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_CfnPortal) CdkTagManager() awscdk.TagManager {
	var returns awscdk.TagManager
	_jsii_.Get(
		j,
		"cdkTagManager",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_CfnPortal) CfnOptions() awscdk.ICfnResourceOptions {
	var returns awscdk.ICfnResourceOptions
	_jsii_.Get(
		j,
		"cfnOptions",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_CfnPortal) CfnProperties() *map[string]interface{} {
	var returns *map[string]interface{}
	_jsii_.Get(
		j,
		"cfnProperties",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_CfnPortal) CfnPropertyNames() *map[string]*string {
	var returns *map[string]*string
	_jsii_.Get(
		j,
		"cfnPropertyNames",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_CfnPortal) CfnResourceType() *string {
	var returns *string
	_jsii_.Get(
		j,
		"cfnResourceType",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_CfnPortal) CreationStack() *[]*string {
	var returns *[]*string
	_jsii_.Get(
		j,
		"creationStack",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_CfnPortal) EndpointConfiguration() interface{} {
	var returns interface{}
	_jsii_.Get(
		j,
		"endpointConfiguration",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_CfnPortal) Env() *interfaces.ResourceEnvironment {
	var returns *interfaces.ResourceEnvironment
	_jsii_.Get(
		j,
		"env",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_CfnPortal) IncludedProductArns() *[]*string {
	var returns *[]*string
	_jsii_.Get(
		j,
		"includedProductArns",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_CfnPortal) LogicalId() *string {
	var returns *string
	_jsii_.Get(
		j,
		"logicalId",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_CfnPortal) LogoUri() *string {
	var returns *string
	_jsii_.Get(
		j,
		"logoUri",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_CfnPortal) Node() constructs.Node {
	var returns constructs.Node
	_jsii_.Get(
		j,
		"node",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_CfnPortal) PortalContent() interface{} {
	var returns interface{}
	_jsii_.Get(
		j,
		"portalContent",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_CfnPortal) PortalRef() *interfacesawsapiportal.PortalReference {
	var returns *interfacesawsapiportal.PortalReference
	_jsii_.Get(
		j,
		"portalRef",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_CfnPortal) Ref() *string {
	var returns *string
	_jsii_.Get(
		j,
		"ref",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_CfnPortal) RumAppMonitorName() *string {
	var returns *string
	_jsii_.Get(
		j,
		"rumAppMonitorName",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_CfnPortal) Stack() awscdk.Stack {
	var returns awscdk.Stack
	_jsii_.Get(
		j,
		"stack",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_CfnPortal) Tags() *[]*awscdk.CfnTag {
	var returns *[]*awscdk.CfnTag
	_jsii_.Get(
		j,
		"tags",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_CfnPortal) UpdatedProperites() *map[string]interface{} {
	var returns *map[string]interface{}
	_jsii_.Get(
		j,
		"updatedProperites",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_CfnPortal) UpdatedProperties() *map[string]interface{} {
	var returns *map[string]interface{}
	_jsii_.Get(
		j,
		"updatedProperties",
		&returns,
	)
	return returns
}


// Create a new `AWS::APIPortal::Portal`.
func NewCfnPortal(scope constructs.Construct, id *string, props *CfnPortalProps) CfnPortal {
	_init_.Initialize()

	if err := validateNewCfnPortalParameters(scope, id, props); err != nil {
		panic(err)
	}
	j := jsiiProxy_CfnPortal{}

	_jsii_.Create(
		"aws-cdk-lib.aws_apiportal.CfnPortal",
		[]interface{}{scope, id, props},
		&j,
	)

	return &j
}

// Create a new `AWS::APIPortal::Portal`.
func NewCfnPortal_Override(c CfnPortal, scope constructs.Construct, id *string, props *CfnPortalProps) {
	_init_.Initialize()

	_jsii_.Create(
		"aws-cdk-lib.aws_apiportal.CfnPortal",
		[]interface{}{scope, id, props},
		c,
	)
}

func (j *jsiiProxy_CfnPortal)SetAuthorization(val interface{}) {
	if err := j.validateSetAuthorizationParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"authorization",
		val,
	)
}

func (j *jsiiProxy_CfnPortal)SetEndpointConfiguration(val interface{}) {
	if err := j.validateSetEndpointConfigurationParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"endpointConfiguration",
		val,
	)
}

func (j *jsiiProxy_CfnPortal)SetIncludedProductArns(val *[]*string) {
	_jsii_.Set(
		j,
		"includedProductArns",
		val,
	)
}

func (j *jsiiProxy_CfnPortal)SetLogoUri(val *string) {
	_jsii_.Set(
		j,
		"logoUri",
		val,
	)
}

func (j *jsiiProxy_CfnPortal)SetPortalContent(val interface{}) {
	if err := j.validateSetPortalContentParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"portalContent",
		val,
	)
}

func (j *jsiiProxy_CfnPortal)SetRumAppMonitorName(val *string) {
	_jsii_.Set(
		j,
		"rumAppMonitorName",
		val,
	)
}

func (j *jsiiProxy_CfnPortal)SetTags(val *[]*awscdk.CfnTag) {
	if err := j.validateSetTagsParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"tags",
		val,
	)
}

func CfnPortal_ArnForPortal(resource interfacesawsapiportal.IPortalRef) *string {
	_init_.Initialize()

	if err := validateCfnPortal_ArnForPortalParameters(resource); err != nil {
		panic(err)
	}
	var returns *string

	_jsii_.StaticInvoke(
		"aws-cdk-lib.aws_apiportal.CfnPortal",
		"arnForPortal",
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
func CfnPortal_IsCfnElement(x interface{}) *bool {
	_init_.Initialize()

	if err := validateCfnPortal_IsCfnElementParameters(x); err != nil {
		panic(err)
	}
	var returns *bool

	_jsii_.StaticInvoke(
		"aws-cdk-lib.aws_apiportal.CfnPortal",
		"isCfnElement",
		[]interface{}{x},
		&returns,
	)

	return returns
}

// Checks whether the given object is a CfnPortal.
func CfnPortal_IsCfnPortal(x interface{}) *bool {
	_init_.Initialize()

	if err := validateCfnPortal_IsCfnPortalParameters(x); err != nil {
		panic(err)
	}
	var returns *bool

	_jsii_.StaticInvoke(
		"aws-cdk-lib.aws_apiportal.CfnPortal",
		"isCfnPortal",
		[]interface{}{x},
		&returns,
	)

	return returns
}

// Check whether the given object is a CfnResource.
func CfnPortal_IsCfnResource(x interface{}) *bool {
	_init_.Initialize()

	if err := validateCfnPortal_IsCfnResourceParameters(x); err != nil {
		panic(err)
	}
	var returns *bool

	_jsii_.StaticInvoke(
		"aws-cdk-lib.aws_apiportal.CfnPortal",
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
func CfnPortal_IsConstruct(x interface{}) *bool {
	_init_.Initialize()

	if err := validateCfnPortal_IsConstructParameters(x); err != nil {
		panic(err)
	}
	var returns *bool

	_jsii_.StaticInvoke(
		"aws-cdk-lib.aws_apiportal.CfnPortal",
		"isConstruct",
		[]interface{}{x},
		&returns,
	)

	return returns
}

func CfnPortal_CFN_RESOURCE_TYPE_NAME() *string {
	_init_.Initialize()
	var returns *string
	_jsii_.StaticGet(
		"aws-cdk-lib.aws_apiportal.CfnPortal",
		"CFN_RESOURCE_TYPE_NAME",
		&returns,
	)
	return returns
}

func (c *jsiiProxy_CfnPortal) AddDeletionOverride(path *string) {
	if err := c.validateAddDeletionOverrideParameters(path); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		c,
		"addDeletionOverride",
		[]interface{}{path},
	)
}

func (c *jsiiProxy_CfnPortal) AddDependency(target awscdk.CfnResource) {
	if err := c.validateAddDependencyParameters(target); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		c,
		"addDependency",
		[]interface{}{target},
	)
}

func (c *jsiiProxy_CfnPortal) AddDependsOn(target awscdk.CfnResource) {
	if err := c.validateAddDependsOnParameters(target); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		c,
		"addDependsOn",
		[]interface{}{target},
	)
}

func (c *jsiiProxy_CfnPortal) AddMetadata(key *string, value interface{}) {
	if err := c.validateAddMetadataParameters(key, value); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		c,
		"addMetadata",
		[]interface{}{key, value},
	)
}

func (c *jsiiProxy_CfnPortal) AddOverride(path *string, value interface{}) {
	if err := c.validateAddOverrideParameters(path, value); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		c,
		"addOverride",
		[]interface{}{path, value},
	)
}

func (c *jsiiProxy_CfnPortal) AddPropertyDeletionOverride(propertyPath *string) {
	if err := c.validateAddPropertyDeletionOverrideParameters(propertyPath); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		c,
		"addPropertyDeletionOverride",
		[]interface{}{propertyPath},
	)
}

func (c *jsiiProxy_CfnPortal) AddPropertyOverride(propertyPath *string, value interface{}) {
	if err := c.validateAddPropertyOverrideParameters(propertyPath, value); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		c,
		"addPropertyOverride",
		[]interface{}{propertyPath, value},
	)
}

func (c *jsiiProxy_CfnPortal) AddResourceDependency(target awscdk.CfnResource, reason *string) {
	if err := c.validateAddResourceDependencyParameters(target); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		c,
		"addResourceDependency",
		[]interface{}{target, reason},
	)
}

func (c *jsiiProxy_CfnPortal) ApplyCrossStackReferenceStrength(strength awscdk.ReferenceStrength) {
	if err := c.validateApplyCrossStackReferenceStrengthParameters(strength); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		c,
		"applyCrossStackReferenceStrength",
		[]interface{}{strength},
	)
}

func (c *jsiiProxy_CfnPortal) ApplyRemovalPolicy(policy awscdk.RemovalPolicy, options *awscdk.RemovalPolicyOptions) {
	if err := c.validateApplyRemovalPolicyParameters(options); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		c,
		"applyRemovalPolicy",
		[]interface{}{policy, options},
	)
}

func (c *jsiiProxy_CfnPortal) CfnPropertyName(cdkPropertyName *string) *string {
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

func (c *jsiiProxy_CfnPortal) GetAtt(attributeName *string, typeHint awscdk.ResolutionTypeHint) awscdk.Reference {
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

func (c *jsiiProxy_CfnPortal) GetMetadata(key *string) interface{} {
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

func (c *jsiiProxy_CfnPortal) Inspect(inspector awscdk.TreeInspector) {
	if err := c.validateInspectParameters(inspector); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		c,
		"inspect",
		[]interface{}{inspector},
	)
}

func (c *jsiiProxy_CfnPortal) ObtainDependencies() *[]interface{} {
	var returns *[]interface{}

	_jsii_.Invoke(
		c,
		"obtainDependencies",
		nil, // no parameters
		&returns,
	)

	return returns
}

func (c *jsiiProxy_CfnPortal) OverrideLogicalId(newLogicalId *string) {
	if err := c.validateOverrideLogicalIdParameters(newLogicalId); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		c,
		"overrideLogicalId",
		[]interface{}{newLogicalId},
	)
}

func (c *jsiiProxy_CfnPortal) RemoveDependency(target awscdk.CfnResource) {
	if err := c.validateRemoveDependencyParameters(target); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		c,
		"removeDependency",
		[]interface{}{target},
	)
}

func (c *jsiiProxy_CfnPortal) RemoveResourceDependency(target awscdk.CfnResource) {
	if err := c.validateRemoveResourceDependencyParameters(target); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		c,
		"removeResourceDependency",
		[]interface{}{target},
	)
}

func (c *jsiiProxy_CfnPortal) RenderProperties(props *map[string]interface{}) *map[string]interface{} {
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

func (c *jsiiProxy_CfnPortal) ReplaceDependency(target awscdk.CfnResource, newTarget awscdk.CfnResource) {
	if err := c.validateReplaceDependencyParameters(target, newTarget); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		c,
		"replaceDependency",
		[]interface{}{target, newTarget},
	)
}

func (c *jsiiProxy_CfnPortal) ShouldSynthesize() *bool {
	var returns *bool

	_jsii_.Invoke(
		c,
		"shouldSynthesize",
		nil, // no parameters
		&returns,
	)

	return returns
}

func (c *jsiiProxy_CfnPortal) ToString() *string {
	var returns *string

	_jsii_.Invoke(
		c,
		"toString",
		nil, // no parameters
		&returns,
	)

	return returns
}

func (c *jsiiProxy_CfnPortal) ValidateProperties(_properties interface{}) {
	if err := c.validateValidatePropertiesParameters(_properties); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		c,
		"validateProperties",
		[]interface{}{_properties},
	)
}

func (c *jsiiProxy_CfnPortal) With(mixins ...constructs.IMixin) constructs.IConstruct {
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

