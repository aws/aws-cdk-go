package awsrum

import (
	_init_ "github.com/aws/aws-cdk-go/awscdkcfnpropertymixins/v2/jsii"
	_jsii_ "github.com/aws/jsii-runtime-go/runtime"

	"github.com/aws/aws-cdk-go/awscdk/v2"
	"github.com/aws/aws-cdk-go/awscdkcfnpropertymixins/v2"
	"github.com/aws/aws-cdk-go/awscdkcfnpropertymixins/v2/awsrum/internal"
	"github.com/aws/constructs-go/constructs/v10"
)

// Creates a CloudWatch RUM app monitor, which you can use to collect telemetry data from your application and send it to CloudWatch RUM.
//
// The data includes performance and reliability information such as page load time, client-side errors, and user behavior.
//
// After you create an app monitor, sign in to the CloudWatch RUM console to get the JavaScript code snippet to add to your web application. For more information, see [How do I find a code snippet that I've already generated?](https://docs.aws.amazon.com/AmazonCloudWatch/latest/monitoring/CloudWatch-RUM-find-code-snippet.html)
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { aws_rum as rum } from '@aws-cdk/cfn-property-mixins';
//   import * as cdk from 'aws-cdk-lib';
//
//   declare const mergeStrategy: cdk.IMergeStrategy;
//   const cfnAppMonitorPropsMixin = new rum.CfnAppMonitorPropsMixin({
//     appMonitorConfiguration: {
//       allowCookies: false,
//       enableXRay: false,
//       excludedPages: ['excludedPages'],
//       favoritePages: ['favoritePages'],
//       guestRoleArn: 'guestRoleArn',
//       identityPoolId: 'identityPoolId',
//       includedPages: ['includedPages'],
//       metricDestinations: [{
//         destination: 'destination',
//         destinationArn: 'destinationArn',
//         iamRoleArn: 'iamRoleArn',
//         metricDefinitions: [{
//           dimensionKeys: {
//             dimensionKeysKey: 'dimensionKeys',
//           },
//           eventPattern: 'eventPattern',
//           name: 'name',
//           namespace: 'namespace',
//           unitLabel: 'unitLabel',
//           valueKey: 'valueKey',
//         }],
//       }],
//       sessionSampleRate: 123,
//       telemetries: ['telemetries'],
//     },
//     customEvents: {
//       status: 'status',
//     },
//     cwLogEnabled: false,
//     deobfuscationConfiguration: {
//       javaScriptSourceMaps: {
//         s3Uri: 's3Uri',
//         status: 'status',
//       },
//     },
//     domain: 'domain',
//     domainList: ['domainList'],
//     name: 'name',
//     platform: 'platform',
//     resourcePolicy: {
//       policyDocument: 'policyDocument',
//       policyRevisionId: 'policyRevisionId',
//     },
//     tags: [{
//       key: 'key',
//       value: 'value',
//     }],
//   }, /* all optional props */ {
//     strategy: mergeStrategy,
//   });
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-rum-appmonitor.html
//
type CfnAppMonitorPropsMixin interface {
	awscdk.Mixin
	constructs.IMixin
	Props() *CfnAppMonitorMixinProps
	Strategy() awscdk.IMergeStrategy
	// Apply the mixin properties to the construct.
	ApplyTo(construct constructs.IConstruct)
	// Check if this mixin supports the given construct.
	Supports(construct constructs.IConstruct) *bool
}

// The jsii proxy struct for CfnAppMonitorPropsMixin
type jsiiProxy_CfnAppMonitorPropsMixin struct {
	internal.Type__awscdkMixin
	internal.Type__constructsIMixin
}

func (j *jsiiProxy_CfnAppMonitorPropsMixin) Props() *CfnAppMonitorMixinProps {
	var returns *CfnAppMonitorMixinProps
	_jsii_.Get(
		j,
		"props",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_CfnAppMonitorPropsMixin) Strategy() awscdk.IMergeStrategy {
	var returns awscdk.IMergeStrategy
	_jsii_.Get(
		j,
		"strategy",
		&returns,
	)
	return returns
}


// Create a mixin to apply properties to `AWS::RUM::AppMonitor`.
func NewCfnAppMonitorPropsMixin(props *CfnAppMonitorMixinProps, options *awscdkcfnpropertymixins.CfnPropertyMixinOptions) CfnAppMonitorPropsMixin {
	_init_.Initialize()

	if err := validateNewCfnAppMonitorPropsMixinParameters(props, options); err != nil {
		panic(err)
	}
	j := jsiiProxy_CfnAppMonitorPropsMixin{}

	_jsii_.Create(
		"@aws-cdk/cfn-property-mixins.aws_rum.CfnAppMonitorPropsMixin",
		[]interface{}{props, options},
		&j,
	)

	return &j
}

// Create a mixin to apply properties to `AWS::RUM::AppMonitor`.
func NewCfnAppMonitorPropsMixin_Override(c CfnAppMonitorPropsMixin, props *CfnAppMonitorMixinProps, options *awscdkcfnpropertymixins.CfnPropertyMixinOptions) {
	_init_.Initialize()

	_jsii_.Create(
		"@aws-cdk/cfn-property-mixins.aws_rum.CfnAppMonitorPropsMixin",
		[]interface{}{props, options},
		c,
	)
}

// Checks if `x` is a Mixin.
//
// Returns: true if `x` is an object created from a class which extends `Mixin`.
func CfnAppMonitorPropsMixin_IsMixin(x interface{}) *bool {
	_init_.Initialize()

	if err := validateCfnAppMonitorPropsMixin_IsMixinParameters(x); err != nil {
		panic(err)
	}
	var returns *bool

	_jsii_.StaticInvoke(
		"@aws-cdk/cfn-property-mixins.aws_rum.CfnAppMonitorPropsMixin",
		"isMixin",
		[]interface{}{x},
		&returns,
	)

	return returns
}

func CfnAppMonitorPropsMixin_CFN_PROPERTY_KEYS() *[]*string {
	_init_.Initialize()
	var returns *[]*string
	_jsii_.StaticGet(
		"@aws-cdk/cfn-property-mixins.aws_rum.CfnAppMonitorPropsMixin",
		"CFN_PROPERTY_KEYS",
		&returns,
	)
	return returns
}

func (c *jsiiProxy_CfnAppMonitorPropsMixin) ApplyTo(construct constructs.IConstruct) {
	if err := c.validateApplyToParameters(construct); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		c,
		"applyTo",
		[]interface{}{construct},
	)
}

func (c *jsiiProxy_CfnAppMonitorPropsMixin) Supports(construct constructs.IConstruct) *bool {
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

