package awssecurityhub

import (
	_init_ "github.com/aws/aws-cdk-go/awscdkcfnpropertymixins/v2/jsii"
	_jsii_ "github.com/aws/jsii-runtime-go/runtime"

	"github.com/aws/aws-cdk-go/awscdk/v2"
	"github.com/aws/aws-cdk-go/awscdkcfnpropertymixins/v2"
	"github.com/aws/aws-cdk-go/awscdkcfnpropertymixins/v2/awssecurityhub/internal"
	"github.com/aws/constructs-go/constructs/v10"
)

// Creates a V2 automation rule.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { aws_securityhub as securityhub } from '@aws-cdk/cfn-property-mixins';
//   import * as cdk from 'aws-cdk-lib';
//
//   declare const mergeStrategy: cdk.IMergeStrategy;
//   const cfnAutomationRuleV2PropsMixin = new securityhub.CfnAutomationRuleV2PropsMixin({
//     actions: [{
//       externalIntegrationConfiguration: {
//         connectorArn: 'connectorArn',
//       },
//       findingFieldsUpdate: {
//         comment: 'comment',
//         severityId: 123,
//         statusId: 123,
//       },
//       type: 'type',
//     }],
//     criteria: {
//       ocsfFindingCriteria: {
//         compositeFilters: [{
//           booleanFilters: [{
//             fieldName: 'fieldName',
//             filter: {
//               value: false,
//             },
//           }],
//           dateFilters: [{
//             fieldName: 'fieldName',
//             filter: {
//               dateRange: {
//                 unit: 'unit',
//                 value: 123,
//               },
//               end: 'end',
//               start: 'start',
//             },
//           }],
//           mapFilters: [{
//             fieldName: 'fieldName',
//             filter: {
//               comparison: 'comparison',
//               key: 'key',
//               value: 'value',
//             },
//           }],
//           numberFilters: [{
//             fieldName: 'fieldName',
//             filter: {
//               eq: 123,
//               gte: 123,
//               lte: 123,
//             },
//           }],
//           operator: 'operator',
//           stringFilters: [{
//             fieldName: 'fieldName',
//             filter: {
//               comparison: 'comparison',
//               value: 'value',
//             },
//           }],
//         }],
//         compositeOperator: 'compositeOperator',
//       },
//     },
//     description: 'description',
//     ruleName: 'ruleName',
//     ruleOrder: 123,
//     ruleStatus: 'ruleStatus',
//     tags: {
//       tagsKey: 'tags',
//     },
//   }, /* all optional props */ {
//     strategy: mergeStrategy,
//   });
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-securityhub-automationrulev2.html
//
type CfnAutomationRuleV2PropsMixin interface {
	awscdk.Mixin
	constructs.IMixin
	Props() *CfnAutomationRuleV2MixinProps
	Strategy() awscdk.IMergeStrategy
	// Apply the mixin properties to the construct.
	ApplyTo(construct constructs.IConstruct)
	// Check if this mixin supports the given construct.
	Supports(construct constructs.IConstruct) *bool
}

// The jsii proxy struct for CfnAutomationRuleV2PropsMixin
type jsiiProxy_CfnAutomationRuleV2PropsMixin struct {
	internal.Type__awscdkMixin
	internal.Type__constructsIMixin
}

func (j *jsiiProxy_CfnAutomationRuleV2PropsMixin) Props() *CfnAutomationRuleV2MixinProps {
	var returns *CfnAutomationRuleV2MixinProps
	_jsii_.Get(
		j,
		"props",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_CfnAutomationRuleV2PropsMixin) Strategy() awscdk.IMergeStrategy {
	var returns awscdk.IMergeStrategy
	_jsii_.Get(
		j,
		"strategy",
		&returns,
	)
	return returns
}


// Create a mixin to apply properties to `AWS::SecurityHub::AutomationRuleV2`.
func NewCfnAutomationRuleV2PropsMixin(props *CfnAutomationRuleV2MixinProps, options *awscdkcfnpropertymixins.CfnPropertyMixinOptions) CfnAutomationRuleV2PropsMixin {
	_init_.Initialize()

	if err := validateNewCfnAutomationRuleV2PropsMixinParameters(props, options); err != nil {
		panic(err)
	}
	j := jsiiProxy_CfnAutomationRuleV2PropsMixin{}

	_jsii_.Create(
		"@aws-cdk/cfn-property-mixins.aws_securityhub.CfnAutomationRuleV2PropsMixin",
		[]interface{}{props, options},
		&j,
	)

	return &j
}

// Create a mixin to apply properties to `AWS::SecurityHub::AutomationRuleV2`.
func NewCfnAutomationRuleV2PropsMixin_Override(c CfnAutomationRuleV2PropsMixin, props *CfnAutomationRuleV2MixinProps, options *awscdkcfnpropertymixins.CfnPropertyMixinOptions) {
	_init_.Initialize()

	_jsii_.Create(
		"@aws-cdk/cfn-property-mixins.aws_securityhub.CfnAutomationRuleV2PropsMixin",
		[]interface{}{props, options},
		c,
	)
}

// Checks if `x` is a Mixin.
//
// Returns: true if `x` is an object created from a class which extends `Mixin`.
func CfnAutomationRuleV2PropsMixin_IsMixin(x interface{}) *bool {
	_init_.Initialize()

	if err := validateCfnAutomationRuleV2PropsMixin_IsMixinParameters(x); err != nil {
		panic(err)
	}
	var returns *bool

	_jsii_.StaticInvoke(
		"@aws-cdk/cfn-property-mixins.aws_securityhub.CfnAutomationRuleV2PropsMixin",
		"isMixin",
		[]interface{}{x},
		&returns,
	)

	return returns
}

func CfnAutomationRuleV2PropsMixin_CFN_PROPERTY_KEYS() *[]*string {
	_init_.Initialize()
	var returns *[]*string
	_jsii_.StaticGet(
		"@aws-cdk/cfn-property-mixins.aws_securityhub.CfnAutomationRuleV2PropsMixin",
		"CFN_PROPERTY_KEYS",
		&returns,
	)
	return returns
}

func (c *jsiiProxy_CfnAutomationRuleV2PropsMixin) ApplyTo(construct constructs.IConstruct) {
	if err := c.validateApplyToParameters(construct); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		c,
		"applyTo",
		[]interface{}{construct},
	)
}

func (c *jsiiProxy_CfnAutomationRuleV2PropsMixin) Supports(construct constructs.IConstruct) *bool {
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

