package awsec2

import (
	_init_ "github.com/aws/aws-cdk-go/awscdkcfnpropertymixins/v2/jsii"
	_jsii_ "github.com/aws/jsii-runtime-go/runtime"

	"github.com/aws/aws-cdk-go/awscdk/v2"
	"github.com/aws/aws-cdk-go/awscdkcfnpropertymixins/v2"
	"github.com/aws/aws-cdk-go/awscdkcfnpropertymixins/v2/awsec2/internal"
	"github.com/aws/constructs-go/constructs/v10"
)

// Specifies a virtual private cloud (VPC).
//
// A VPC must have an associated IPv4 CIDR block. You can specify an IPv4 CIDR block or an IPAM-allocated IPv4 CIDR block. To associate an IPv6 CIDR block with the VPC, see [AWS::EC2::VPCCidrBlock](https://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-ec2-vpccidrblock.html) .
//
// For more information, see [Virtual private clouds (VPC)](https://docs.aws.amazon.com/vpc/latest/userguide/configure-your-vpc.html) in the *Amazon VPC User Guide* .
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import "github.com/aws/aws-cdk-go/awscdkcfnpropertymixins"
//   import cdk "github.com/aws/aws-cdk-go/awscdk"
//
//   var mergeStrategy IMergeStrategy
//
//   cfnVPCPropsMixin := awscdkcfnpropertymixins.Aws_ec2.NewCfnVPCPropsMixin(&CfnVPCMixinProps{
//   	CidrBlock: jsii.String("cidrBlock"),
//   	EnableDnsHostnames: jsii.Boolean(false),
//   	EnableDnsSupport: jsii.Boolean(false),
//   	InstanceTenancy: jsii.String("instanceTenancy"),
//   	Ipv4IpamPoolId: jsii.String("ipv4IpamPoolId"),
//   	Ipv4NetmaskLength: jsii.Number(123),
//   	Tags: &[]CfnTag{
//   		&CfnTag{
//   			Key: jsii.String("key"),
//   			Value: jsii.String("value"),
//   		},
//   	},
//   	VpcEncryptionControl: &VpcEncryptionControlProperty{
//   		EgressOnlyInternetGatewayExclusion: jsii.String("egressOnlyInternetGatewayExclusion"),
//   		ElasticFileSystemExclusion: jsii.String("elasticFileSystemExclusion"),
//   		InternetGatewayExclusion: jsii.String("internetGatewayExclusion"),
//   		LambdaExclusion: jsii.String("lambdaExclusion"),
//   		Mode: jsii.String("mode"),
//   		NatGatewayExclusion: jsii.String("natGatewayExclusion"),
//   		ResourceExclusions: &VpcEncryptionControlExclusionsProperty{
//   			EgressOnlyInternetGateway: &VpcEncryptionControlExclusionProperty{
//   				State: jsii.String("state"),
//   				StateMessage: jsii.String("stateMessage"),
//   			},
//   			ElasticFileSystem: &VpcEncryptionControlExclusionProperty{
//   				State: jsii.String("state"),
//   				StateMessage: jsii.String("stateMessage"),
//   			},
//   			InternetGateway: &VpcEncryptionControlExclusionProperty{
//   				State: jsii.String("state"),
//   				StateMessage: jsii.String("stateMessage"),
//   			},
//   			Lambda: &VpcEncryptionControlExclusionProperty{
//   				State: jsii.String("state"),
//   				StateMessage: jsii.String("stateMessage"),
//   			},
//   			NatGateway: &VpcEncryptionControlExclusionProperty{
//   				State: jsii.String("state"),
//   				StateMessage: jsii.String("stateMessage"),
//   			},
//   			VirtualPrivateGateway: &VpcEncryptionControlExclusionProperty{
//   				State: jsii.String("state"),
//   				StateMessage: jsii.String("stateMessage"),
//   			},
//   			VpcLattice: &VpcEncryptionControlExclusionProperty{
//   				State: jsii.String("state"),
//   				StateMessage: jsii.String("stateMessage"),
//   			},
//   			VpcPeering: &VpcEncryptionControlExclusionProperty{
//   				State: jsii.String("state"),
//   				StateMessage: jsii.String("stateMessage"),
//   			},
//   		},
//   		State: jsii.String("state"),
//   		StateMessage: jsii.String("stateMessage"),
//   		VirtualPrivateGatewayExclusion: jsii.String("virtualPrivateGatewayExclusion"),
//   		VpcEncryptionControlId: jsii.String("vpcEncryptionControlId"),
//   		VpcId: jsii.String("vpcId"),
//   		VpcLatticeExclusion: jsii.String("vpcLatticeExclusion"),
//   		VpcPeeringExclusion: jsii.String("vpcPeeringExclusion"),
//   	},
//   }, &CfnPropertyMixinOptions{
//   	Strategy: mergeStrategy,
//   })
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-ec2-vpc.html
//
type CfnVPCPropsMixin interface {
	awscdk.Mixin
	constructs.IMixin
	Props() *CfnVPCMixinProps
	Strategy() awscdk.IMergeStrategy
	// Apply the mixin properties to the construct.
	ApplyTo(construct constructs.IConstruct)
	// Check if this mixin supports the given construct.
	Supports(construct constructs.IConstruct) *bool
}

// The jsii proxy struct for CfnVPCPropsMixin
type jsiiProxy_CfnVPCPropsMixin struct {
	internal.Type__awscdkMixin
	internal.Type__constructsIMixin
}

func (j *jsiiProxy_CfnVPCPropsMixin) Props() *CfnVPCMixinProps {
	var returns *CfnVPCMixinProps
	_jsii_.Get(
		j,
		"props",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_CfnVPCPropsMixin) Strategy() awscdk.IMergeStrategy {
	var returns awscdk.IMergeStrategy
	_jsii_.Get(
		j,
		"strategy",
		&returns,
	)
	return returns
}


// Create a mixin to apply properties to `AWS::EC2::VPC`.
func NewCfnVPCPropsMixin(props *CfnVPCMixinProps, options *awscdkcfnpropertymixins.CfnPropertyMixinOptions) CfnVPCPropsMixin {
	_init_.Initialize()

	if err := validateNewCfnVPCPropsMixinParameters(props, options); err != nil {
		panic(err)
	}
	j := jsiiProxy_CfnVPCPropsMixin{}

	_jsii_.Create(
		"@aws-cdk/cfn-property-mixins.aws_ec2.CfnVPCPropsMixin",
		[]interface{}{props, options},
		&j,
	)

	return &j
}

// Create a mixin to apply properties to `AWS::EC2::VPC`.
func NewCfnVPCPropsMixin_Override(c CfnVPCPropsMixin, props *CfnVPCMixinProps, options *awscdkcfnpropertymixins.CfnPropertyMixinOptions) {
	_init_.Initialize()

	_jsii_.Create(
		"@aws-cdk/cfn-property-mixins.aws_ec2.CfnVPCPropsMixin",
		[]interface{}{props, options},
		c,
	)
}

// Checks if `x` is a Mixin.
//
// Returns: true if `x` is an object created from a class which extends `Mixin`.
func CfnVPCPropsMixin_IsMixin(x interface{}) *bool {
	_init_.Initialize()

	if err := validateCfnVPCPropsMixin_IsMixinParameters(x); err != nil {
		panic(err)
	}
	var returns *bool

	_jsii_.StaticInvoke(
		"@aws-cdk/cfn-property-mixins.aws_ec2.CfnVPCPropsMixin",
		"isMixin",
		[]interface{}{x},
		&returns,
	)

	return returns
}

func CfnVPCPropsMixin_CFN_PROPERTY_KEYS() *[]*string {
	_init_.Initialize()
	var returns *[]*string
	_jsii_.StaticGet(
		"@aws-cdk/cfn-property-mixins.aws_ec2.CfnVPCPropsMixin",
		"CFN_PROPERTY_KEYS",
		&returns,
	)
	return returns
}

func (c *jsiiProxy_CfnVPCPropsMixin) ApplyTo(construct constructs.IConstruct) {
	if err := c.validateApplyToParameters(construct); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		c,
		"applyTo",
		[]interface{}{construct},
	)
}

func (c *jsiiProxy_CfnVPCPropsMixin) Supports(construct constructs.IConstruct) *bool {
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

