package awsvpclattice

import (
	_init_ "github.com/aws/aws-cdk-go/awscdkcfnpropertymixins/v2/jsii"
	_jsii_ "github.com/aws/jsii-runtime-go/runtime"

	"github.com/aws/aws-cdk-go/awscdk/v2"
	"github.com/aws/aws-cdk-go/awscdkcfnpropertymixins/v2"
	"github.com/aws/aws-cdk-go/awscdkcfnpropertymixins/v2/awsvpclattice/internal"
	"github.com/aws/constructs-go/constructs/v10"
)

// Creates a target group.
//
// A target group is a collection of targets, or compute resources, that run your application or service. A target group can only be used by a single service.
//
// For more information, see [Target groups](https://docs.aws.amazon.com/vpc-lattice/latest/ug/target-groups.html) in the *Amazon VPC Lattice User Guide* .
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { aws_vpclattice as vpclattice } from '@aws-cdk/cfn-property-mixins';
//   import * as cdk from 'aws-cdk-lib';
//
//   declare const mergeStrategy: cdk.IMergeStrategy;
//   const cfnTargetGroupPropsMixin = new vpclattice.CfnTargetGroupPropsMixin({
//     config: {
//       healthCheck: {
//         enabled: false,
//         healthCheckIntervalSeconds: 123,
//         healthCheckTimeoutSeconds: 123,
//         healthyThresholdCount: 123,
//         matcher: {
//           httpCode: 'httpCode',
//         },
//         path: 'path',
//         port: 123,
//         protocol: 'protocol',
//         protocolVersion: 'protocolVersion',
//         unhealthyThresholdCount: 123,
//       },
//       ipAddressType: 'ipAddressType',
//       lambdaEventStructureVersion: 'lambdaEventStructureVersion',
//       port: 123,
//       protocol: 'protocol',
//       protocolVersion: 'protocolVersion',
//       vpcIdentifier: 'vpcIdentifier',
//     },
//     name: 'name',
//     tags: [{
//       key: 'key',
//       value: 'value',
//     }],
//     targets: [{
//       id: 'id',
//       port: 123,
//     }],
//     type: 'type',
//   }, /* all optional props */ {
//     strategy: mergeStrategy,
//   });
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-vpclattice-targetgroup.html
//
type CfnTargetGroupPropsMixin interface {
	awscdk.Mixin
	constructs.IMixin
	Props() *CfnTargetGroupMixinProps
	Strategy() awscdk.IMergeStrategy
	// Apply the mixin properties to the construct.
	ApplyTo(construct constructs.IConstruct)
	// Check if this mixin supports the given construct.
	Supports(construct constructs.IConstruct) *bool
}

// The jsii proxy struct for CfnTargetGroupPropsMixin
type jsiiProxy_CfnTargetGroupPropsMixin struct {
	internal.Type__awscdkMixin
	internal.Type__constructsIMixin
}

func (j *jsiiProxy_CfnTargetGroupPropsMixin) Props() *CfnTargetGroupMixinProps {
	var returns *CfnTargetGroupMixinProps
	_jsii_.Get(
		j,
		"props",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_CfnTargetGroupPropsMixin) Strategy() awscdk.IMergeStrategy {
	var returns awscdk.IMergeStrategy
	_jsii_.Get(
		j,
		"strategy",
		&returns,
	)
	return returns
}


// Create a mixin to apply properties to `AWS::VpcLattice::TargetGroup`.
func NewCfnTargetGroupPropsMixin(props *CfnTargetGroupMixinProps, options *awscdkcfnpropertymixins.CfnPropertyMixinOptions) CfnTargetGroupPropsMixin {
	_init_.Initialize()

	if err := validateNewCfnTargetGroupPropsMixinParameters(props, options); err != nil {
		panic(err)
	}
	j := jsiiProxy_CfnTargetGroupPropsMixin{}

	_jsii_.Create(
		"@aws-cdk/cfn-property-mixins.aws_vpclattice.CfnTargetGroupPropsMixin",
		[]interface{}{props, options},
		&j,
	)

	return &j
}

// Create a mixin to apply properties to `AWS::VpcLattice::TargetGroup`.
func NewCfnTargetGroupPropsMixin_Override(c CfnTargetGroupPropsMixin, props *CfnTargetGroupMixinProps, options *awscdkcfnpropertymixins.CfnPropertyMixinOptions) {
	_init_.Initialize()

	_jsii_.Create(
		"@aws-cdk/cfn-property-mixins.aws_vpclattice.CfnTargetGroupPropsMixin",
		[]interface{}{props, options},
		c,
	)
}

// Checks if `x` is a Mixin.
//
// Returns: true if `x` is an object created from a class which extends `Mixin`.
func CfnTargetGroupPropsMixin_IsMixin(x interface{}) *bool {
	_init_.Initialize()

	if err := validateCfnTargetGroupPropsMixin_IsMixinParameters(x); err != nil {
		panic(err)
	}
	var returns *bool

	_jsii_.StaticInvoke(
		"@aws-cdk/cfn-property-mixins.aws_vpclattice.CfnTargetGroupPropsMixin",
		"isMixin",
		[]interface{}{x},
		&returns,
	)

	return returns
}

func CfnTargetGroupPropsMixin_CFN_PROPERTY_KEYS() *[]*string {
	_init_.Initialize()
	var returns *[]*string
	_jsii_.StaticGet(
		"@aws-cdk/cfn-property-mixins.aws_vpclattice.CfnTargetGroupPropsMixin",
		"CFN_PROPERTY_KEYS",
		&returns,
	)
	return returns
}

func (c *jsiiProxy_CfnTargetGroupPropsMixin) ApplyTo(construct constructs.IConstruct) {
	if err := c.validateApplyToParameters(construct); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		c,
		"applyTo",
		[]interface{}{construct},
	)
}

func (c *jsiiProxy_CfnTargetGroupPropsMixin) Supports(construct constructs.IConstruct) *bool {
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

