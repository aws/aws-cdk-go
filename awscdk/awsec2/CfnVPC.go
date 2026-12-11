package awsec2

import (
	_init_ "github.com/aws/aws-cdk-go/awscdk/v2/jsii"
	_jsii_ "github.com/aws/jsii-runtime-go/runtime"

	"github.com/aws/aws-cdk-go/awscdk/v2"
	"github.com/aws/aws-cdk-go/awscdk/v2/awsec2/internal"
	"github.com/aws/aws-cdk-go/awscdk/v2/interfaces"
	"github.com/aws/aws-cdk-go/awscdk/v2/interfaces/interfacesawsec2"
	"github.com/aws/constructs-go/constructs/v10"
)

// Specifies a virtual private cloud (VPC).
//
// A VPC must have an associated IPv4 CIDR block. You can specify an IPv4 CIDR block or an IPAM-allocated IPv4 CIDR block. To associate an IPv6 CIDR block with the VPC, see [AWS::EC2::VPCCidrBlock](https://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-ec2-vpccidrblock.html) .
//
// For more information, see [Virtual private clouds (VPC)](https://docs.aws.amazon.com/vpc/latest/userguide/configure-your-vpc.html) in the *Amazon VPC User Guide* .
//
// Example:
//   var cfnTemplate CfnInclude
//
//   // using from*Attributes()
//   var privateCfnSubnet1 CfnSubnet
//   var privateCfnSubnet2 CfnSubnet
//
//
//   // using from*Name()
//   cfnBucket := cfnTemplate.GetResource(jsii.String("Bucket")).(CfnBucket)
//   bucket := s3.Bucket_FromBucketName(this, jsii.String("L2Bucket"), cfnBucket.ref)
//
//   // using from*Arn()
//   cfnKey := cfnTemplate.GetResource(jsii.String("Key")).(CfnKey)
//   key := kms.Key_FromKeyArn(this, jsii.String("L2Key"), cfnKey.attrArn)
//   cfnVpc := cfnTemplate.GetResource(jsii.String("Vpc")).(CfnVPC)
//   vpc := ec2.Vpc_FromVpcAttributes(this, jsii.String("L2Vpc"), &VpcAttributes{
//   	VpcId: cfnVpc.ref,
//   	AvailabilityZones: core.Fn_GetAzs(),
//   	PrivateSubnetIds: &[]*string{
//   		privateCfnSubnet1.ref,
//   		privateCfnSubnet2.ref,
//   	},
//   })
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-ec2-vpc.html
//
type CfnVPC interface {
	awscdk.CfnResource
	awscdk.IInspectable
	interfacesawsec2.IVPCRef
	awscdk.ITaggable
	// The primary IPv4 CIDR block for the VPC.
	//
	// For example, 10.0.0.0/16.
	AttrCidrBlock() *string
	// The association IDs of the IPv4 CIDR blocks for the VPC.
	//
	// For example, [ vpc-cidr-assoc-0280ab6b ].
	AttrCidrBlockAssociations() *[]*string
	// The ID of the default network ACL for the VPC.
	//
	// For example, acl-814dafe3.
	AttrDefaultNetworkAcl() *string
	// The ID of the default security group for the VPC.
	//
	// For example, sg-b178e0d3.
	AttrDefaultSecurityGroup() *string
	// The IPv6 CIDR blocks for the VPC.
	//
	// For example, [ 2001:db8:1234:1a00::/56 ].
	AttrIpv6CidrBlocks() *[]*string
	// Describes the exclusion configurations for various resource types in VPC Encryption Control.
	//
	// For more information, see [Enforce VPC encryption in transit](https://docs.aws.amazon.com/vpc/latest/userguide/vpc-encryption-controls.html) in the *Amazon VPC User Guide*.
	AttrVpcEncryptionControlResourceExclusions() awscdk.IResolvable
	// Describes an exclusion configuration for VPC Encryption Control.
	//
	// For more information, see [Enforce VPC encryption in transit](https://docs.aws.amazon.com/vpc/latest/userguide/vpc-encryption-controls.html) in the *Amazon VPC User Guide*.
	AttrVpcEncryptionControlResourceExclusionsEgressOnlyInternetGateway() awscdk.IResolvable
	// The current state of the exclusion configuration.
	AttrVpcEncryptionControlResourceExclusionsEgressOnlyInternetGatewayState() *string
	// A message providing additional information about the exclusion state.
	AttrVpcEncryptionControlResourceExclusionsEgressOnlyInternetGatewayStateMessage() *string
	// Describes an exclusion configuration for VPC Encryption Control.
	//
	// For more information, see [Enforce VPC encryption in transit](https://docs.aws.amazon.com/vpc/latest/userguide/vpc-encryption-controls.html) in the *Amazon VPC User Guide*.
	AttrVpcEncryptionControlResourceExclusionsElasticFileSystem() awscdk.IResolvable
	// The current state of the exclusion configuration.
	AttrVpcEncryptionControlResourceExclusionsElasticFileSystemState() *string
	// A message providing additional information about the exclusion state.
	AttrVpcEncryptionControlResourceExclusionsElasticFileSystemStateMessage() *string
	// Describes an exclusion configuration for VPC Encryption Control.
	//
	// For more information, see [Enforce VPC encryption in transit](https://docs.aws.amazon.com/vpc/latest/userguide/vpc-encryption-controls.html) in the *Amazon VPC User Guide*.
	AttrVpcEncryptionControlResourceExclusionsInternetGateway() awscdk.IResolvable
	// The current state of the exclusion configuration.
	AttrVpcEncryptionControlResourceExclusionsInternetGatewayState() *string
	// A message providing additional information about the exclusion state.
	AttrVpcEncryptionControlResourceExclusionsInternetGatewayStateMessage() *string
	// Describes an exclusion configuration for VPC Encryption Control.
	//
	// For more information, see [Enforce VPC encryption in transit](https://docs.aws.amazon.com/vpc/latest/userguide/vpc-encryption-controls.html) in the *Amazon VPC User Guide*.
	AttrVpcEncryptionControlResourceExclusionsLambda() awscdk.IResolvable
	// The current state of the exclusion configuration.
	AttrVpcEncryptionControlResourceExclusionsLambdaState() *string
	// A message providing additional information about the exclusion state.
	AttrVpcEncryptionControlResourceExclusionsLambdaStateMessage() *string
	// Describes an exclusion configuration for VPC Encryption Control.
	//
	// For more information, see [Enforce VPC encryption in transit](https://docs.aws.amazon.com/vpc/latest/userguide/vpc-encryption-controls.html) in the *Amazon VPC User Guide*.
	AttrVpcEncryptionControlResourceExclusionsNatGateway() awscdk.IResolvable
	// The current state of the exclusion configuration.
	AttrVpcEncryptionControlResourceExclusionsNatGatewayState() *string
	// A message providing additional information about the exclusion state.
	AttrVpcEncryptionControlResourceExclusionsNatGatewayStateMessage() *string
	// Describes an exclusion configuration for VPC Encryption Control.
	//
	// For more information, see [Enforce VPC encryption in transit](https://docs.aws.amazon.com/vpc/latest/userguide/vpc-encryption-controls.html) in the *Amazon VPC User Guide*.
	AttrVpcEncryptionControlResourceExclusionsVirtualPrivateGateway() awscdk.IResolvable
	// The current state of the exclusion configuration.
	AttrVpcEncryptionControlResourceExclusionsVirtualPrivateGatewayState() *string
	// A message providing additional information about the exclusion state.
	AttrVpcEncryptionControlResourceExclusionsVirtualPrivateGatewayStateMessage() *string
	// Describes an exclusion configuration for VPC Encryption Control.
	//
	// For more information, see [Enforce VPC encryption in transit](https://docs.aws.amazon.com/vpc/latest/userguide/vpc-encryption-controls.html) in the *Amazon VPC User Guide*.
	AttrVpcEncryptionControlResourceExclusionsVpcLattice() awscdk.IResolvable
	// The current state of the exclusion configuration.
	AttrVpcEncryptionControlResourceExclusionsVpcLatticeState() *string
	// A message providing additional information about the exclusion state.
	AttrVpcEncryptionControlResourceExclusionsVpcLatticeStateMessage() *string
	// Describes an exclusion configuration for VPC Encryption Control.
	//
	// For more information, see [Enforce VPC encryption in transit](https://docs.aws.amazon.com/vpc/latest/userguide/vpc-encryption-controls.html) in the *Amazon VPC User Guide*.
	AttrVpcEncryptionControlResourceExclusionsVpcPeering() awscdk.IResolvable
	// The current state of the exclusion configuration.
	AttrVpcEncryptionControlResourceExclusionsVpcPeeringState() *string
	// A message providing additional information about the exclusion state.
	AttrVpcEncryptionControlResourceExclusionsVpcPeeringStateMessage() *string
	// The current state of the VPC Encryption Control configuration.
	AttrVpcEncryptionControlState() *string
	// A message providing additional information about the encryption control state.
	AttrVpcEncryptionControlStateMessage() *string
	// The ID of the VPC Encryption Control configuration.
	AttrVpcEncryptionControlVpcEncryptionControlId() *string
	// The ID of the VPC associated with the encryption control configuration.
	AttrVpcEncryptionControlVpcId() *string
	// The ID of the VPC.
	AttrVpcId() *string
	// Options for this resource, such as condition, update policy etc.
	CfnOptions() awscdk.ICfnResourceOptions
	CfnProperties() *map[string]interface{}
	CfnPropertyNames() *map[string]*string
	// AWS resource type.
	CfnResourceType() *string
	// The IPv4 network range for the VPC, in CIDR notation.
	CidrBlock() *string
	SetCidrBlock(val *string)
	// Returns: the stack trace of the point where this Resource was created from, sourced
	// from the +metadata+ entry typed +aws:cdk:logicalId+, and with the bottom-most
	// node +internal+ entries filtered.
	CreationStack() *[]*string
	// Indicates whether the instances launched in the VPC get DNS hostnames.
	EnableDnsHostnames() interface{}
	SetEnableDnsHostnames(val interface{})
	// Indicates whether the DNS resolution is supported for the VPC.
	EnableDnsSupport() interface{}
	SetEnableDnsSupport(val interface{})
	Env() *interfaces.ResourceEnvironment
	// The allowed tenancy of instances launched into the VPC.
	InstanceTenancy() *string
	SetInstanceTenancy(val *string)
	// The ID of an IPv4 IPAM pool you want to use for allocating this VPC's CIDR.
	Ipv4IpamPoolId() *string
	SetIpv4IpamPoolId(val *string)
	// The netmask length of the IPv4 CIDR you want to allocate to this VPC from an Amazon VPC IP Address Manager (IPAM) pool.
	Ipv4NetmaskLength() *float64
	SetIpv4NetmaskLength(val *float64)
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
	// Return a string that will be resolved to a CloudFormation `{ Ref }` for this element.
	//
	// If, by any chance, the intrinsic reference of a resource is not a string, you could
	// coerce it to an IResolvable through `Lazy.any({ produce: resource.ref })`.
	Ref() *string
	// The stack in which this element is defined.
	//
	// CfnElements must be defined within a stack scope (directly or indirectly).
	Stack() awscdk.Stack
	// Tag Manager which manages the tags for this resource.
	Tags() awscdk.TagManager
	// The tags for the VPC.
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
	// Describes the configuration and state of VPC encryption controls.
	VpcEncryptionControl() interface{}
	SetVpcEncryptionControl(val interface{})
	// A reference to a VPC resource.
	VpcRef() *interfacesawsec2.VPCReference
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

// The jsii proxy struct for CfnVPC
type jsiiProxy_CfnVPC struct {
	internal.Type__awscdkCfnResource
	internal.Type__awscdkIInspectable
	internal.Type__interfacesawsec2IVPCRef
	internal.Type__awscdkITaggable
}

func (j *jsiiProxy_CfnVPC) AttrCidrBlock() *string {
	var returns *string
	_jsii_.Get(
		j,
		"attrCidrBlock",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_CfnVPC) AttrCidrBlockAssociations() *[]*string {
	var returns *[]*string
	_jsii_.Get(
		j,
		"attrCidrBlockAssociations",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_CfnVPC) AttrDefaultNetworkAcl() *string {
	var returns *string
	_jsii_.Get(
		j,
		"attrDefaultNetworkAcl",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_CfnVPC) AttrDefaultSecurityGroup() *string {
	var returns *string
	_jsii_.Get(
		j,
		"attrDefaultSecurityGroup",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_CfnVPC) AttrIpv6CidrBlocks() *[]*string {
	var returns *[]*string
	_jsii_.Get(
		j,
		"attrIpv6CidrBlocks",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_CfnVPC) AttrVpcEncryptionControlResourceExclusions() awscdk.IResolvable {
	var returns awscdk.IResolvable
	_jsii_.Get(
		j,
		"attrVpcEncryptionControlResourceExclusions",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_CfnVPC) AttrVpcEncryptionControlResourceExclusionsEgressOnlyInternetGateway() awscdk.IResolvable {
	var returns awscdk.IResolvable
	_jsii_.Get(
		j,
		"attrVpcEncryptionControlResourceExclusionsEgressOnlyInternetGateway",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_CfnVPC) AttrVpcEncryptionControlResourceExclusionsEgressOnlyInternetGatewayState() *string {
	var returns *string
	_jsii_.Get(
		j,
		"attrVpcEncryptionControlResourceExclusionsEgressOnlyInternetGatewayState",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_CfnVPC) AttrVpcEncryptionControlResourceExclusionsEgressOnlyInternetGatewayStateMessage() *string {
	var returns *string
	_jsii_.Get(
		j,
		"attrVpcEncryptionControlResourceExclusionsEgressOnlyInternetGatewayStateMessage",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_CfnVPC) AttrVpcEncryptionControlResourceExclusionsElasticFileSystem() awscdk.IResolvable {
	var returns awscdk.IResolvable
	_jsii_.Get(
		j,
		"attrVpcEncryptionControlResourceExclusionsElasticFileSystem",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_CfnVPC) AttrVpcEncryptionControlResourceExclusionsElasticFileSystemState() *string {
	var returns *string
	_jsii_.Get(
		j,
		"attrVpcEncryptionControlResourceExclusionsElasticFileSystemState",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_CfnVPC) AttrVpcEncryptionControlResourceExclusionsElasticFileSystemStateMessage() *string {
	var returns *string
	_jsii_.Get(
		j,
		"attrVpcEncryptionControlResourceExclusionsElasticFileSystemStateMessage",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_CfnVPC) AttrVpcEncryptionControlResourceExclusionsInternetGateway() awscdk.IResolvable {
	var returns awscdk.IResolvable
	_jsii_.Get(
		j,
		"attrVpcEncryptionControlResourceExclusionsInternetGateway",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_CfnVPC) AttrVpcEncryptionControlResourceExclusionsInternetGatewayState() *string {
	var returns *string
	_jsii_.Get(
		j,
		"attrVpcEncryptionControlResourceExclusionsInternetGatewayState",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_CfnVPC) AttrVpcEncryptionControlResourceExclusionsInternetGatewayStateMessage() *string {
	var returns *string
	_jsii_.Get(
		j,
		"attrVpcEncryptionControlResourceExclusionsInternetGatewayStateMessage",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_CfnVPC) AttrVpcEncryptionControlResourceExclusionsLambda() awscdk.IResolvable {
	var returns awscdk.IResolvable
	_jsii_.Get(
		j,
		"attrVpcEncryptionControlResourceExclusionsLambda",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_CfnVPC) AttrVpcEncryptionControlResourceExclusionsLambdaState() *string {
	var returns *string
	_jsii_.Get(
		j,
		"attrVpcEncryptionControlResourceExclusionsLambdaState",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_CfnVPC) AttrVpcEncryptionControlResourceExclusionsLambdaStateMessage() *string {
	var returns *string
	_jsii_.Get(
		j,
		"attrVpcEncryptionControlResourceExclusionsLambdaStateMessage",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_CfnVPC) AttrVpcEncryptionControlResourceExclusionsNatGateway() awscdk.IResolvable {
	var returns awscdk.IResolvable
	_jsii_.Get(
		j,
		"attrVpcEncryptionControlResourceExclusionsNatGateway",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_CfnVPC) AttrVpcEncryptionControlResourceExclusionsNatGatewayState() *string {
	var returns *string
	_jsii_.Get(
		j,
		"attrVpcEncryptionControlResourceExclusionsNatGatewayState",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_CfnVPC) AttrVpcEncryptionControlResourceExclusionsNatGatewayStateMessage() *string {
	var returns *string
	_jsii_.Get(
		j,
		"attrVpcEncryptionControlResourceExclusionsNatGatewayStateMessage",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_CfnVPC) AttrVpcEncryptionControlResourceExclusionsVirtualPrivateGateway() awscdk.IResolvable {
	var returns awscdk.IResolvable
	_jsii_.Get(
		j,
		"attrVpcEncryptionControlResourceExclusionsVirtualPrivateGateway",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_CfnVPC) AttrVpcEncryptionControlResourceExclusionsVirtualPrivateGatewayState() *string {
	var returns *string
	_jsii_.Get(
		j,
		"attrVpcEncryptionControlResourceExclusionsVirtualPrivateGatewayState",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_CfnVPC) AttrVpcEncryptionControlResourceExclusionsVirtualPrivateGatewayStateMessage() *string {
	var returns *string
	_jsii_.Get(
		j,
		"attrVpcEncryptionControlResourceExclusionsVirtualPrivateGatewayStateMessage",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_CfnVPC) AttrVpcEncryptionControlResourceExclusionsVpcLattice() awscdk.IResolvable {
	var returns awscdk.IResolvable
	_jsii_.Get(
		j,
		"attrVpcEncryptionControlResourceExclusionsVpcLattice",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_CfnVPC) AttrVpcEncryptionControlResourceExclusionsVpcLatticeState() *string {
	var returns *string
	_jsii_.Get(
		j,
		"attrVpcEncryptionControlResourceExclusionsVpcLatticeState",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_CfnVPC) AttrVpcEncryptionControlResourceExclusionsVpcLatticeStateMessage() *string {
	var returns *string
	_jsii_.Get(
		j,
		"attrVpcEncryptionControlResourceExclusionsVpcLatticeStateMessage",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_CfnVPC) AttrVpcEncryptionControlResourceExclusionsVpcPeering() awscdk.IResolvable {
	var returns awscdk.IResolvable
	_jsii_.Get(
		j,
		"attrVpcEncryptionControlResourceExclusionsVpcPeering",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_CfnVPC) AttrVpcEncryptionControlResourceExclusionsVpcPeeringState() *string {
	var returns *string
	_jsii_.Get(
		j,
		"attrVpcEncryptionControlResourceExclusionsVpcPeeringState",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_CfnVPC) AttrVpcEncryptionControlResourceExclusionsVpcPeeringStateMessage() *string {
	var returns *string
	_jsii_.Get(
		j,
		"attrVpcEncryptionControlResourceExclusionsVpcPeeringStateMessage",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_CfnVPC) AttrVpcEncryptionControlState() *string {
	var returns *string
	_jsii_.Get(
		j,
		"attrVpcEncryptionControlState",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_CfnVPC) AttrVpcEncryptionControlStateMessage() *string {
	var returns *string
	_jsii_.Get(
		j,
		"attrVpcEncryptionControlStateMessage",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_CfnVPC) AttrVpcEncryptionControlVpcEncryptionControlId() *string {
	var returns *string
	_jsii_.Get(
		j,
		"attrVpcEncryptionControlVpcEncryptionControlId",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_CfnVPC) AttrVpcEncryptionControlVpcId() *string {
	var returns *string
	_jsii_.Get(
		j,
		"attrVpcEncryptionControlVpcId",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_CfnVPC) AttrVpcId() *string {
	var returns *string
	_jsii_.Get(
		j,
		"attrVpcId",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_CfnVPC) CfnOptions() awscdk.ICfnResourceOptions {
	var returns awscdk.ICfnResourceOptions
	_jsii_.Get(
		j,
		"cfnOptions",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_CfnVPC) CfnProperties() *map[string]interface{} {
	var returns *map[string]interface{}
	_jsii_.Get(
		j,
		"cfnProperties",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_CfnVPC) CfnPropertyNames() *map[string]*string {
	var returns *map[string]*string
	_jsii_.Get(
		j,
		"cfnPropertyNames",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_CfnVPC) CfnResourceType() *string {
	var returns *string
	_jsii_.Get(
		j,
		"cfnResourceType",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_CfnVPC) CidrBlock() *string {
	var returns *string
	_jsii_.Get(
		j,
		"cidrBlock",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_CfnVPC) CreationStack() *[]*string {
	var returns *[]*string
	_jsii_.Get(
		j,
		"creationStack",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_CfnVPC) EnableDnsHostnames() interface{} {
	var returns interface{}
	_jsii_.Get(
		j,
		"enableDnsHostnames",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_CfnVPC) EnableDnsSupport() interface{} {
	var returns interface{}
	_jsii_.Get(
		j,
		"enableDnsSupport",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_CfnVPC) Env() *interfaces.ResourceEnvironment {
	var returns *interfaces.ResourceEnvironment
	_jsii_.Get(
		j,
		"env",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_CfnVPC) InstanceTenancy() *string {
	var returns *string
	_jsii_.Get(
		j,
		"instanceTenancy",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_CfnVPC) Ipv4IpamPoolId() *string {
	var returns *string
	_jsii_.Get(
		j,
		"ipv4IpamPoolId",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_CfnVPC) Ipv4NetmaskLength() *float64 {
	var returns *float64
	_jsii_.Get(
		j,
		"ipv4NetmaskLength",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_CfnVPC) LogicalId() *string {
	var returns *string
	_jsii_.Get(
		j,
		"logicalId",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_CfnVPC) Node() constructs.Node {
	var returns constructs.Node
	_jsii_.Get(
		j,
		"node",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_CfnVPC) Ref() *string {
	var returns *string
	_jsii_.Get(
		j,
		"ref",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_CfnVPC) Stack() awscdk.Stack {
	var returns awscdk.Stack
	_jsii_.Get(
		j,
		"stack",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_CfnVPC) Tags() awscdk.TagManager {
	var returns awscdk.TagManager
	_jsii_.Get(
		j,
		"tags",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_CfnVPC) TagsRaw() *[]*awscdk.CfnTag {
	var returns *[]*awscdk.CfnTag
	_jsii_.Get(
		j,
		"tagsRaw",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_CfnVPC) UpdatedProperites() *map[string]interface{} {
	var returns *map[string]interface{}
	_jsii_.Get(
		j,
		"updatedProperites",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_CfnVPC) UpdatedProperties() *map[string]interface{} {
	var returns *map[string]interface{}
	_jsii_.Get(
		j,
		"updatedProperties",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_CfnVPC) VpcEncryptionControl() interface{} {
	var returns interface{}
	_jsii_.Get(
		j,
		"vpcEncryptionControl",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_CfnVPC) VpcRef() *interfacesawsec2.VPCReference {
	var returns *interfacesawsec2.VPCReference
	_jsii_.Get(
		j,
		"vpcRef",
		&returns,
	)
	return returns
}


// Create a new `AWS::EC2::VPC`.
func NewCfnVPC(scope constructs.Construct, id *string, props *CfnVPCProps) CfnVPC {
	_init_.Initialize()

	if err := validateNewCfnVPCParameters(scope, id, props); err != nil {
		panic(err)
	}
	j := jsiiProxy_CfnVPC{}

	_jsii_.Create(
		"aws-cdk-lib.aws_ec2.CfnVPC",
		[]interface{}{scope, id, props},
		&j,
	)

	return &j
}

// Create a new `AWS::EC2::VPC`.
func NewCfnVPC_Override(c CfnVPC, scope constructs.Construct, id *string, props *CfnVPCProps) {
	_init_.Initialize()

	_jsii_.Create(
		"aws-cdk-lib.aws_ec2.CfnVPC",
		[]interface{}{scope, id, props},
		c,
	)
}

func (j *jsiiProxy_CfnVPC)SetCidrBlock(val *string) {
	_jsii_.Set(
		j,
		"cidrBlock",
		val,
	)
}

func (j *jsiiProxy_CfnVPC)SetEnableDnsHostnames(val interface{}) {
	if err := j.validateSetEnableDnsHostnamesParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"enableDnsHostnames",
		val,
	)
}

func (j *jsiiProxy_CfnVPC)SetEnableDnsSupport(val interface{}) {
	if err := j.validateSetEnableDnsSupportParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"enableDnsSupport",
		val,
	)
}

func (j *jsiiProxy_CfnVPC)SetInstanceTenancy(val *string) {
	_jsii_.Set(
		j,
		"instanceTenancy",
		val,
	)
}

func (j *jsiiProxy_CfnVPC)SetIpv4IpamPoolId(val *string) {
	_jsii_.Set(
		j,
		"ipv4IpamPoolId",
		val,
	)
}

func (j *jsiiProxy_CfnVPC)SetIpv4NetmaskLength(val *float64) {
	_jsii_.Set(
		j,
		"ipv4NetmaskLength",
		val,
	)
}

func (j *jsiiProxy_CfnVPC)SetTagsRaw(val *[]*awscdk.CfnTag) {
	if err := j.validateSetTagsRawParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"tagsRaw",
		val,
	)
}

func (j *jsiiProxy_CfnVPC)SetVpcEncryptionControl(val interface{}) {
	if err := j.validateSetVpcEncryptionControlParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"vpcEncryptionControl",
		val,
	)
}

func CfnVPC_ArnForVPC(resource interfacesawsec2.IVPCRef) *string {
	_init_.Initialize()

	if err := validateCfnVPC_ArnForVPCParameters(resource); err != nil {
		panic(err)
	}
	var returns *string

	_jsii_.StaticInvoke(
		"aws-cdk-lib.aws_ec2.CfnVPC",
		"arnForVPC",
		[]interface{}{resource},
		&returns,
	)

	return returns
}

// Creates a new IVPCRef from a vpcId.
func CfnVPC_FromVpcId(scope constructs.Construct, id *string, vpcId *string) interfacesawsec2.IVPCRef {
	_init_.Initialize()

	if err := validateCfnVPC_FromVpcIdParameters(scope, id, vpcId); err != nil {
		panic(err)
	}
	var returns interfacesawsec2.IVPCRef

	_jsii_.StaticInvoke(
		"aws-cdk-lib.aws_ec2.CfnVPC",
		"fromVpcId",
		[]interface{}{scope, id, vpcId},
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
func CfnVPC_IsCfnElement(x interface{}) *bool {
	_init_.Initialize()

	if err := validateCfnVPC_IsCfnElementParameters(x); err != nil {
		panic(err)
	}
	var returns *bool

	_jsii_.StaticInvoke(
		"aws-cdk-lib.aws_ec2.CfnVPC",
		"isCfnElement",
		[]interface{}{x},
		&returns,
	)

	return returns
}

// Check whether the given object is a CfnResource.
func CfnVPC_IsCfnResource(x interface{}) *bool {
	_init_.Initialize()

	if err := validateCfnVPC_IsCfnResourceParameters(x); err != nil {
		panic(err)
	}
	var returns *bool

	_jsii_.StaticInvoke(
		"aws-cdk-lib.aws_ec2.CfnVPC",
		"isCfnResource",
		[]interface{}{x},
		&returns,
	)

	return returns
}

// Checks whether the given object is a CfnVPC.
func CfnVPC_IsCfnVPC(x interface{}) *bool {
	_init_.Initialize()

	if err := validateCfnVPC_IsCfnVPCParameters(x); err != nil {
		panic(err)
	}
	var returns *bool

	_jsii_.StaticInvoke(
		"aws-cdk-lib.aws_ec2.CfnVPC",
		"isCfnVPC",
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
func CfnVPC_IsConstruct(x interface{}) *bool {
	_init_.Initialize()

	if err := validateCfnVPC_IsConstructParameters(x); err != nil {
		panic(err)
	}
	var returns *bool

	_jsii_.StaticInvoke(
		"aws-cdk-lib.aws_ec2.CfnVPC",
		"isConstruct",
		[]interface{}{x},
		&returns,
	)

	return returns
}

func CfnVPC_CFN_RESOURCE_TYPE_NAME() *string {
	_init_.Initialize()
	var returns *string
	_jsii_.StaticGet(
		"aws-cdk-lib.aws_ec2.CfnVPC",
		"CFN_RESOURCE_TYPE_NAME",
		&returns,
	)
	return returns
}

func (c *jsiiProxy_CfnVPC) AddDeletionOverride(path *string) {
	if err := c.validateAddDeletionOverrideParameters(path); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		c,
		"addDeletionOverride",
		[]interface{}{path},
	)
}

func (c *jsiiProxy_CfnVPC) AddDependency(target awscdk.CfnResource) {
	if err := c.validateAddDependencyParameters(target); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		c,
		"addDependency",
		[]interface{}{target},
	)
}

func (c *jsiiProxy_CfnVPC) AddDependsOn(target awscdk.CfnResource) {
	if err := c.validateAddDependsOnParameters(target); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		c,
		"addDependsOn",
		[]interface{}{target},
	)
}

func (c *jsiiProxy_CfnVPC) AddMetadata(key *string, value interface{}) {
	if err := c.validateAddMetadataParameters(key, value); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		c,
		"addMetadata",
		[]interface{}{key, value},
	)
}

func (c *jsiiProxy_CfnVPC) AddOverride(path *string, value interface{}) {
	if err := c.validateAddOverrideParameters(path, value); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		c,
		"addOverride",
		[]interface{}{path, value},
	)
}

func (c *jsiiProxy_CfnVPC) AddPropertyDeletionOverride(propertyPath *string) {
	if err := c.validateAddPropertyDeletionOverrideParameters(propertyPath); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		c,
		"addPropertyDeletionOverride",
		[]interface{}{propertyPath},
	)
}

func (c *jsiiProxy_CfnVPC) AddPropertyOverride(propertyPath *string, value interface{}) {
	if err := c.validateAddPropertyOverrideParameters(propertyPath, value); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		c,
		"addPropertyOverride",
		[]interface{}{propertyPath, value},
	)
}

func (c *jsiiProxy_CfnVPC) AddResourceDependency(target awscdk.CfnResource, reason *string) {
	if err := c.validateAddResourceDependencyParameters(target); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		c,
		"addResourceDependency",
		[]interface{}{target, reason},
	)
}

func (c *jsiiProxy_CfnVPC) ApplyCrossStackReferenceStrength(strength awscdk.ReferenceStrength) {
	if err := c.validateApplyCrossStackReferenceStrengthParameters(strength); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		c,
		"applyCrossStackReferenceStrength",
		[]interface{}{strength},
	)
}

func (c *jsiiProxy_CfnVPC) ApplyRemovalPolicy(policy awscdk.RemovalPolicy, options *awscdk.RemovalPolicyOptions) {
	if err := c.validateApplyRemovalPolicyParameters(options); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		c,
		"applyRemovalPolicy",
		[]interface{}{policy, options},
	)
}

func (c *jsiiProxy_CfnVPC) CfnPropertyName(cdkPropertyName *string) *string {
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

func (c *jsiiProxy_CfnVPC) GetAtt(attributeName *string, typeHint awscdk.ResolutionTypeHint) awscdk.Reference {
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

func (c *jsiiProxy_CfnVPC) GetMetadata(key *string) interface{} {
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

func (c *jsiiProxy_CfnVPC) Inspect(inspector awscdk.TreeInspector) {
	if err := c.validateInspectParameters(inspector); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		c,
		"inspect",
		[]interface{}{inspector},
	)
}

func (c *jsiiProxy_CfnVPC) ObtainDependencies() *[]interface{} {
	var returns *[]interface{}

	_jsii_.Invoke(
		c,
		"obtainDependencies",
		nil, // no parameters
		&returns,
	)

	return returns
}

func (c *jsiiProxy_CfnVPC) OverrideLogicalId(newLogicalId *string) {
	if err := c.validateOverrideLogicalIdParameters(newLogicalId); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		c,
		"overrideLogicalId",
		[]interface{}{newLogicalId},
	)
}

func (c *jsiiProxy_CfnVPC) RemoveDependency(target awscdk.CfnResource) {
	if err := c.validateRemoveDependencyParameters(target); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		c,
		"removeDependency",
		[]interface{}{target},
	)
}

func (c *jsiiProxy_CfnVPC) RemoveResourceDependency(target awscdk.CfnResource) {
	if err := c.validateRemoveResourceDependencyParameters(target); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		c,
		"removeResourceDependency",
		[]interface{}{target},
	)
}

func (c *jsiiProxy_CfnVPC) RenderProperties(props *map[string]interface{}) *map[string]interface{} {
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

func (c *jsiiProxy_CfnVPC) ReplaceDependency(target awscdk.CfnResource, newTarget awscdk.CfnResource) {
	if err := c.validateReplaceDependencyParameters(target, newTarget); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		c,
		"replaceDependency",
		[]interface{}{target, newTarget},
	)
}

func (c *jsiiProxy_CfnVPC) ShouldSynthesize() *bool {
	var returns *bool

	_jsii_.Invoke(
		c,
		"shouldSynthesize",
		nil, // no parameters
		&returns,
	)

	return returns
}

func (c *jsiiProxy_CfnVPC) ToString() *string {
	var returns *string

	_jsii_.Invoke(
		c,
		"toString",
		nil, // no parameters
		&returns,
	)

	return returns
}

func (c *jsiiProxy_CfnVPC) ValidateProperties(_properties interface{}) {
	if err := c.validateValidatePropertiesParameters(_properties); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		c,
		"validateProperties",
		[]interface{}{_properties},
	)
}

func (c *jsiiProxy_CfnVPC) With(mixins ...constructs.IMixin) constructs.IConstruct {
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

