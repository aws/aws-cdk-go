package awsxray

import (
	_init_ "github.com/aws/aws-cdk-go/awscdkcfnpropertymixins/v2/jsii"
	_jsii_ "github.com/aws/jsii-runtime-go/runtime"

	"github.com/aws/aws-cdk-go/awscdk/v2"
	"github.com/aws/aws-cdk-go/awscdkcfnpropertymixins/v2"
	"github.com/aws/aws-cdk-go/awscdkcfnpropertymixins/v2/awsxray/internal"
	"github.com/aws/constructs-go/constructs/v10"
)

// Use the `AWS::XRay::SamplingRule` resource to specify a sampling rule, which controls sampling behavior for instrumented applications.
//
// Include a `SamplingRule` entity to create or update a sampling rule.
//
// > `SamplingRule.Version` can only be set when creating a sampling rule. Updating the version will cause the update to fail.
//
// Services retrieve rules with [GetSamplingRules](https://docs.aws.amazon.com//xray/latest/api/API_GetSamplingRules.html) , and evaluate each rule in ascending order of *priority* for each request. If a rule matches, the service records a trace, borrowing it from the reservoir size. After 10 seconds, the service reports back to X-Ray with [GetSamplingTargets](https://docs.aws.amazon.com//xray/latest/api/API_GetSamplingTargets.html) to get updated versions of each in-use rule. The updated rule contains a trace quota that the service can use instead of borrowing from the reservoir.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { aws_xray as xray } from '@aws-cdk/cfn-property-mixins';
//   import * as cdk from 'aws-cdk-lib';
//
//   declare const mergeStrategy: cdk.IMergeStrategy;
//   const cfnSamplingRulePropsMixin = new xray.CfnSamplingRulePropsMixin({
//     ruleName: 'ruleName',
//     samplingRule: {
//       attributes: {
//         attributesKey: 'attributes',
//       },
//       fixedRate: 123,
//       host: 'host',
//       httpMethod: 'httpMethod',
//       priority: 123,
//       reservoirSize: 123,
//       resourceArn: 'resourceArn',
//       ruleArn: 'ruleArn',
//       ruleName: 'ruleName',
//       samplingRateBoost: {
//         cooldownWindowMinutes: 123,
//         maxRate: 123,
//       },
//       serviceName: 'serviceName',
//       serviceType: 'serviceType',
//       urlPath: 'urlPath',
//       version: 123,
//     },
//     samplingRuleRecord: {
//       createdAt: 'createdAt',
//       modifiedAt: 'modifiedAt',
//       samplingRule: {
//         attributes: {
//           attributesKey: 'attributes',
//         },
//         fixedRate: 123,
//         host: 'host',
//         httpMethod: 'httpMethod',
//         priority: 123,
//         reservoirSize: 123,
//         resourceArn: 'resourceArn',
//         ruleArn: 'ruleArn',
//         ruleName: 'ruleName',
//         samplingRateBoost: {
//           cooldownWindowMinutes: 123,
//           maxRate: 123,
//         },
//         serviceName: 'serviceName',
//         serviceType: 'serviceType',
//         urlPath: 'urlPath',
//         version: 123,
//       },
//     },
//     samplingRuleUpdate: {
//       attributes: {
//         attributesKey: 'attributes',
//       },
//       fixedRate: 123,
//       host: 'host',
//       httpMethod: 'httpMethod',
//       priority: 123,
//       reservoirSize: 123,
//       resourceArn: 'resourceArn',
//       ruleArn: 'ruleArn',
//       ruleName: 'ruleName',
//       samplingRateBoost: {
//         cooldownWindowMinutes: 123,
//         maxRate: 123,
//       },
//       serviceName: 'serviceName',
//       serviceType: 'serviceType',
//       urlPath: 'urlPath',
//     },
//     tags: [{
//       key: 'key',
//       value: 'value',
//     }],
//   }, /* all optional props */ {
//     strategy: mergeStrategy,
//   });
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-xray-samplingrule.html
//
type CfnSamplingRulePropsMixin interface {
	awscdk.Mixin
	constructs.IMixin
	Props() *CfnSamplingRuleMixinProps
	Strategy() awscdk.IMergeStrategy
	// Apply the mixin properties to the construct.
	ApplyTo(construct constructs.IConstruct)
	// Check if this mixin supports the given construct.
	Supports(construct constructs.IConstruct) *bool
}

// The jsii proxy struct for CfnSamplingRulePropsMixin
type jsiiProxy_CfnSamplingRulePropsMixin struct {
	internal.Type__awscdkMixin
	internal.Type__constructsIMixin
}

func (j *jsiiProxy_CfnSamplingRulePropsMixin) Props() *CfnSamplingRuleMixinProps {
	var returns *CfnSamplingRuleMixinProps
	_jsii_.Get(
		j,
		"props",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_CfnSamplingRulePropsMixin) Strategy() awscdk.IMergeStrategy {
	var returns awscdk.IMergeStrategy
	_jsii_.Get(
		j,
		"strategy",
		&returns,
	)
	return returns
}


// Create a mixin to apply properties to `AWS::XRay::SamplingRule`.
func NewCfnSamplingRulePropsMixin(props *CfnSamplingRuleMixinProps, options *awscdkcfnpropertymixins.CfnPropertyMixinOptions) CfnSamplingRulePropsMixin {
	_init_.Initialize()

	if err := validateNewCfnSamplingRulePropsMixinParameters(props, options); err != nil {
		panic(err)
	}
	j := jsiiProxy_CfnSamplingRulePropsMixin{}

	_jsii_.Create(
		"@aws-cdk/cfn-property-mixins.aws_xray.CfnSamplingRulePropsMixin",
		[]interface{}{props, options},
		&j,
	)

	return &j
}

// Create a mixin to apply properties to `AWS::XRay::SamplingRule`.
func NewCfnSamplingRulePropsMixin_Override(c CfnSamplingRulePropsMixin, props *CfnSamplingRuleMixinProps, options *awscdkcfnpropertymixins.CfnPropertyMixinOptions) {
	_init_.Initialize()

	_jsii_.Create(
		"@aws-cdk/cfn-property-mixins.aws_xray.CfnSamplingRulePropsMixin",
		[]interface{}{props, options},
		c,
	)
}

// Checks if `x` is a Mixin.
//
// Returns: true if `x` is an object created from a class which extends `Mixin`.
func CfnSamplingRulePropsMixin_IsMixin(x interface{}) *bool {
	_init_.Initialize()

	if err := validateCfnSamplingRulePropsMixin_IsMixinParameters(x); err != nil {
		panic(err)
	}
	var returns *bool

	_jsii_.StaticInvoke(
		"@aws-cdk/cfn-property-mixins.aws_xray.CfnSamplingRulePropsMixin",
		"isMixin",
		[]interface{}{x},
		&returns,
	)

	return returns
}

func CfnSamplingRulePropsMixin_CFN_PROPERTY_KEYS() *[]*string {
	_init_.Initialize()
	var returns *[]*string
	_jsii_.StaticGet(
		"@aws-cdk/cfn-property-mixins.aws_xray.CfnSamplingRulePropsMixin",
		"CFN_PROPERTY_KEYS",
		&returns,
	)
	return returns
}

func (c *jsiiProxy_CfnSamplingRulePropsMixin) ApplyTo(construct constructs.IConstruct) {
	if err := c.validateApplyToParameters(construct); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		c,
		"applyTo",
		[]interface{}{construct},
	)
}

func (c *jsiiProxy_CfnSamplingRulePropsMixin) Supports(construct constructs.IConstruct) *bool {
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

