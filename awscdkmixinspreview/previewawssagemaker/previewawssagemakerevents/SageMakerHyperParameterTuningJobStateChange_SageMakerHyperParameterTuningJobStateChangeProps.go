package previewawssagemakerevents

import (
	"github.com/aws/aws-cdk-go/awscdk/v2"
)

// Props type for aws.sagemaker@SageMakerHyperParameterTuningJobStateChange event.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { events as sagemaker_events } from '@aws-cdk/mixins-preview/aws-sagemaker';
//   const sageMakerHyperParameterTuningJobStateChangeProps: sagemaker_events.SageMakerHyperParameterTuningJobStateChange.SageMakerHyperParameterTuningJobStateChangeProps = {
//     creationTime: ['creationTime'],
//     eventMetadata: {
//       region: ['region'],
//       resources: ['resources'],
//       version: ['version'],
//     },
//     hyperParameterTuningJobArn: ['hyperParameterTuningJobArn'],
//     hyperParameterTuningJobName: ['hyperParameterTuningJobName'],
//     hyperParameterTuningJobStatus: ['hyperParameterTuningJobStatus'],
//     lastModifiedTime: ['lastModifiedTime'],
//     objectiveStatusCounters: {
//       failed: ['failed'],
//       pending: ['pending'],
//       succeeded: ['succeeded'],
//     },
//     tags: [{
//       key: ['key'],
//       value: ['value'],
//     }],
//     trainingJobDefinition: {
//       algorithmSpecification: {
//         metricDefinitions: [{
//           name: ['name'],
//           regex: ['regex'],
//         }],
//         trainingImage: ['trainingImage'],
//         trainingInputMode: ['trainingInputMode'],
//       },
//       inputDataConfig: [{
//         channelName: ['channelName'],
//         compressionType: ['compressionType'],
//         contentType: ['contentType'],
//         dataSource: {
//           s3DataSource: {
//             s3DataDistributionType: ['s3DataDistributionType'],
//             s3DataType: ['s3DataType'],
//             s3Uri: ['s3Uri'],
//           },
//         },
//         recordWrapperType: ['recordWrapperType'],
//       }],
//       outputDataConfig: {
//         kmsKeyId: ['kmsKeyId'],
//         s3OutputPath: ['s3OutputPath'],
//       },
//       resourceConfig: {
//         instanceCount: ['instanceCount'],
//         instanceType: ['instanceType'],
//         volumeKmsKeyId: ['volumeKmsKeyId'],
//         volumeSizeInGb: ['volumeSizeInGb'],
//       },
//       roleArn: ['roleArn'],
//       staticHyperParameters: {
//         key: ['key'],
//         value: ['value'],
//       },
//       stoppingCondition: {
//         maxRuntimeInSeconds: ['maxRuntimeInSeconds'],
//       },
//       vpcConfig: {
//         securityGroupIds: ['securityGroupIds'],
//         subnets: ['subnets'],
//       },
//     },
//     trainingJobStatusCounters: {
//       completed: ['completed'],
//       inProgress: ['inProgress'],
//       nonRetryableError: ['nonRetryableError'],
//       retryableError: ['retryableError'],
//       stopped: ['stopped'],
//     },
//   };
//
// Experimental.
type SageMakerHyperParameterTuningJobStateChange_SageMakerHyperParameterTuningJobStateChangeProps struct {
	// CreationTime property.
	//
	// Specify an array of string values to match this event if the actual value of CreationTime is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	CreationTime *[]*string `field:"optional" json:"creationTime" yaml:"creationTime"`
	// EventBridge event metadata.
	// Default: - -.
	//
	// Experimental.
	EventMetadata *awscdk.AWSEventMetadataProps `field:"optional" json:"eventMetadata" yaml:"eventMetadata"`
	// HyperParameterTuningJobArn property.
	//
	// Specify an array of string values to match this event if the actual value of HyperParameterTuningJobArn is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	HyperParameterTuningJobArn *[]*string `field:"optional" json:"hyperParameterTuningJobArn" yaml:"hyperParameterTuningJobArn"`
	// HyperParameterTuningJobName property.
	//
	// Specify an array of string values to match this event if the actual value of HyperParameterTuningJobName is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	HyperParameterTuningJobName *[]*string `field:"optional" json:"hyperParameterTuningJobName" yaml:"hyperParameterTuningJobName"`
	// HyperParameterTuningJobStatus property.
	//
	// Specify an array of string values to match this event if the actual value of HyperParameterTuningJobStatus is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	HyperParameterTuningJobStatus *[]*string `field:"optional" json:"hyperParameterTuningJobStatus" yaml:"hyperParameterTuningJobStatus"`
	// LastModifiedTime property.
	//
	// Specify an array of string values to match this event if the actual value of LastModifiedTime is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	LastModifiedTime *[]*string `field:"optional" json:"lastModifiedTime" yaml:"lastModifiedTime"`
	// ObjectiveStatusCounters property.
	//
	// Specify an array of string values to match this event if the actual value of ObjectiveStatusCounters is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	ObjectiveStatusCounters *SageMakerHyperParameterTuningJobStateChange_ObjectiveStatusCounters `field:"optional" json:"objectiveStatusCounters" yaml:"objectiveStatusCounters"`
	// Tags property.
	//
	// Specify an array of string values to match this event if the actual value of Tags is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	Tags *[]*SageMakerHyperParameterTuningJobStateChange_Tags `field:"optional" json:"tags" yaml:"tags"`
	// TrainingJobDefinition property.
	//
	// Specify an array of string values to match this event if the actual value of TrainingJobDefinition is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	TrainingJobDefinition *SageMakerHyperParameterTuningJobStateChange_TrainingJobDefinition `field:"optional" json:"trainingJobDefinition" yaml:"trainingJobDefinition"`
	// TrainingJobStatusCounters property.
	//
	// Specify an array of string values to match this event if the actual value of TrainingJobStatusCounters is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	TrainingJobStatusCounters *SageMakerHyperParameterTuningJobStateChange_TrainingJobStatusCounters `field:"optional" json:"trainingJobStatusCounters" yaml:"trainingJobStatusCounters"`
}

