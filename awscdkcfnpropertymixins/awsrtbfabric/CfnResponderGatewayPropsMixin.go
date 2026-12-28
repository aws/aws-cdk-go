package awsrtbfabric

import (
	_init_ "github.com/aws/aws-cdk-go/awscdkcfnpropertymixins/v2/jsii"
	_jsii_ "github.com/aws/jsii-runtime-go/runtime"

	"github.com/aws/aws-cdk-go/awscdk/v2"
	"github.com/aws/aws-cdk-go/awscdkcfnpropertymixins/v2"
	"github.com/aws/aws-cdk-go/awscdkcfnpropertymixins/v2/awsrtbfabric/internal"
	"github.com/aws/constructs-go/constructs/v10"
)

// Creates a responder gateway.
//
// > A domain name or managed endpoint is required.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { aws_rtbfabric as rtbfabric } from '@aws-cdk/cfn-property-mixins';
//   import * as cdk from 'aws-cdk-lib';
//
//   declare const mergeStrategy: cdk.IMergeStrategy;
//   const cfnResponderGatewayPropsMixin = new rtbfabric.CfnResponderGatewayPropsMixin({
//     acmCertificateArn: 'acmCertificateArn',
//     description: 'description',
//     domainName: 'domainName',
//     gatewayType: 'gatewayType',
//     listenerConfig: {
//       protocols: ['protocols'],
//     },
//     managedEndpointConfiguration: {
//       autoScalingGroupsConfiguration: {
//         autoScalingGroupNameList: ['autoScalingGroupNameList'],
//         healthCheckConfig: {
//           healthyThresholdCount: 123,
//           intervalSeconds: 123,
//           path: 'path',
//           port: 123,
//           protocol: 'protocol',
//           statusCodeMatcher: 'statusCodeMatcher',
//           timeoutMs: 123,
//           unhealthyThresholdCount: 123,
//         },
//         roleArn: 'roleArn',
//       },
//       eksEndpointsConfiguration: {
//         clusterApiServerCaCertificateChain: 'clusterApiServerCaCertificateChain',
//         clusterApiServerEndpointUri: 'clusterApiServerEndpointUri',
//         clusterName: 'clusterName',
//         endpointsResourceName: 'endpointsResourceName',
//         endpointsResourceNamespace: 'endpointsResourceNamespace',
//         roleArn: 'roleArn',
//       },
//     },
//     port: 123,
//     protocol: 'protocol',
//     securityGroupIds: ['securityGroupIds'],
//     subnetIds: ['subnetIds'],
//     tags: [{
//       key: 'key',
//       value: 'value',
//     }],
//     trustStoreConfiguration: {
//       certificateAuthorityCertificates: ['certificateAuthorityCertificates'],
//     },
//     vpcId: 'vpcId',
//   }, /* all optional props */ {
//     strategy: mergeStrategy,
//   });
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-rtbfabric-respondergateway.html
//
type CfnResponderGatewayPropsMixin interface {
	awscdk.Mixin
	constructs.IMixin
	Props() *CfnResponderGatewayMixinProps
	Strategy() awscdk.IMergeStrategy
	// Apply the mixin properties to the construct.
	ApplyTo(construct constructs.IConstruct)
	// Check if this mixin supports the given construct.
	Supports(construct constructs.IConstruct) *bool
}

// The jsii proxy struct for CfnResponderGatewayPropsMixin
type jsiiProxy_CfnResponderGatewayPropsMixin struct {
	internal.Type__awscdkMixin
	internal.Type__constructsIMixin
}

func (j *jsiiProxy_CfnResponderGatewayPropsMixin) Props() *CfnResponderGatewayMixinProps {
	var returns *CfnResponderGatewayMixinProps
	_jsii_.Get(
		j,
		"props",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_CfnResponderGatewayPropsMixin) Strategy() awscdk.IMergeStrategy {
	var returns awscdk.IMergeStrategy
	_jsii_.Get(
		j,
		"strategy",
		&returns,
	)
	return returns
}


// Create a mixin to apply properties to `AWS::RTBFabric::ResponderGateway`.
func NewCfnResponderGatewayPropsMixin(props *CfnResponderGatewayMixinProps, options *awscdkcfnpropertymixins.CfnPropertyMixinOptions) CfnResponderGatewayPropsMixin {
	_init_.Initialize()

	if err := validateNewCfnResponderGatewayPropsMixinParameters(props, options); err != nil {
		panic(err)
	}
	j := jsiiProxy_CfnResponderGatewayPropsMixin{}

	_jsii_.Create(
		"@aws-cdk/cfn-property-mixins.aws_rtbfabric.CfnResponderGatewayPropsMixin",
		[]interface{}{props, options},
		&j,
	)

	return &j
}

// Create a mixin to apply properties to `AWS::RTBFabric::ResponderGateway`.
func NewCfnResponderGatewayPropsMixin_Override(c CfnResponderGatewayPropsMixin, props *CfnResponderGatewayMixinProps, options *awscdkcfnpropertymixins.CfnPropertyMixinOptions) {
	_init_.Initialize()

	_jsii_.Create(
		"@aws-cdk/cfn-property-mixins.aws_rtbfabric.CfnResponderGatewayPropsMixin",
		[]interface{}{props, options},
		c,
	)
}

// Checks if `x` is a Mixin.
//
// Returns: true if `x` is an object created from a class which extends `Mixin`.
func CfnResponderGatewayPropsMixin_IsMixin(x interface{}) *bool {
	_init_.Initialize()

	if err := validateCfnResponderGatewayPropsMixin_IsMixinParameters(x); err != nil {
		panic(err)
	}
	var returns *bool

	_jsii_.StaticInvoke(
		"@aws-cdk/cfn-property-mixins.aws_rtbfabric.CfnResponderGatewayPropsMixin",
		"isMixin",
		[]interface{}{x},
		&returns,
	)

	return returns
}

func CfnResponderGatewayPropsMixin_CFN_PROPERTY_KEYS() *[]*string {
	_init_.Initialize()
	var returns *[]*string
	_jsii_.StaticGet(
		"@aws-cdk/cfn-property-mixins.aws_rtbfabric.CfnResponderGatewayPropsMixin",
		"CFN_PROPERTY_KEYS",
		&returns,
	)
	return returns
}

func (c *jsiiProxy_CfnResponderGatewayPropsMixin) ApplyTo(construct constructs.IConstruct) {
	if err := c.validateApplyToParameters(construct); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		c,
		"applyTo",
		[]interface{}{construct},
	)
}

func (c *jsiiProxy_CfnResponderGatewayPropsMixin) Supports(construct constructs.IConstruct) *bool {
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

