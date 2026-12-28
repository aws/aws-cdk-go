package awsscheduler

import (
	_init_ "github.com/aws/aws-cdk-go/awscdkcfnpropertymixins/v2/jsii"
	_jsii_ "github.com/aws/jsii-runtime-go/runtime"

	"github.com/aws/aws-cdk-go/awscdk/v2"
	"github.com/aws/aws-cdk-go/awscdkcfnpropertymixins/v2"
	"github.com/aws/aws-cdk-go/awscdkcfnpropertymixins/v2/awsscheduler/internal"
	"github.com/aws/constructs-go/constructs/v10"
)

// A *schedule* is the main resource you create, configure, and manage using Amazon EventBridge Scheduler.
//
// Every schedule has a *schedule expression* that determines when, and with what frequency, the schedule runs. EventBridge Scheduler supports three types of schedules: rate, cron, and one-time schedules. For more information about different schedule types, see [Schedule types](https://docs.aws.amazon.com/scheduler/latest/UserGuide/schedule-types.html) in the *EventBridge Scheduler User Guide* .
//
// When you create a schedule, you configure a target for the schedule to invoke. A target is an API operation that EventBridge Scheduler calls on your behalf every time your schedule runs. EventBridge Scheduler supports two types of targets: *templated* targets invoke common API operations across a core groups of services, and customizeable *universal* targets that you can use to call more than 6,000 operations across over 270 services. For more information about configuring targets, see [Managing targets](https://docs.aws.amazon.com/scheduler/latest/UserGuide/managing-targets.html) in the *EventBridge Scheduler User Guide* .
//
// For more information about managing schedules, changing the schedule state, setting up flexible time windows, and configuring a dead-letter queue for a schedule, see [Managing a schedule](https://docs.aws.amazon.com/scheduler/latest/UserGuide/managing-schedule.html) in the *EventBridge Scheduler User Guide* .
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { aws_scheduler as scheduler } from '@aws-cdk/cfn-property-mixins';
//   import * as cdk from 'aws-cdk-lib';
//
//   declare const mergeStrategy: cdk.IMergeStrategy;
//   declare const tags: any;
//   const cfnSchedulePropsMixin = new scheduler.CfnSchedulePropsMixin({
//     description: 'description',
//     endDate: 'endDate',
//     flexibleTimeWindow: {
//       maximumWindowInMinutes: 123,
//       mode: 'mode',
//     },
//     groupName: 'groupName',
//     kmsKeyArn: 'kmsKeyArn',
//     name: 'name',
//     scheduleExpression: 'scheduleExpression',
//     scheduleExpressionTimezone: 'scheduleExpressionTimezone',
//     startDate: 'startDate',
//     state: 'state',
//     target: {
//       arn: 'arn',
//       deadLetterConfig: {
//         arn: 'arn',
//       },
//       ecsParameters: {
//         capacityProviderStrategy: [{
//           base: 123,
//           capacityProvider: 'capacityProvider',
//           weight: 123,
//         }],
//         enableEcsManagedTags: false,
//         enableExecuteCommand: false,
//         group: 'group',
//         launchType: 'launchType',
//         networkConfiguration: {
//           awsvpcConfiguration: {
//             assignPublicIp: 'assignPublicIp',
//             securityGroups: ['securityGroups'],
//             subnets: ['subnets'],
//           },
//         },
//         placementConstraints: [{
//           expression: 'expression',
//           type: 'type',
//         }],
//         placementStrategy: [{
//           field: 'field',
//           type: 'type',
//         }],
//         platformVersion: 'platformVersion',
//         propagateTags: 'propagateTags',
//         referenceId: 'referenceId',
//         tags: tags,
//         taskCount: 123,
//         taskDefinitionArn: 'taskDefinitionArn',
//       },
//       eventBridgeParameters: {
//         detailType: 'detailType',
//         source: 'source',
//       },
//       eventBridgePutEventsV2Parameters: {
//         detailType: 'detailType',
//         source: 'source',
//       },
//       eventBridgePutRawEventsParameters: {
//         metadata: {
//           metadataKey: 'metadata',
//         },
//       },
//       input: 'input',
//       kinesisParameters: {
//         partitionKey: 'partitionKey',
//       },
//       retryPolicy: {
//         maximumEventAgeInSeconds: 123,
//         maximumRetryAttempts: 123,
//       },
//       roleArn: 'roleArn',
//       sageMakerPipelineParameters: {
//         pipelineParameterList: [{
//           name: 'name',
//           value: 'value',
//         }],
//       },
//       sqsParameters: {
//         messageGroupId: 'messageGroupId',
//       },
//     },
//   }, /* all optional props */ {
//     strategy: mergeStrategy,
//   });
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-scheduler-schedule.html
//
type CfnSchedulePropsMixin interface {
	awscdk.Mixin
	constructs.IMixin
	Props() *CfnScheduleMixinProps
	Strategy() awscdk.IMergeStrategy
	// Apply the mixin properties to the construct.
	ApplyTo(construct constructs.IConstruct)
	// Check if this mixin supports the given construct.
	Supports(construct constructs.IConstruct) *bool
}

// The jsii proxy struct for CfnSchedulePropsMixin
type jsiiProxy_CfnSchedulePropsMixin struct {
	internal.Type__awscdkMixin
	internal.Type__constructsIMixin
}

func (j *jsiiProxy_CfnSchedulePropsMixin) Props() *CfnScheduleMixinProps {
	var returns *CfnScheduleMixinProps
	_jsii_.Get(
		j,
		"props",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_CfnSchedulePropsMixin) Strategy() awscdk.IMergeStrategy {
	var returns awscdk.IMergeStrategy
	_jsii_.Get(
		j,
		"strategy",
		&returns,
	)
	return returns
}


// Create a mixin to apply properties to `AWS::Scheduler::Schedule`.
func NewCfnSchedulePropsMixin(props *CfnScheduleMixinProps, options *awscdkcfnpropertymixins.CfnPropertyMixinOptions) CfnSchedulePropsMixin {
	_init_.Initialize()

	if err := validateNewCfnSchedulePropsMixinParameters(props, options); err != nil {
		panic(err)
	}
	j := jsiiProxy_CfnSchedulePropsMixin{}

	_jsii_.Create(
		"@aws-cdk/cfn-property-mixins.aws_scheduler.CfnSchedulePropsMixin",
		[]interface{}{props, options},
		&j,
	)

	return &j
}

// Create a mixin to apply properties to `AWS::Scheduler::Schedule`.
func NewCfnSchedulePropsMixin_Override(c CfnSchedulePropsMixin, props *CfnScheduleMixinProps, options *awscdkcfnpropertymixins.CfnPropertyMixinOptions) {
	_init_.Initialize()

	_jsii_.Create(
		"@aws-cdk/cfn-property-mixins.aws_scheduler.CfnSchedulePropsMixin",
		[]interface{}{props, options},
		c,
	)
}

// Checks if `x` is a Mixin.
//
// Returns: true if `x` is an object created from a class which extends `Mixin`.
func CfnSchedulePropsMixin_IsMixin(x interface{}) *bool {
	_init_.Initialize()

	if err := validateCfnSchedulePropsMixin_IsMixinParameters(x); err != nil {
		panic(err)
	}
	var returns *bool

	_jsii_.StaticInvoke(
		"@aws-cdk/cfn-property-mixins.aws_scheduler.CfnSchedulePropsMixin",
		"isMixin",
		[]interface{}{x},
		&returns,
	)

	return returns
}

func CfnSchedulePropsMixin_CFN_PROPERTY_KEYS() *[]*string {
	_init_.Initialize()
	var returns *[]*string
	_jsii_.StaticGet(
		"@aws-cdk/cfn-property-mixins.aws_scheduler.CfnSchedulePropsMixin",
		"CFN_PROPERTY_KEYS",
		&returns,
	)
	return returns
}

func (c *jsiiProxy_CfnSchedulePropsMixin) ApplyTo(construct constructs.IConstruct) {
	if err := c.validateApplyToParameters(construct); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		c,
		"applyTo",
		[]interface{}{construct},
	)
}

func (c *jsiiProxy_CfnSchedulePropsMixin) Supports(construct constructs.IConstruct) *bool {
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

