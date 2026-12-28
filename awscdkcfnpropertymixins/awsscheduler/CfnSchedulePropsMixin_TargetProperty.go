package awsscheduler


// The schedule's target.
//
// EventBridge Scheduler supports templated target that invoke common API operations, as well as universal targets that you can customize to invoke over 6,000 API operations across more than 270 services. You can only specify one templated or universal target for a schedule.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { aws_scheduler as scheduler } from '@aws-cdk/cfn-property-mixins';
//
//   declare const tags: any;
//   const targetProperty: scheduler.CfnSchedulePropsMixin.TargetProperty = {
//     arn: 'arn',
//     deadLetterConfig: {
//       arn: 'arn',
//     },
//     ecsParameters: {
//       capacityProviderStrategy: [{
//         base: 123,
//         capacityProvider: 'capacityProvider',
//         weight: 123,
//       }],
//       enableEcsManagedTags: false,
//       enableExecuteCommand: false,
//       group: 'group',
//       launchType: 'launchType',
//       networkConfiguration: {
//         awsvpcConfiguration: {
//           assignPublicIp: 'assignPublicIp',
//           securityGroups: ['securityGroups'],
//           subnets: ['subnets'],
//         },
//       },
//       placementConstraints: [{
//         expression: 'expression',
//         type: 'type',
//       }],
//       placementStrategy: [{
//         field: 'field',
//         type: 'type',
//       }],
//       platformVersion: 'platformVersion',
//       propagateTags: 'propagateTags',
//       referenceId: 'referenceId',
//       tags: tags,
//       taskCount: 123,
//       taskDefinitionArn: 'taskDefinitionArn',
//     },
//     eventBridgeParameters: {
//       detailType: 'detailType',
//       source: 'source',
//     },
//     eventBridgePutEventsV2Parameters: {
//       detailType: 'detailType',
//       source: 'source',
//     },
//     eventBridgePutRawEventsParameters: {
//       metadata: {
//         metadataKey: 'metadata',
//       },
//     },
//     input: 'input',
//     kinesisParameters: {
//       partitionKey: 'partitionKey',
//     },
//     retryPolicy: {
//       maximumEventAgeInSeconds: 123,
//       maximumRetryAttempts: 123,
//     },
//     roleArn: 'roleArn',
//     sageMakerPipelineParameters: {
//       pipelineParameterList: [{
//         name: 'name',
//         value: 'value',
//       }],
//     },
//     sqsParameters: {
//       messageGroupId: 'messageGroupId',
//     },
//   };
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-scheduler-schedule-target.html
//
type CfnSchedulePropsMixin_TargetProperty struct {
	// The Amazon Resource Name (ARN) of the target.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-scheduler-schedule-target.html#cfn-scheduler-schedule-target-arn
	//
	Arn interface{} `field:"optional" json:"arn" yaml:"arn"`
	// An object that contains information about an Amazon SQS queue that EventBridge Scheduler uses as a dead-letter queue for your schedule.
	//
	// If specified, EventBridge Scheduler delivers failed events that could not be successfully delivered to a target to the queue.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-scheduler-schedule-target.html#cfn-scheduler-schedule-target-deadletterconfig
	//
	DeadLetterConfig interface{} `field:"optional" json:"deadLetterConfig" yaml:"deadLetterConfig"`
	// The templated target type for the Amazon ECS [`RunTask`](https://docs.aws.amazon.com/AmazonECS/latest/APIReference/API_RunTask.html) API operation.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-scheduler-schedule-target.html#cfn-scheduler-schedule-target-ecsparameters
	//
	EcsParameters interface{} `field:"optional" json:"ecsParameters" yaml:"ecsParameters"`
	// The templated target type for the EventBridge [`PutEvents`](https://docs.aws.amazon.com/eventbridge/latest/APIReference/API_PutEvents.html) API operation.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-scheduler-schedule-target.html#cfn-scheduler-schedule-target-eventbridgeparameters
	//
	EventBridgeParameters interface{} `field:"optional" json:"eventBridgeParameters" yaml:"eventBridgeParameters"`
	// EventBridge PutEvent V2 predefined target type.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-scheduler-schedule-target.html#cfn-scheduler-schedule-target-eventbridgeputeventsv2parameters
	//
	EventBridgePutEventsV2Parameters interface{} `field:"optional" json:"eventBridgePutEventsV2Parameters" yaml:"eventBridgePutEventsV2Parameters"`
	// EventBridge PutRawEvent predefined target type.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-scheduler-schedule-target.html#cfn-scheduler-schedule-target-eventbridgeputraweventsparameters
	//
	EventBridgePutRawEventsParameters interface{} `field:"optional" json:"eventBridgePutRawEventsParameters" yaml:"eventBridgePutRawEventsParameters"`
	// The text, or well-formed JSON, passed to the target.
	//
	// If you are configuring a templated Lambda , AWS Step Functions , or Amazon EventBridge target, the input must be a well-formed JSON. For all other target types, a JSON is not required. If you do not specify anything for this field, Amazon EventBridge Scheduler delivers a default notification to the target.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-scheduler-schedule-target.html#cfn-scheduler-schedule-target-input
	//
	Input *string `field:"optional" json:"input" yaml:"input"`
	// The templated target type for the Amazon Kinesis [`PutRecord`](https://docs.aws.amazon.com/kinesis/latest/APIReference/API_PutRecord.html) API operation.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-scheduler-schedule-target.html#cfn-scheduler-schedule-target-kinesisparameters
	//
	KinesisParameters interface{} `field:"optional" json:"kinesisParameters" yaml:"kinesisParameters"`
	// A `RetryPolicy` object that includes information about the retry policy settings, including the maximum age of an event, and the maximum number of times EventBridge Scheduler will try to deliver the event to a target.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-scheduler-schedule-target.html#cfn-scheduler-schedule-target-retrypolicy
	//
	RetryPolicy interface{} `field:"optional" json:"retryPolicy" yaml:"retryPolicy"`
	// The Amazon Resource Name (ARN) of the IAM role that EventBridge Scheduler will use for this target when the schedule is invoked.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-scheduler-schedule-target.html#cfn-scheduler-schedule-target-rolearn
	//
	RoleArn interface{} `field:"optional" json:"roleArn" yaml:"roleArn"`
	// The templated target type for the Amazon SageMaker [`StartPipelineExecution`](https://docs.aws.amazon.com/sagemaker/latest/APIReference/API_StartPipelineExecution.html) API operation.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-scheduler-schedule-target.html#cfn-scheduler-schedule-target-sagemakerpipelineparameters
	//
	SageMakerPipelineParameters interface{} `field:"optional" json:"sageMakerPipelineParameters" yaml:"sageMakerPipelineParameters"`
	// The templated target type for the Amazon SQS [`SendMessage`](https://docs.aws.amazon.com/AWSSimpleQueueService/latest/APIReference/API_SendMessage.html) API operation. Contains the message group ID to use when the target is a FIFO queue. If you specify an Amazon SQS FIFO queue as a target, the queue must have content-based deduplication enabled. For more information, see [Using the Amazon SQS message deduplication ID](https://docs.aws.amazon.com/AWSSimpleQueueService/latest/SQSDeveloperGuide/using-messagededuplicationid-property.html) in the *Amazon SQS Developer Guide* .
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-scheduler-schedule-target.html#cfn-scheduler-schedule-target-sqsparameters
	//
	SqsParameters interface{} `field:"optional" json:"sqsParameters" yaml:"sqsParameters"`
}

