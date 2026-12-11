package awsfsx

import (
	_init_ "github.com/aws/aws-cdk-go/awscdkcfnpropertymixins/v2/jsii"
	_jsii_ "github.com/aws/jsii-runtime-go/runtime"

	"github.com/aws/aws-cdk-go/awscdk/v2"
	"github.com/aws/aws-cdk-go/awscdkcfnpropertymixins/v2"
	"github.com/aws/aws-cdk-go/awscdkcfnpropertymixins/v2/awsfsx/internal"
	"github.com/aws/constructs-go/constructs/v10"
)

// Creates an Amazon FSx for NetApp ONTAP cluster peer relationship from a file system to another ONTAP cluster.
//
// Cluster peering lets the file system replicate data to and from the peer cluster with SnapMirror. Create a cluster peer on each side, with the same passphrase, to complete the relationship.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import "github.com/aws/aws-cdk-go/awscdkcfnpropertymixins"
//   import cdk "github.com/aws/aws-cdk-go/awscdk"
//
//   var mergeStrategy IMergeStrategy
//
//   cfnClusterPeerPropsMixin := awscdkcfnpropertymixins.Aws_fsx.NewCfnClusterPeerPropsMixin(&CfnClusterPeerMixinProps{
//   	AllowedSvmIds: &[]*string{
//   		jsii.String("allowedSvmIds"),
//   	},
//   	AllowedSvmMode: jsii.String("allowedSvmMode"),
//   	FileSystemId: jsii.String("fileSystemId"),
//   	PassphraseSecretArn: jsii.String("passphraseSecretArn"),
//   	PeerAddresses: &[]*string{
//   		jsii.String("peerAddresses"),
//   	},
//   	PeerClusterName: jsii.String("peerClusterName"),
//   	Tags: &[]CfnTag{
//   		&CfnTag{
//   			Key: jsii.String("key"),
//   			Value: jsii.String("value"),
//   		},
//   	},
//   }, &CfnPropertyMixinOptions{
//   	Strategy: mergeStrategy,
//   })
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-fsx-clusterpeer.html
//
type CfnClusterPeerPropsMixin interface {
	awscdk.Mixin
	constructs.IMixin
	Props() *CfnClusterPeerMixinProps
	Strategy() awscdk.IMergeStrategy
	// Apply the mixin properties to the construct.
	ApplyTo(construct constructs.IConstruct)
	// Check if this mixin supports the given construct.
	Supports(construct constructs.IConstruct) *bool
}

// The jsii proxy struct for CfnClusterPeerPropsMixin
type jsiiProxy_CfnClusterPeerPropsMixin struct {
	internal.Type__awscdkMixin
	internal.Type__constructsIMixin
}

func (j *jsiiProxy_CfnClusterPeerPropsMixin) Props() *CfnClusterPeerMixinProps {
	var returns *CfnClusterPeerMixinProps
	_jsii_.Get(
		j,
		"props",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_CfnClusterPeerPropsMixin) Strategy() awscdk.IMergeStrategy {
	var returns awscdk.IMergeStrategy
	_jsii_.Get(
		j,
		"strategy",
		&returns,
	)
	return returns
}


// Create a mixin to apply properties to `AWS::FSx::ClusterPeer`.
func NewCfnClusterPeerPropsMixin(props *CfnClusterPeerMixinProps, options *awscdkcfnpropertymixins.CfnPropertyMixinOptions) CfnClusterPeerPropsMixin {
	_init_.Initialize()

	if err := validateNewCfnClusterPeerPropsMixinParameters(props, options); err != nil {
		panic(err)
	}
	j := jsiiProxy_CfnClusterPeerPropsMixin{}

	_jsii_.Create(
		"@aws-cdk/cfn-property-mixins.aws_fsx.CfnClusterPeerPropsMixin",
		[]interface{}{props, options},
		&j,
	)

	return &j
}

// Create a mixin to apply properties to `AWS::FSx::ClusterPeer`.
func NewCfnClusterPeerPropsMixin_Override(c CfnClusterPeerPropsMixin, props *CfnClusterPeerMixinProps, options *awscdkcfnpropertymixins.CfnPropertyMixinOptions) {
	_init_.Initialize()

	_jsii_.Create(
		"@aws-cdk/cfn-property-mixins.aws_fsx.CfnClusterPeerPropsMixin",
		[]interface{}{props, options},
		c,
	)
}

// Checks if `x` is a Mixin.
//
// Returns: true if `x` is an object created from a class which extends `Mixin`.
func CfnClusterPeerPropsMixin_IsMixin(x interface{}) *bool {
	_init_.Initialize()

	if err := validateCfnClusterPeerPropsMixin_IsMixinParameters(x); err != nil {
		panic(err)
	}
	var returns *bool

	_jsii_.StaticInvoke(
		"@aws-cdk/cfn-property-mixins.aws_fsx.CfnClusterPeerPropsMixin",
		"isMixin",
		[]interface{}{x},
		&returns,
	)

	return returns
}

func CfnClusterPeerPropsMixin_CFN_PROPERTY_KEYS() *[]*string {
	_init_.Initialize()
	var returns *[]*string
	_jsii_.StaticGet(
		"@aws-cdk/cfn-property-mixins.aws_fsx.CfnClusterPeerPropsMixin",
		"CFN_PROPERTY_KEYS",
		&returns,
	)
	return returns
}

func (c *jsiiProxy_CfnClusterPeerPropsMixin) ApplyTo(construct constructs.IConstruct) {
	if err := c.validateApplyToParameters(construct); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		c,
		"applyTo",
		[]interface{}{construct},
	)
}

func (c *jsiiProxy_CfnClusterPeerPropsMixin) Supports(construct constructs.IConstruct) *bool {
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

