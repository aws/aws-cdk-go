package awsrtbfabric

import (
	_init_ "github.com/aws/aws-cdk-go/awscdkcfnpropertymixins/v2/jsii"
	_jsii_ "github.com/aws/jsii-runtime-go/runtime"

	"github.com/aws/aws-cdk-go/awscdk/v2"
	"github.com/aws/aws-cdk-go/awscdkcfnpropertymixins/v2"
	"github.com/aws/aws-cdk-go/awscdkcfnpropertymixins/v2/awsrtbfabric/internal"
	"github.com/aws/constructs-go/constructs/v10"
)

// Creates a new link between gateways.
//
// Establishes a connection that allows gateways to communicate and exchange bid requests and responses.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { aws_rtbfabric as rtbfabric } from '@aws-cdk/cfn-property-mixins';
//   import * as cdk from 'aws-cdk-lib';
//
//   declare const mergeStrategy: cdk.IMergeStrategy;
//   const cfnLinkPropsMixin = new rtbfabric.CfnLinkPropsMixin({
//     gatewayId: 'gatewayId',
//     httpResponderAllowed: false,
//     linkAttributes: {
//       customerProvidedId: 'customerProvidedId',
//       responderErrorMasking: [{
//         action: 'action',
//         httpCode: 'httpCode',
//         loggingTypes: ['loggingTypes'],
//         responseLoggingPercentage: 123,
//       }],
//     },
//     linkLogSettings: {
//       applicationLogs: {
//         linkApplicationLogSampling: {
//           errorLog: 123,
//           filterLog: 123,
//         },
//       },
//     },
//     moduleConfigurationList: [{
//       dependsOn: ['dependsOn'],
//       moduleParameters: {
//         noBid: {
//           passThroughPercentage: 123,
//           reason: 'reason',
//           reasonCode: 123,
//         },
//         openRtbAttribute: {
//           action: {
//             headerTag: {
//               name: 'name',
//               value: 'value',
//             },
//             noBid: {
//               noBidReasonCode: 123,
//             },
//           },
//           filterConfiguration: [{
//             criteria: [{
//               path: 'path',
//               values: ['values'],
//             }],
//           }],
//           filterType: 'filterType',
//           holdbackPercentage: 123,
//         },
//       },
//       name: 'name',
//       version: 'version',
//     }],
//     peerGatewayId: 'peerGatewayId',
//     tags: [{
//       key: 'key',
//       value: 'value',
//     }],
//   }, /* all optional props */ {
//     strategy: mergeStrategy,
//   });
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-rtbfabric-link.html
//
type CfnLinkPropsMixin interface {
	awscdk.Mixin
	constructs.IMixin
	Props() *CfnLinkMixinProps
	Strategy() awscdk.IMergeStrategy
	// Apply the mixin properties to the construct.
	ApplyTo(construct constructs.IConstruct)
	// Check if this mixin supports the given construct.
	Supports(construct constructs.IConstruct) *bool
}

// The jsii proxy struct for CfnLinkPropsMixin
type jsiiProxy_CfnLinkPropsMixin struct {
	internal.Type__awscdkMixin
	internal.Type__constructsIMixin
}

func (j *jsiiProxy_CfnLinkPropsMixin) Props() *CfnLinkMixinProps {
	var returns *CfnLinkMixinProps
	_jsii_.Get(
		j,
		"props",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_CfnLinkPropsMixin) Strategy() awscdk.IMergeStrategy {
	var returns awscdk.IMergeStrategy
	_jsii_.Get(
		j,
		"strategy",
		&returns,
	)
	return returns
}


// Create a mixin to apply properties to `AWS::RTBFabric::Link`.
func NewCfnLinkPropsMixin(props *CfnLinkMixinProps, options *awscdkcfnpropertymixins.CfnPropertyMixinOptions) CfnLinkPropsMixin {
	_init_.Initialize()

	if err := validateNewCfnLinkPropsMixinParameters(props, options); err != nil {
		panic(err)
	}
	j := jsiiProxy_CfnLinkPropsMixin{}

	_jsii_.Create(
		"@aws-cdk/cfn-property-mixins.aws_rtbfabric.CfnLinkPropsMixin",
		[]interface{}{props, options},
		&j,
	)

	return &j
}

// Create a mixin to apply properties to `AWS::RTBFabric::Link`.
func NewCfnLinkPropsMixin_Override(c CfnLinkPropsMixin, props *CfnLinkMixinProps, options *awscdkcfnpropertymixins.CfnPropertyMixinOptions) {
	_init_.Initialize()

	_jsii_.Create(
		"@aws-cdk/cfn-property-mixins.aws_rtbfabric.CfnLinkPropsMixin",
		[]interface{}{props, options},
		c,
	)
}

// Checks if `x` is a Mixin.
//
// Returns: true if `x` is an object created from a class which extends `Mixin`.
func CfnLinkPropsMixin_IsMixin(x interface{}) *bool {
	_init_.Initialize()

	if err := validateCfnLinkPropsMixin_IsMixinParameters(x); err != nil {
		panic(err)
	}
	var returns *bool

	_jsii_.StaticInvoke(
		"@aws-cdk/cfn-property-mixins.aws_rtbfabric.CfnLinkPropsMixin",
		"isMixin",
		[]interface{}{x},
		&returns,
	)

	return returns
}

func CfnLinkPropsMixin_CFN_PROPERTY_KEYS() *[]*string {
	_init_.Initialize()
	var returns *[]*string
	_jsii_.StaticGet(
		"@aws-cdk/cfn-property-mixins.aws_rtbfabric.CfnLinkPropsMixin",
		"CFN_PROPERTY_KEYS",
		&returns,
	)
	return returns
}

func (c *jsiiProxy_CfnLinkPropsMixin) ApplyTo(construct constructs.IConstruct) {
	if err := c.validateApplyToParameters(construct); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		c,
		"applyTo",
		[]interface{}{construct},
	)
}

func (c *jsiiProxy_CfnLinkPropsMixin) Supports(construct constructs.IConstruct) *bool {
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

