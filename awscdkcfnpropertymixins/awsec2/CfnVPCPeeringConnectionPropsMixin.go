package awsec2

import (
	_init_ "github.com/aws/aws-cdk-go/awscdkcfnpropertymixins/v2/jsii"
	_jsii_ "github.com/aws/jsii-runtime-go/runtime"

	"github.com/aws/aws-cdk-go/awscdk/v2"
	"github.com/aws/aws-cdk-go/awscdkcfnpropertymixins/v2"
	"github.com/aws/aws-cdk-go/awscdkcfnpropertymixins/v2/awsec2/internal"
	"github.com/aws/constructs-go/constructs/v10"
)

// Requests a VPC peering connection between two VPCs: a requester VPC that you own and an accepter VPC with which to create the connection.
//
// The accepter VPC can belong to a different AWS account and can be in a different Region than the requester VPC.
//
// The requester VPC and accepter VPC cannot have overlapping CIDR blocks. If you create a VPC peering connection request between VPCs with overlapping CIDR blocks, the VPC peering connection has a status of `failed` .
//
// If the VPCs belong to different accounts, the acceptor account must have a role that allows the requester account to accept the VPC peering connection. For an example, see [Walkthrough: Peer with a VPC in another AWS account](https://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/peer-with-vpc-in-another-account.html) .
//
// If the requester and acceptor VPCs are in the same account, the peering request is accepted without a peering role.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import "github.com/aws/aws-cdk-go/awscdkcfnpropertymixins"
//   import cdk "github.com/aws/aws-cdk-go/awscdk"
//
//   var mergeStrategy IMergeStrategy
//
//   cfnVPCPeeringConnectionPropsMixin := awscdkcfnpropertymixins.Aws_ec2.NewCfnVPCPeeringConnectionPropsMixin(&CfnVPCPeeringConnectionMixinProps{
//   	AssumeRoleRegion: jsii.String("assumeRoleRegion"),
//   	PeerOwnerId: jsii.String("peerOwnerId"),
//   	PeerRegion: jsii.String("peerRegion"),
//   	PeerRoleArn: jsii.String("peerRoleArn"),
//   	PeerVpcId: jsii.String("peerVpcId"),
//   	PeerVpcPeeringConnectionOptions: &VpcPeeringConnectionOptionsProperty{
//   		AllowDnsResolutionFromRemoteVpc: jsii.Boolean(false),
//   		AllowMultipathResilience: jsii.Boolean(false),
//   		MultipathResilienceMode: jsii.String("multipathResilienceMode"),
//   	},
//   	Tags: &[]CfnTag{
//   		&CfnTag{
//   			Key: jsii.String("key"),
//   			Value: jsii.String("value"),
//   		},
//   	},
//   	VpcId: jsii.String("vpcId"),
//   	VpcPeeringConnectionOptions: &VpcPeeringConnectionOptionsProperty{
//   		AllowDnsResolutionFromRemoteVpc: jsii.Boolean(false),
//   		AllowMultipathResilience: jsii.Boolean(false),
//   		MultipathResilienceMode: jsii.String("multipathResilienceMode"),
//   	},
//   }, &CfnPropertyMixinOptions{
//   	Strategy: mergeStrategy,
//   })
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-ec2-vpcpeeringconnection.html
//
type CfnVPCPeeringConnectionPropsMixin interface {
	awscdk.Mixin
	constructs.IMixin
	Props() *CfnVPCPeeringConnectionMixinProps
	Strategy() awscdk.IMergeStrategy
	// Apply the mixin properties to the construct.
	ApplyTo(construct constructs.IConstruct)
	// Check if this mixin supports the given construct.
	Supports(construct constructs.IConstruct) *bool
}

// The jsii proxy struct for CfnVPCPeeringConnectionPropsMixin
type jsiiProxy_CfnVPCPeeringConnectionPropsMixin struct {
	internal.Type__awscdkMixin
	internal.Type__constructsIMixin
}

func (j *jsiiProxy_CfnVPCPeeringConnectionPropsMixin) Props() *CfnVPCPeeringConnectionMixinProps {
	var returns *CfnVPCPeeringConnectionMixinProps
	_jsii_.Get(
		j,
		"props",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_CfnVPCPeeringConnectionPropsMixin) Strategy() awscdk.IMergeStrategy {
	var returns awscdk.IMergeStrategy
	_jsii_.Get(
		j,
		"strategy",
		&returns,
	)
	return returns
}


// Create a mixin to apply properties to `AWS::EC2::VPCPeeringConnection`.
func NewCfnVPCPeeringConnectionPropsMixin(props *CfnVPCPeeringConnectionMixinProps, options *awscdkcfnpropertymixins.CfnPropertyMixinOptions) CfnVPCPeeringConnectionPropsMixin {
	_init_.Initialize()

	if err := validateNewCfnVPCPeeringConnectionPropsMixinParameters(props, options); err != nil {
		panic(err)
	}
	j := jsiiProxy_CfnVPCPeeringConnectionPropsMixin{}

	_jsii_.Create(
		"@aws-cdk/cfn-property-mixins.aws_ec2.CfnVPCPeeringConnectionPropsMixin",
		[]interface{}{props, options},
		&j,
	)

	return &j
}

// Create a mixin to apply properties to `AWS::EC2::VPCPeeringConnection`.
func NewCfnVPCPeeringConnectionPropsMixin_Override(c CfnVPCPeeringConnectionPropsMixin, props *CfnVPCPeeringConnectionMixinProps, options *awscdkcfnpropertymixins.CfnPropertyMixinOptions) {
	_init_.Initialize()

	_jsii_.Create(
		"@aws-cdk/cfn-property-mixins.aws_ec2.CfnVPCPeeringConnectionPropsMixin",
		[]interface{}{props, options},
		c,
	)
}

// Checks if `x` is a Mixin.
//
// Returns: true if `x` is an object created from a class which extends `Mixin`.
func CfnVPCPeeringConnectionPropsMixin_IsMixin(x interface{}) *bool {
	_init_.Initialize()

	if err := validateCfnVPCPeeringConnectionPropsMixin_IsMixinParameters(x); err != nil {
		panic(err)
	}
	var returns *bool

	_jsii_.StaticInvoke(
		"@aws-cdk/cfn-property-mixins.aws_ec2.CfnVPCPeeringConnectionPropsMixin",
		"isMixin",
		[]interface{}{x},
		&returns,
	)

	return returns
}

func CfnVPCPeeringConnectionPropsMixin_CFN_PROPERTY_KEYS() *[]*string {
	_init_.Initialize()
	var returns *[]*string
	_jsii_.StaticGet(
		"@aws-cdk/cfn-property-mixins.aws_ec2.CfnVPCPeeringConnectionPropsMixin",
		"CFN_PROPERTY_KEYS",
		&returns,
	)
	return returns
}

func (c *jsiiProxy_CfnVPCPeeringConnectionPropsMixin) ApplyTo(construct constructs.IConstruct) {
	if err := c.validateApplyToParameters(construct); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		c,
		"applyTo",
		[]interface{}{construct},
	)
}

func (c *jsiiProxy_CfnVPCPeeringConnectionPropsMixin) Supports(construct constructs.IConstruct) *bool {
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

