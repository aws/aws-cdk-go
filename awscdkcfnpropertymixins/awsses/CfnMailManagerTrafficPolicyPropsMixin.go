package awsses

import (
	_init_ "github.com/aws/aws-cdk-go/awscdkcfnpropertymixins/v2/jsii"
	_jsii_ "github.com/aws/jsii-runtime-go/runtime"

	"github.com/aws/aws-cdk-go/awscdk/v2"
	"github.com/aws/aws-cdk-go/awscdkcfnpropertymixins/v2"
	"github.com/aws/aws-cdk-go/awscdkcfnpropertymixins/v2/awsses/internal"
	"github.com/aws/constructs-go/constructs/v10"
)

// Resource to create a traffic policy for a Mail Manager ingress endpoint which contains policy statements used to evaluate whether incoming emails should be allowed or denied.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { aws_ses as ses } from '@aws-cdk/cfn-property-mixins';
//   import * as cdk from 'aws-cdk-lib';
//
//   declare const mergeStrategy: cdk.IMergeStrategy;
//   const cfnMailManagerTrafficPolicyPropsMixin = new ses.CfnMailManagerTrafficPolicyPropsMixin({
//     defaultAction: 'defaultAction',
//     maxMessageSizeBytes: 123,
//     policyStatements: [{
//       action: 'action',
//       conditions: [{
//         booleanExpression: {
//           evaluate: {
//             analysis: {
//               analyzer: 'analyzer',
//               resultField: 'resultField',
//             },
//             isInAddressList: {
//               addressLists: ['addressLists'],
//               attribute: 'attribute',
//             },
//           },
//           operator: 'operator',
//         },
//         ipExpression: {
//           evaluate: {
//             attribute: 'attribute',
//           },
//           operator: 'operator',
//           values: ['values'],
//         },
//         ipv6Expression: {
//           evaluate: {
//             attribute: 'attribute',
//           },
//           operator: 'operator',
//           values: ['values'],
//         },
//         stringExpression: {
//           evaluate: {
//             analysis: {
//               analyzer: 'analyzer',
//               resultField: 'resultField',
//             },
//             attribute: 'attribute',
//           },
//           operator: 'operator',
//           values: ['values'],
//         },
//         tlsExpression: {
//           evaluate: {
//             attribute: 'attribute',
//           },
//           operator: 'operator',
//           value: 'value',
//         },
//       }],
//     }],
//     tags: [{
//       key: 'key',
//       value: 'value',
//     }],
//     trafficPolicyName: 'trafficPolicyName',
//   }, /* all optional props */ {
//     strategy: mergeStrategy,
//   });
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-ses-mailmanagertrafficpolicy.html
//
type CfnMailManagerTrafficPolicyPropsMixin interface {
	awscdk.Mixin
	constructs.IMixin
	Props() *CfnMailManagerTrafficPolicyMixinProps
	Strategy() awscdk.IMergeStrategy
	// Apply the mixin properties to the construct.
	ApplyTo(construct constructs.IConstruct)
	// Check if this mixin supports the given construct.
	Supports(construct constructs.IConstruct) *bool
}

// The jsii proxy struct for CfnMailManagerTrafficPolicyPropsMixin
type jsiiProxy_CfnMailManagerTrafficPolicyPropsMixin struct {
	internal.Type__awscdkMixin
	internal.Type__constructsIMixin
}

func (j *jsiiProxy_CfnMailManagerTrafficPolicyPropsMixin) Props() *CfnMailManagerTrafficPolicyMixinProps {
	var returns *CfnMailManagerTrafficPolicyMixinProps
	_jsii_.Get(
		j,
		"props",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_CfnMailManagerTrafficPolicyPropsMixin) Strategy() awscdk.IMergeStrategy {
	var returns awscdk.IMergeStrategy
	_jsii_.Get(
		j,
		"strategy",
		&returns,
	)
	return returns
}


// Create a mixin to apply properties to `AWS::SES::MailManagerTrafficPolicy`.
func NewCfnMailManagerTrafficPolicyPropsMixin(props *CfnMailManagerTrafficPolicyMixinProps, options *awscdkcfnpropertymixins.CfnPropertyMixinOptions) CfnMailManagerTrafficPolicyPropsMixin {
	_init_.Initialize()

	if err := validateNewCfnMailManagerTrafficPolicyPropsMixinParameters(props, options); err != nil {
		panic(err)
	}
	j := jsiiProxy_CfnMailManagerTrafficPolicyPropsMixin{}

	_jsii_.Create(
		"@aws-cdk/cfn-property-mixins.aws_ses.CfnMailManagerTrafficPolicyPropsMixin",
		[]interface{}{props, options},
		&j,
	)

	return &j
}

// Create a mixin to apply properties to `AWS::SES::MailManagerTrafficPolicy`.
func NewCfnMailManagerTrafficPolicyPropsMixin_Override(c CfnMailManagerTrafficPolicyPropsMixin, props *CfnMailManagerTrafficPolicyMixinProps, options *awscdkcfnpropertymixins.CfnPropertyMixinOptions) {
	_init_.Initialize()

	_jsii_.Create(
		"@aws-cdk/cfn-property-mixins.aws_ses.CfnMailManagerTrafficPolicyPropsMixin",
		[]interface{}{props, options},
		c,
	)
}

// Checks if `x` is a Mixin.
//
// Returns: true if `x` is an object created from a class which extends `Mixin`.
func CfnMailManagerTrafficPolicyPropsMixin_IsMixin(x interface{}) *bool {
	_init_.Initialize()

	if err := validateCfnMailManagerTrafficPolicyPropsMixin_IsMixinParameters(x); err != nil {
		panic(err)
	}
	var returns *bool

	_jsii_.StaticInvoke(
		"@aws-cdk/cfn-property-mixins.aws_ses.CfnMailManagerTrafficPolicyPropsMixin",
		"isMixin",
		[]interface{}{x},
		&returns,
	)

	return returns
}

func CfnMailManagerTrafficPolicyPropsMixin_CFN_PROPERTY_KEYS() *[]*string {
	_init_.Initialize()
	var returns *[]*string
	_jsii_.StaticGet(
		"@aws-cdk/cfn-property-mixins.aws_ses.CfnMailManagerTrafficPolicyPropsMixin",
		"CFN_PROPERTY_KEYS",
		&returns,
	)
	return returns
}

func (c *jsiiProxy_CfnMailManagerTrafficPolicyPropsMixin) ApplyTo(construct constructs.IConstruct) {
	if err := c.validateApplyToParameters(construct); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		c,
		"applyTo",
		[]interface{}{construct},
	)
}

func (c *jsiiProxy_CfnMailManagerTrafficPolicyPropsMixin) Supports(construct constructs.IConstruct) *bool {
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

