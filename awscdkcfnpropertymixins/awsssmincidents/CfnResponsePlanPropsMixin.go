package awsssmincidents

import (
	_init_ "github.com/aws/aws-cdk-go/awscdkcfnpropertymixins/v2/jsii"
	_jsii_ "github.com/aws/jsii-runtime-go/runtime"

	"github.com/aws/aws-cdk-go/awscdk/v2"
	"github.com/aws/aws-cdk-go/awscdkcfnpropertymixins/v2"
	"github.com/aws/aws-cdk-go/awscdkcfnpropertymixins/v2/awsssmincidents/internal"
	"github.com/aws/constructs-go/constructs/v10"
)

// The `AWS::SSMIncidents::ResponsePlan` resource specifies the details of the response plan that are used when creating an incident.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { aws_ssmincidents as ssmincidents } from '@aws-cdk/cfn-property-mixins';
//   import * as cdk from 'aws-cdk-lib';
//
//   declare const mergeStrategy: cdk.IMergeStrategy;
//   const cfnResponsePlanPropsMixin = new ssmincidents.CfnResponsePlanPropsMixin({
//     actions: [{
//       ssmAutomation: {
//         documentName: 'documentName',
//         documentVersion: 'documentVersion',
//         dynamicParameters: [{
//           key: 'key',
//           value: {
//             variable: 'variable',
//           },
//         }],
//         parameters: [{
//           key: 'key',
//           values: ['values'],
//         }],
//         roleArn: 'roleArn',
//         targetAccount: 'targetAccount',
//       },
//     }],
//     chatChannel: {
//       chatbotSns: ['chatbotSns'],
//     },
//     displayName: 'displayName',
//     engagements: ['engagements'],
//     incidentTemplate: {
//       dedupeString: 'dedupeString',
//       impact: 123,
//       incidentTags: [{
//         key: 'key',
//         value: 'value',
//       }],
//       notificationTargets: [{
//         snsTopicArn: 'snsTopicArn',
//       }],
//       summary: 'summary',
//       title: 'title',
//     },
//     integrations: [{
//       pagerDutyConfiguration: {
//         name: 'name',
//         pagerDutyIncidentConfiguration: {
//           serviceId: 'serviceId',
//         },
//         secretId: 'secretId',
//       },
//     }],
//     name: 'name',
//     tags: [{
//       key: 'key',
//       value: 'value',
//     }],
//   }, /* all optional props */ {
//     strategy: mergeStrategy,
//   });
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-ssmincidents-responseplan.html
//
type CfnResponsePlanPropsMixin interface {
	awscdk.Mixin
	constructs.IMixin
	Props() *CfnResponsePlanMixinProps
	Strategy() awscdk.IMergeStrategy
	// Apply the mixin properties to the construct.
	ApplyTo(construct constructs.IConstruct)
	// Check if this mixin supports the given construct.
	Supports(construct constructs.IConstruct) *bool
}

// The jsii proxy struct for CfnResponsePlanPropsMixin
type jsiiProxy_CfnResponsePlanPropsMixin struct {
	internal.Type__awscdkMixin
	internal.Type__constructsIMixin
}

func (j *jsiiProxy_CfnResponsePlanPropsMixin) Props() *CfnResponsePlanMixinProps {
	var returns *CfnResponsePlanMixinProps
	_jsii_.Get(
		j,
		"props",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_CfnResponsePlanPropsMixin) Strategy() awscdk.IMergeStrategy {
	var returns awscdk.IMergeStrategy
	_jsii_.Get(
		j,
		"strategy",
		&returns,
	)
	return returns
}


// Create a mixin to apply properties to `AWS::SSMIncidents::ResponsePlan`.
func NewCfnResponsePlanPropsMixin(props *CfnResponsePlanMixinProps, options *awscdkcfnpropertymixins.CfnPropertyMixinOptions) CfnResponsePlanPropsMixin {
	_init_.Initialize()

	if err := validateNewCfnResponsePlanPropsMixinParameters(props, options); err != nil {
		panic(err)
	}
	j := jsiiProxy_CfnResponsePlanPropsMixin{}

	_jsii_.Create(
		"@aws-cdk/cfn-property-mixins.aws_ssmincidents.CfnResponsePlanPropsMixin",
		[]interface{}{props, options},
		&j,
	)

	return &j
}

// Create a mixin to apply properties to `AWS::SSMIncidents::ResponsePlan`.
func NewCfnResponsePlanPropsMixin_Override(c CfnResponsePlanPropsMixin, props *CfnResponsePlanMixinProps, options *awscdkcfnpropertymixins.CfnPropertyMixinOptions) {
	_init_.Initialize()

	_jsii_.Create(
		"@aws-cdk/cfn-property-mixins.aws_ssmincidents.CfnResponsePlanPropsMixin",
		[]interface{}{props, options},
		c,
	)
}

// Checks if `x` is a Mixin.
//
// Returns: true if `x` is an object created from a class which extends `Mixin`.
func CfnResponsePlanPropsMixin_IsMixin(x interface{}) *bool {
	_init_.Initialize()

	if err := validateCfnResponsePlanPropsMixin_IsMixinParameters(x); err != nil {
		panic(err)
	}
	var returns *bool

	_jsii_.StaticInvoke(
		"@aws-cdk/cfn-property-mixins.aws_ssmincidents.CfnResponsePlanPropsMixin",
		"isMixin",
		[]interface{}{x},
		&returns,
	)

	return returns
}

func CfnResponsePlanPropsMixin_CFN_PROPERTY_KEYS() *[]*string {
	_init_.Initialize()
	var returns *[]*string
	_jsii_.StaticGet(
		"@aws-cdk/cfn-property-mixins.aws_ssmincidents.CfnResponsePlanPropsMixin",
		"CFN_PROPERTY_KEYS",
		&returns,
	)
	return returns
}

func (c *jsiiProxy_CfnResponsePlanPropsMixin) ApplyTo(construct constructs.IConstruct) {
	if err := c.validateApplyToParameters(construct); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		c,
		"applyTo",
		[]interface{}{construct},
	)
}

func (c *jsiiProxy_CfnResponsePlanPropsMixin) Supports(construct constructs.IConstruct) *bool {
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

