package awsfsx

import (
	_init_ "github.com/aws/aws-cdk-go/awscdkcfnpropertymixins/v2/jsii"
	_jsii_ "github.com/aws/jsii-runtime-go/runtime"

	"github.com/aws/aws-cdk-go/awscdk/v2"
	"github.com/aws/aws-cdk-go/awscdkcfnpropertymixins/v2"
	"github.com/aws/aws-cdk-go/awscdkcfnpropertymixins/v2/awsfsx/internal"
	"github.com/aws/constructs-go/constructs/v10"
)

// Creates an Amazon FSx for NetApp ONTAP SnapMirror relationship that replicates a source volume to a destination data-protection (DP) volume.
//
// The source volume can be on the destination SVM, or on an SVM that the destination SVM is peered with.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import "github.com/aws/aws-cdk-go/awscdkcfnpropertymixins"
//   import cdk "github.com/aws/aws-cdk-go/awscdk"
//
//   var mergeStrategy IMergeStrategy
//
//   cfnSnapmirrorRelationshipPropsMixin := awscdkcfnpropertymixins.Aws_fsx.NewCfnSnapmirrorRelationshipPropsMixin(&CfnSnapmirrorRelationshipMixinProps{
//   	Destination: &DestinationProperty{
//   		Path: jsii.String("path"),
//   		VolumeId: jsii.String("volumeId"),
//   	},
//   	PolicyId: jsii.String("policyId"),
//   	Source: &SourceProperty{
//   		Path: jsii.String("path"),
//   	},
//   	Tags: &[]CfnTag{
//   		&CfnTag{
//   			Key: jsii.String("key"),
//   			Value: jsii.String("value"),
//   		},
//   	},
//   	ThrottleInKbps: jsii.Number(123),
//   	TransferSchedule: jsii.String("transferSchedule"),
//   }, &CfnPropertyMixinOptions{
//   	Strategy: mergeStrategy,
//   })
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-fsx-snapmirrorrelationship.html
//
type CfnSnapmirrorRelationshipPropsMixin interface {
	awscdk.Mixin
	constructs.IMixin
	Props() *CfnSnapmirrorRelationshipMixinProps
	Strategy() awscdk.IMergeStrategy
	// Apply the mixin properties to the construct.
	ApplyTo(construct constructs.IConstruct)
	// Check if this mixin supports the given construct.
	Supports(construct constructs.IConstruct) *bool
}

// The jsii proxy struct for CfnSnapmirrorRelationshipPropsMixin
type jsiiProxy_CfnSnapmirrorRelationshipPropsMixin struct {
	internal.Type__awscdkMixin
	internal.Type__constructsIMixin
}

func (j *jsiiProxy_CfnSnapmirrorRelationshipPropsMixin) Props() *CfnSnapmirrorRelationshipMixinProps {
	var returns *CfnSnapmirrorRelationshipMixinProps
	_jsii_.Get(
		j,
		"props",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_CfnSnapmirrorRelationshipPropsMixin) Strategy() awscdk.IMergeStrategy {
	var returns awscdk.IMergeStrategy
	_jsii_.Get(
		j,
		"strategy",
		&returns,
	)
	return returns
}


// Create a mixin to apply properties to `AWS::FSx::SnapmirrorRelationship`.
func NewCfnSnapmirrorRelationshipPropsMixin(props *CfnSnapmirrorRelationshipMixinProps, options *awscdkcfnpropertymixins.CfnPropertyMixinOptions) CfnSnapmirrorRelationshipPropsMixin {
	_init_.Initialize()

	if err := validateNewCfnSnapmirrorRelationshipPropsMixinParameters(props, options); err != nil {
		panic(err)
	}
	j := jsiiProxy_CfnSnapmirrorRelationshipPropsMixin{}

	_jsii_.Create(
		"@aws-cdk/cfn-property-mixins.aws_fsx.CfnSnapmirrorRelationshipPropsMixin",
		[]interface{}{props, options},
		&j,
	)

	return &j
}

// Create a mixin to apply properties to `AWS::FSx::SnapmirrorRelationship`.
func NewCfnSnapmirrorRelationshipPropsMixin_Override(c CfnSnapmirrorRelationshipPropsMixin, props *CfnSnapmirrorRelationshipMixinProps, options *awscdkcfnpropertymixins.CfnPropertyMixinOptions) {
	_init_.Initialize()

	_jsii_.Create(
		"@aws-cdk/cfn-property-mixins.aws_fsx.CfnSnapmirrorRelationshipPropsMixin",
		[]interface{}{props, options},
		c,
	)
}

// Checks if `x` is a Mixin.
//
// Returns: true if `x` is an object created from a class which extends `Mixin`.
func CfnSnapmirrorRelationshipPropsMixin_IsMixin(x interface{}) *bool {
	_init_.Initialize()

	if err := validateCfnSnapmirrorRelationshipPropsMixin_IsMixinParameters(x); err != nil {
		panic(err)
	}
	var returns *bool

	_jsii_.StaticInvoke(
		"@aws-cdk/cfn-property-mixins.aws_fsx.CfnSnapmirrorRelationshipPropsMixin",
		"isMixin",
		[]interface{}{x},
		&returns,
	)

	return returns
}

func CfnSnapmirrorRelationshipPropsMixin_CFN_PROPERTY_KEYS() *[]*string {
	_init_.Initialize()
	var returns *[]*string
	_jsii_.StaticGet(
		"@aws-cdk/cfn-property-mixins.aws_fsx.CfnSnapmirrorRelationshipPropsMixin",
		"CFN_PROPERTY_KEYS",
		&returns,
	)
	return returns
}

func (c *jsiiProxy_CfnSnapmirrorRelationshipPropsMixin) ApplyTo(construct constructs.IConstruct) {
	if err := c.validateApplyToParameters(construct); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		c,
		"applyTo",
		[]interface{}{construct},
	)
}

func (c *jsiiProxy_CfnSnapmirrorRelationshipPropsMixin) Supports(construct constructs.IConstruct) *bool {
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

