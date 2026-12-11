package awsfsx

import (
	_init_ "github.com/aws/aws-cdk-go/awscdkcfnpropertymixins/v2/jsii"
	_jsii_ "github.com/aws/jsii-runtime-go/runtime"

	"github.com/aws/aws-cdk-go/awscdk/v2"
	"github.com/aws/aws-cdk-go/awscdkcfnpropertymixins/v2"
	"github.com/aws/aws-cdk-go/awscdkcfnpropertymixins/v2/awsfsx/internal"
	"github.com/aws/constructs-go/constructs/v10"
)

// Creates an Amazon FSx for NetApp ONTAP storage virtual machine (SVM) peer relationship.
//
// SVM peering lets two SVMs, in the same file system or in peered file systems, use each other for SnapMirror replication and other applications.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import "github.com/aws/aws-cdk-go/awscdkcfnpropertymixins"
//   import cdk "github.com/aws/aws-cdk-go/awscdk"
//
//   var mergeStrategy IMergeStrategy
//
//   cfnStorageVirtualMachinePeerPropsMixin := awscdkcfnpropertymixins.Aws_fsx.NewCfnStorageVirtualMachinePeerPropsMixin(&CfnStorageVirtualMachinePeerMixinProps{
//   	Applications: &[]*string{
//   		jsii.String("applications"),
//   	},
//   	PeerClusterName: jsii.String("peerClusterName"),
//   	PeerSvmAlias: jsii.String("peerSvmAlias"),
//   	PeerSvmName: jsii.String("peerSvmName"),
//   	StorageVirtualMachineId: jsii.String("storageVirtualMachineId"),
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
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-fsx-storagevirtualmachinepeer.html
//
type CfnStorageVirtualMachinePeerPropsMixin interface {
	awscdk.Mixin
	constructs.IMixin
	Props() *CfnStorageVirtualMachinePeerMixinProps
	Strategy() awscdk.IMergeStrategy
	// Apply the mixin properties to the construct.
	ApplyTo(construct constructs.IConstruct)
	// Check if this mixin supports the given construct.
	Supports(construct constructs.IConstruct) *bool
}

// The jsii proxy struct for CfnStorageVirtualMachinePeerPropsMixin
type jsiiProxy_CfnStorageVirtualMachinePeerPropsMixin struct {
	internal.Type__awscdkMixin
	internal.Type__constructsIMixin
}

func (j *jsiiProxy_CfnStorageVirtualMachinePeerPropsMixin) Props() *CfnStorageVirtualMachinePeerMixinProps {
	var returns *CfnStorageVirtualMachinePeerMixinProps
	_jsii_.Get(
		j,
		"props",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_CfnStorageVirtualMachinePeerPropsMixin) Strategy() awscdk.IMergeStrategy {
	var returns awscdk.IMergeStrategy
	_jsii_.Get(
		j,
		"strategy",
		&returns,
	)
	return returns
}


// Create a mixin to apply properties to `AWS::FSx::StorageVirtualMachinePeer`.
func NewCfnStorageVirtualMachinePeerPropsMixin(props *CfnStorageVirtualMachinePeerMixinProps, options *awscdkcfnpropertymixins.CfnPropertyMixinOptions) CfnStorageVirtualMachinePeerPropsMixin {
	_init_.Initialize()

	if err := validateNewCfnStorageVirtualMachinePeerPropsMixinParameters(props, options); err != nil {
		panic(err)
	}
	j := jsiiProxy_CfnStorageVirtualMachinePeerPropsMixin{}

	_jsii_.Create(
		"@aws-cdk/cfn-property-mixins.aws_fsx.CfnStorageVirtualMachinePeerPropsMixin",
		[]interface{}{props, options},
		&j,
	)

	return &j
}

// Create a mixin to apply properties to `AWS::FSx::StorageVirtualMachinePeer`.
func NewCfnStorageVirtualMachinePeerPropsMixin_Override(c CfnStorageVirtualMachinePeerPropsMixin, props *CfnStorageVirtualMachinePeerMixinProps, options *awscdkcfnpropertymixins.CfnPropertyMixinOptions) {
	_init_.Initialize()

	_jsii_.Create(
		"@aws-cdk/cfn-property-mixins.aws_fsx.CfnStorageVirtualMachinePeerPropsMixin",
		[]interface{}{props, options},
		c,
	)
}

// Checks if `x` is a Mixin.
//
// Returns: true if `x` is an object created from a class which extends `Mixin`.
func CfnStorageVirtualMachinePeerPropsMixin_IsMixin(x interface{}) *bool {
	_init_.Initialize()

	if err := validateCfnStorageVirtualMachinePeerPropsMixin_IsMixinParameters(x); err != nil {
		panic(err)
	}
	var returns *bool

	_jsii_.StaticInvoke(
		"@aws-cdk/cfn-property-mixins.aws_fsx.CfnStorageVirtualMachinePeerPropsMixin",
		"isMixin",
		[]interface{}{x},
		&returns,
	)

	return returns
}

func CfnStorageVirtualMachinePeerPropsMixin_CFN_PROPERTY_KEYS() *[]*string {
	_init_.Initialize()
	var returns *[]*string
	_jsii_.StaticGet(
		"@aws-cdk/cfn-property-mixins.aws_fsx.CfnStorageVirtualMachinePeerPropsMixin",
		"CFN_PROPERTY_KEYS",
		&returns,
	)
	return returns
}

func (c *jsiiProxy_CfnStorageVirtualMachinePeerPropsMixin) ApplyTo(construct constructs.IConstruct) {
	if err := c.validateApplyToParameters(construct); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		c,
		"applyTo",
		[]interface{}{construct},
	)
}

func (c *jsiiProxy_CfnStorageVirtualMachinePeerPropsMixin) Supports(construct constructs.IConstruct) *bool {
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

