package awssecurityhub

import (
	_init_ "github.com/aws/aws-cdk-go/awscdkcfnpropertymixins/v2/jsii"
	_jsii_ "github.com/aws/jsii-runtime-go/runtime"

	"github.com/aws/aws-cdk-go/awscdk/v2"
	"github.com/aws/aws-cdk-go/awscdkcfnpropertymixins/v2"
	"github.com/aws/aws-cdk-go/awscdkcfnpropertymixins/v2/awssecurityhub/internal"
	"github.com/aws/constructs-go/constructs/v10"
)

// The `AWS::SecurityHub::AutomationRule` resource specifies an automation rule based on input parameters.
//
// For more information, see [Automation rules](https://docs.aws.amazon.com/securityhub/latest/userguide/automation-rules.html) in the *AWS Security Hub CSPM User Guide* .
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { aws_securityhub as securityhub } from '@aws-cdk/cfn-property-mixins';
//   import * as cdk from 'aws-cdk-lib';
//
//   declare const mergeStrategy: cdk.IMergeStrategy;
//   const cfnAutomationRulePropsMixin = new securityhub.CfnAutomationRulePropsMixin({
//     actions: [{
//       findingFieldsUpdate: {
//         confidence: 123,
//         criticality: 123,
//         note: {
//           text: 'text',
//           updatedBy: 'updatedBy',
//         },
//         relatedFindings: [{
//           id: 'id',
//           productArn: 'productArn',
//         }],
//         severity: {
//           label: 'label',
//           normalized: 123,
//           product: 123,
//         },
//         types: ['types'],
//         userDefinedFields: {
//           userDefinedFieldsKey: 'userDefinedFields',
//         },
//         verificationState: 'verificationState',
//         workflow: {
//           status: 'status',
//         },
//       },
//       type: 'type',
//     }],
//     criteria: {
//       awsAccountId: [{
//         comparison: 'comparison',
//         value: 'value',
//       }],
//       companyName: [{
//         comparison: 'comparison',
//         value: 'value',
//       }],
//       complianceAssociatedStandardsId: [{
//         comparison: 'comparison',
//         value: 'value',
//       }],
//       complianceSecurityControlId: [{
//         comparison: 'comparison',
//         value: 'value',
//       }],
//       complianceStatus: [{
//         comparison: 'comparison',
//         value: 'value',
//       }],
//       confidence: [{
//         eq: 123,
//         gte: 123,
//         lte: 123,
//       }],
//       createdAt: [{
//         dateRange: {
//           unit: 'unit',
//           value: 123,
//         },
//         end: 'end',
//         start: 'start',
//       }],
//       criticality: [{
//         eq: 123,
//         gte: 123,
//         lte: 123,
//       }],
//       description: [{
//         comparison: 'comparison',
//         value: 'value',
//       }],
//       firstObservedAt: [{
//         dateRange: {
//           unit: 'unit',
//           value: 123,
//         },
//         end: 'end',
//         start: 'start',
//       }],
//       generatorId: [{
//         comparison: 'comparison',
//         value: 'value',
//       }],
//       id: [{
//         comparison: 'comparison',
//         value: 'value',
//       }],
//       lastObservedAt: [{
//         dateRange: {
//           unit: 'unit',
//           value: 123,
//         },
//         end: 'end',
//         start: 'start',
//       }],
//       noteText: [{
//         comparison: 'comparison',
//         value: 'value',
//       }],
//       noteUpdatedAt: [{
//         dateRange: {
//           unit: 'unit',
//           value: 123,
//         },
//         end: 'end',
//         start: 'start',
//       }],
//       noteUpdatedBy: [{
//         comparison: 'comparison',
//         value: 'value',
//       }],
//       productArn: [{
//         comparison: 'comparison',
//         value: 'value',
//       }],
//       productName: [{
//         comparison: 'comparison',
//         value: 'value',
//       }],
//       recordState: [{
//         comparison: 'comparison',
//         value: 'value',
//       }],
//       relatedFindingsId: [{
//         comparison: 'comparison',
//         value: 'value',
//       }],
//       relatedFindingsProductArn: [{
//         comparison: 'comparison',
//         value: 'value',
//       }],
//       resourceDetailsOther: [{
//         comparison: 'comparison',
//         key: 'key',
//         value: 'value',
//       }],
//       resourceId: [{
//         comparison: 'comparison',
//         value: 'value',
//       }],
//       resourcePartition: [{
//         comparison: 'comparison',
//         value: 'value',
//       }],
//       resourceRegion: [{
//         comparison: 'comparison',
//         value: 'value',
//       }],
//       resourceTags: [{
//         comparison: 'comparison',
//         key: 'key',
//         value: 'value',
//       }],
//       resourceType: [{
//         comparison: 'comparison',
//         value: 'value',
//       }],
//       severityLabel: [{
//         comparison: 'comparison',
//         value: 'value',
//       }],
//       sourceUrl: [{
//         comparison: 'comparison',
//         value: 'value',
//       }],
//       title: [{
//         comparison: 'comparison',
//         value: 'value',
//       }],
//       type: [{
//         comparison: 'comparison',
//         value: 'value',
//       }],
//       updatedAt: [{
//         dateRange: {
//           unit: 'unit',
//           value: 123,
//         },
//         end: 'end',
//         start: 'start',
//       }],
//       userDefinedFields: [{
//         comparison: 'comparison',
//         key: 'key',
//         value: 'value',
//       }],
//       verificationState: [{
//         comparison: 'comparison',
//         value: 'value',
//       }],
//       workflowStatus: [{
//         comparison: 'comparison',
//         value: 'value',
//       }],
//     },
//     description: 'description',
//     isTerminal: false,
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
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-securityhub-automationrule.html
//
type CfnAutomationRulePropsMixin interface {
	awscdk.Mixin
	constructs.IMixin
	Props() *CfnAutomationRuleMixinProps
	Strategy() awscdk.IMergeStrategy
	// Apply the mixin properties to the construct.
	ApplyTo(construct constructs.IConstruct)
	// Check if this mixin supports the given construct.
	Supports(construct constructs.IConstruct) *bool
}

// The jsii proxy struct for CfnAutomationRulePropsMixin
type jsiiProxy_CfnAutomationRulePropsMixin struct {
	internal.Type__awscdkMixin
	internal.Type__constructsIMixin
}

func (j *jsiiProxy_CfnAutomationRulePropsMixin) Props() *CfnAutomationRuleMixinProps {
	var returns *CfnAutomationRuleMixinProps
	_jsii_.Get(
		j,
		"props",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_CfnAutomationRulePropsMixin) Strategy() awscdk.IMergeStrategy {
	var returns awscdk.IMergeStrategy
	_jsii_.Get(
		j,
		"strategy",
		&returns,
	)
	return returns
}


// Create a mixin to apply properties to `AWS::SecurityHub::AutomationRule`.
func NewCfnAutomationRulePropsMixin(props *CfnAutomationRuleMixinProps, options *awscdkcfnpropertymixins.CfnPropertyMixinOptions) CfnAutomationRulePropsMixin {
	_init_.Initialize()

	if err := validateNewCfnAutomationRulePropsMixinParameters(props, options); err != nil {
		panic(err)
	}
	j := jsiiProxy_CfnAutomationRulePropsMixin{}

	_jsii_.Create(
		"@aws-cdk/cfn-property-mixins.aws_securityhub.CfnAutomationRulePropsMixin",
		[]interface{}{props, options},
		&j,
	)

	return &j
}

// Create a mixin to apply properties to `AWS::SecurityHub::AutomationRule`.
func NewCfnAutomationRulePropsMixin_Override(c CfnAutomationRulePropsMixin, props *CfnAutomationRuleMixinProps, options *awscdkcfnpropertymixins.CfnPropertyMixinOptions) {
	_init_.Initialize()

	_jsii_.Create(
		"@aws-cdk/cfn-property-mixins.aws_securityhub.CfnAutomationRulePropsMixin",
		[]interface{}{props, options},
		c,
	)
}

// Checks if `x` is a Mixin.
//
// Returns: true if `x` is an object created from a class which extends `Mixin`.
func CfnAutomationRulePropsMixin_IsMixin(x interface{}) *bool {
	_init_.Initialize()

	if err := validateCfnAutomationRulePropsMixin_IsMixinParameters(x); err != nil {
		panic(err)
	}
	var returns *bool

	_jsii_.StaticInvoke(
		"@aws-cdk/cfn-property-mixins.aws_securityhub.CfnAutomationRulePropsMixin",
		"isMixin",
		[]interface{}{x},
		&returns,
	)

	return returns
}

func CfnAutomationRulePropsMixin_CFN_PROPERTY_KEYS() *[]*string {
	_init_.Initialize()
	var returns *[]*string
	_jsii_.StaticGet(
		"@aws-cdk/cfn-property-mixins.aws_securityhub.CfnAutomationRulePropsMixin",
		"CFN_PROPERTY_KEYS",
		&returns,
	)
	return returns
}

func (c *jsiiProxy_CfnAutomationRulePropsMixin) ApplyTo(construct constructs.IConstruct) {
	if err := c.validateApplyToParameters(construct); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		c,
		"applyTo",
		[]interface{}{construct},
	)
}

func (c *jsiiProxy_CfnAutomationRulePropsMixin) Supports(construct constructs.IConstruct) *bool {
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

