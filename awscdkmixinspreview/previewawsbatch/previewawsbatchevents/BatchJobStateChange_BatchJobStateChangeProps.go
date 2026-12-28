package previewawsbatchevents

import (
	"github.com/aws/aws-cdk-go/awscdk/v2"
)

// Props type for aws.batch@BatchJobStateChange event.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { events as batch_events } from '@aws-cdk/mixins-preview/aws-batch';
//
//   declare const networkInterfaces: any;
//   const batchJobStateChangeProps: batch_events.BatchJobStateChange.BatchJobStateChangeProps = {
//     attempts: [{
//       container: {
//         containerInstanceArn: ['containerInstanceArn'],
//         exitCode: ['exitCode'],
//         logStreamName: ['logStreamName'],
//         networkInterfaces: [networkInterfaces],
//         taskArn: ['taskArn'],
//       },
//       startedAt: ['startedAt'],
//       statusReason: ['statusReason'],
//       stoppedAt: ['stoppedAt'],
//     }],
//     container: {
//       command: ['command'],
//       containerInstanceArn: ['containerInstanceArn'],
//       environment: [{
//         name: ['name'],
//         value: ['value'],
//       }],
//       exitCode: ['exitCode'],
//       image: ['image'],
//       logStreamName: ['logStreamName'],
//       memory: ['memory'],
//       mountPoints: [{
//         containerPath: ['containerPath'],
//         readOnly: ['readOnly'],
//         sourceVolume: ['sourceVolume'],
//       }],
//       networkInterfaces: [{
//         attachmentId: ['attachmentId'],
//         ipv6Address: ['ipv6Address'],
//         privateIpv4Address: ['privateIpv4Address'],
//       }],
//       resourceRequirements: [{
//         type: ['type'],
//         value: ['value'],
//       }],
//       taskArn: ['taskArn'],
//       ulimits: [{
//         hardLimit: ['hardLimit'],
//         name: ['name'],
//         softLimit: ['softLimit'],
//       }],
//       vcpus: ['vcpus'],
//       volumes: [{
//         host: {
//           sourcePath: ['sourcePath'],
//         },
//         name: ['name'],
//       }],
//     },
//     createdAt: ['createdAt'],
//     dependsOn: [{
//       jobId: ['jobId'],
//       type: ['type'],
//     }],
//     eventMetadata: {
//       region: ['region'],
//       resources: ['resources'],
//       version: ['version'],
//     },
//     jobDefinition: ['jobDefinition'],
//     jobId: ['jobId'],
//     jobName: ['jobName'],
//     jobQueue: ['jobQueue'],
//     parameters: ['parameters'],
//     retryStrategy: {
//       attempts: ['attempts'],
//     },
//     startedAt: ['startedAt'],
//     status: ['status'],
//     statusReason: ['statusReason'],
//     stoppedAt: ['stoppedAt'],
//   };
//
// Experimental.
type BatchJobStateChange_BatchJobStateChangeProps struct {
	// attempts property.
	//
	// Specify an array of string values to match this event if the actual value of attempts is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	Attempts *[]*BatchJobStateChange_BatchJobStateChangeItem `field:"optional" json:"attempts" yaml:"attempts"`
	// container property.
	//
	// Specify an array of string values to match this event if the actual value of container is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	Container *BatchJobStateChange_Container `field:"optional" json:"container" yaml:"container"`
	// createdAt property.
	//
	// Specify an array of string values to match this event if the actual value of createdAt is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	CreatedAt *[]*string `field:"optional" json:"createdAt" yaml:"createdAt"`
	// dependsOn property.
	//
	// Specify an array of string values to match this event if the actual value of dependsOn is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	DependsOn *[]*BatchJobStateChange_JobDependency `field:"optional" json:"dependsOn" yaml:"dependsOn"`
	// EventBridge event metadata.
	// Default: - -.
	//
	// Experimental.
	EventMetadata *awscdk.AWSEventMetadataProps `field:"optional" json:"eventMetadata" yaml:"eventMetadata"`
	// jobDefinition property.
	//
	// Specify an array of string values to match this event if the actual value of jobDefinition is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	JobDefinition *[]*string `field:"optional" json:"jobDefinition" yaml:"jobDefinition"`
	// jobId property.
	//
	// Specify an array of string values to match this event if the actual value of jobId is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	JobId *[]*string `field:"optional" json:"jobId" yaml:"jobId"`
	// jobName property.
	//
	// Specify an array of string values to match this event if the actual value of jobName is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	JobName *[]*string `field:"optional" json:"jobName" yaml:"jobName"`
	// jobQueue property.
	//
	// Specify an array of string values to match this event if the actual value of jobQueue is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	JobQueue *[]*string `field:"optional" json:"jobQueue" yaml:"jobQueue"`
	// parameters property.
	//
	// Specify an array of string values to match this event if the actual value of parameters is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	Parameters *[]*string `field:"optional" json:"parameters" yaml:"parameters"`
	// retryStrategy property.
	//
	// Specify an array of string values to match this event if the actual value of retryStrategy is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	RetryStrategy *BatchJobStateChange_RetryStrategy `field:"optional" json:"retryStrategy" yaml:"retryStrategy"`
	// startedAt property.
	//
	// Specify an array of string values to match this event if the actual value of startedAt is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	StartedAt *[]*string `field:"optional" json:"startedAt" yaml:"startedAt"`
	// status property.
	//
	// Specify an array of string values to match this event if the actual value of status is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	Status *[]*string `field:"optional" json:"status" yaml:"status"`
	// statusReason property.
	//
	// Specify an array of string values to match this event if the actual value of statusReason is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	StatusReason *[]*string `field:"optional" json:"statusReason" yaml:"statusReason"`
	// stoppedAt property.
	//
	// Specify an array of string values to match this event if the actual value of stoppedAt is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	StoppedAt *[]*string `field:"optional" json:"stoppedAt" yaml:"stoppedAt"`
}

