package awsscheduler


// Properties for CfnSchedulePropsMixin.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { aws_scheduler as scheduler } from '@aws-cdk/cfn-property-mixins';
//
//   declare const tags: any;
//   const cfnScheduleMixinProps: scheduler.CfnScheduleMixinProps = {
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
//   };
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-scheduler-schedule.html
//
type CfnScheduleMixinProps struct {
	// The description you specify for the schedule.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-scheduler-schedule.html#cfn-scheduler-schedule-description
	//
	Description *string `field:"optional" json:"description" yaml:"description"`
	// The date, in UTC, before which the schedule can invoke its target.
	//
	// Depending on the schedule's recurrence expression, invocations might stop on, or before, the `EndDate` you specify.
	// EventBridge Scheduler ignores `EndDate` for one-time schedules.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-scheduler-schedule.html#cfn-scheduler-schedule-enddate
	//
	EndDate *string `field:"optional" json:"endDate" yaml:"endDate"`
	// Allows you to configure a time window during which EventBridge Scheduler invokes the schedule.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-scheduler-schedule.html#cfn-scheduler-schedule-flexibletimewindow
	//
	FlexibleTimeWindow interface{} `field:"optional" json:"flexibleTimeWindow" yaml:"flexibleTimeWindow"`
	// The name of the schedule group associated with this schedule.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-scheduler-schedule.html#cfn-scheduler-schedule-groupname
	//
	GroupName *string `field:"optional" json:"groupName" yaml:"groupName"`
	// The Amazon Resource Name (ARN) for the customer managed KMS key that EventBridge Scheduler will use to encrypt and decrypt your data.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-scheduler-schedule.html#cfn-scheduler-schedule-kmskeyarn
	//
	KmsKeyArn interface{} `field:"optional" json:"kmsKeyArn" yaml:"kmsKeyArn"`
	// The name of the schedule.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-scheduler-schedule.html#cfn-scheduler-schedule-name
	//
	Name *string `field:"optional" json:"name" yaml:"name"`
	// The expression that defines when the schedule runs. The following formats are supported.
	//
	// - `at` expression - `at(yyyy-mm-ddThh:mm:ss)`
	// - `rate` expression - `rate(value unit)`
	// - `cron` expression - `cron(fields)`
	//
	// You can use `at` expressions to create one-time schedules that invoke a target once, at the time and in the time zone, that you specify. You can use `rate` and `cron` expressions to create recurring schedules. Rate-based schedules are useful when you want to invoke a target at regular intervals, such as every 15 minutes or every five days. Cron-based schedules are useful when you want to invoke a target periodically at a specific time, such as at 8:00 am (UTC+0) every 1st day of the month.
	//
	// A `cron` expression consists of six fields separated by white spaces: `(minutes hours day_of_month month day_of_week year)` .
	//
	// A `rate` expression consists of a *value* as a positive integer, and a *unit* with the following options: `minute` | `minutes` | `hour` | `hours` | `day` | `days`
	//
	// For more information and examples, see [Schedule types on EventBridge Scheduler](https://docs.aws.amazon.com/scheduler/latest/UserGuide/schedule-types.html) in the *EventBridge Scheduler User Guide* .
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-scheduler-schedule.html#cfn-scheduler-schedule-scheduleexpression
	//
	ScheduleExpression *string `field:"optional" json:"scheduleExpression" yaml:"scheduleExpression"`
	// The timezone in which the scheduling expression is evaluated.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-scheduler-schedule.html#cfn-scheduler-schedule-scheduleexpressiontimezone
	//
	ScheduleExpressionTimezone *string `field:"optional" json:"scheduleExpressionTimezone" yaml:"scheduleExpressionTimezone"`
	// The date, in UTC, after which the schedule can begin invoking its target.
	//
	// Depending on the schedule's recurrence expression, invocations might occur on, or after, the `StartDate` you specify.
	// EventBridge Scheduler ignores `StartDate` for one-time schedules.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-scheduler-schedule.html#cfn-scheduler-schedule-startdate
	//
	StartDate *string `field:"optional" json:"startDate" yaml:"startDate"`
	// Specifies whether the schedule is enabled or disabled.
	//
	// *Allowed Values* : `ENABLED` | `DISABLED`.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-scheduler-schedule.html#cfn-scheduler-schedule-state
	//
	State *string `field:"optional" json:"state" yaml:"state"`
	// The schedule's target details.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-scheduler-schedule.html#cfn-scheduler-schedule-target
	//
	Target interface{} `field:"optional" json:"target" yaml:"target"`
}

