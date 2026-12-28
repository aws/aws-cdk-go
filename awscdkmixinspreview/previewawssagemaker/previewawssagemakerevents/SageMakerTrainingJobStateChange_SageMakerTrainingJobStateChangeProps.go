package previewawssagemakerevents

import (
	"github.com/aws/aws-cdk-go/awscdk/v2"
)

// Props type for aws.sagemaker@SageMakerTrainingJobStateChange event.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { events as sagemaker_events } from '@aws-cdk/mixins-preview/aws-sagemaker';
//   const sageMakerTrainingJobStateChangeProps: sagemaker_events.SageMakerTrainingJobStateChange.SageMakerTrainingJobStateChangeProps = {
//     algorithmSpecification: {
//       trainingImage: ['trainingImage'],
//       trainingInputMode: ['trainingInputMode'],
//     },
//     creationTime: ['creationTime'],
//     eventMetadata: {
//       region: ['region'],
//       resources: ['resources'],
//       version: ['version'],
//     },
//     hyperParameters: ['hyperParameters'],
//     inputDataConfig: [{
//       channelName: ['channelName'],
//       compressionType: ['compressionType'],
//       contentType: ['contentType'],
//       dataSource: {
//         s3DataSource: {
//           s3DataDistributionType: ['s3DataDistributionType'],
//           s3DataType: ['s3DataType'],
//           s3Uri: ['s3Uri'],
//         },
//       },
//       recordWrapperType: ['recordWrapperType'],
//     }],
//     lastModifiedTime: ['lastModifiedTime'],
//     modelArtifacts: {
//       s3ModelArtifacts: ['s3ModelArtifacts'],
//     },
//     outputDataConfig: {
//       s3OutputPath: ['s3OutputPath'],
//     },
//     resourceConfig: {
//       instanceCount: ['instanceCount'],
//       instanceType: ['instanceType'],
//       volumeSizeInGb: ['volumeSizeInGb'],
//     },
//     roleArn: ['roleArn'],
//     secondaryStatus: ['secondaryStatus'],
//     secondaryStatusTransitions: [{
//       startTime: ['startTime'],
//       status: ['status'],
//       statusMessage: ['statusMessage'],
//     }],
//     stoppingCondition: {
//       maxRuntimeInSeconds: ['maxRuntimeInSeconds'],
//     },
//     tags: [{
//       key: ['key'],
//       value: ['value'],
//     }],
//     trainingEndTime: ['trainingEndTime'],
//     trainingJobArn: ['trainingJobArn'],
//     trainingJobName: ['trainingJobName'],
//     trainingJobStatus: ['trainingJobStatus'],
//     trainingStartTime: ['trainingStartTime'],
//   };
//
// Experimental.
type SageMakerTrainingJobStateChange_SageMakerTrainingJobStateChangeProps struct {
	// AlgorithmSpecification property.
	//
	// Specify an array of string values to match this event if the actual value of AlgorithmSpecification is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	AlgorithmSpecification *SageMakerTrainingJobStateChange_AlgorithmSpecification `field:"optional" json:"algorithmSpecification" yaml:"algorithmSpecification"`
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
	// HyperParameters property.
	//
	// Specify an array of string values to match this event if the actual value of HyperParameters is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	HyperParameters *[]*string `field:"optional" json:"hyperParameters" yaml:"hyperParameters"`
	// InputDataConfig property.
	//
	// Specify an array of string values to match this event if the actual value of InputDataConfig is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	InputDataConfig *[]*SageMakerTrainingJobStateChange_SageMakerTrainingJobStateChangeItem `field:"optional" json:"inputDataConfig" yaml:"inputDataConfig"`
	// LastModifiedTime property.
	//
	// Specify an array of string values to match this event if the actual value of LastModifiedTime is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	LastModifiedTime *[]*string `field:"optional" json:"lastModifiedTime" yaml:"lastModifiedTime"`
	// ModelArtifacts property.
	//
	// Specify an array of string values to match this event if the actual value of ModelArtifacts is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	ModelArtifacts *SageMakerTrainingJobStateChange_ModelArtifacts `field:"optional" json:"modelArtifacts" yaml:"modelArtifacts"`
	// OutputDataConfig property.
	//
	// Specify an array of string values to match this event if the actual value of OutputDataConfig is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	OutputDataConfig *SageMakerTrainingJobStateChange_OutputDataConfig `field:"optional" json:"outputDataConfig" yaml:"outputDataConfig"`
	// ResourceConfig property.
	//
	// Specify an array of string values to match this event if the actual value of ResourceConfig is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	ResourceConfig *SageMakerTrainingJobStateChange_ResourceConfig `field:"optional" json:"resourceConfig" yaml:"resourceConfig"`
	// RoleArn property.
	//
	// Specify an array of string values to match this event if the actual value of RoleArn is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	RoleArn *[]*string `field:"optional" json:"roleArn" yaml:"roleArn"`
	// SecondaryStatus property.
	//
	// Specify an array of string values to match this event if the actual value of SecondaryStatus is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	SecondaryStatus *[]*string `field:"optional" json:"secondaryStatus" yaml:"secondaryStatus"`
	// SecondaryStatusTransitions property.
	//
	// Specify an array of string values to match this event if the actual value of SecondaryStatusTransitions is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	SecondaryStatusTransitions *[]*SageMakerTrainingJobStateChange_SageMakerTrainingJobStateChangeItem1 `field:"optional" json:"secondaryStatusTransitions" yaml:"secondaryStatusTransitions"`
	// StoppingCondition property.
	//
	// Specify an array of string values to match this event if the actual value of StoppingCondition is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	StoppingCondition *SageMakerTrainingJobStateChange_StoppingCondition `field:"optional" json:"stoppingCondition" yaml:"stoppingCondition"`
	// Tags property.
	//
	// Specify an array of string values to match this event if the actual value of Tags is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	Tags *[]*SageMakerTrainingJobStateChange_Tags `field:"optional" json:"tags" yaml:"tags"`
	// TrainingEndTime property.
	//
	// Specify an array of string values to match this event if the actual value of TrainingEndTime is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	TrainingEndTime *[]*string `field:"optional" json:"trainingEndTime" yaml:"trainingEndTime"`
	// TrainingJobArn property.
	//
	// Specify an array of string values to match this event if the actual value of TrainingJobArn is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	TrainingJobArn *[]*string `field:"optional" json:"trainingJobArn" yaml:"trainingJobArn"`
	// TrainingJobName property.
	//
	// Specify an array of string values to match this event if the actual value of TrainingJobName is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	TrainingJobName *[]*string `field:"optional" json:"trainingJobName" yaml:"trainingJobName"`
	// TrainingJobStatus property.
	//
	// Specify an array of string values to match this event if the actual value of TrainingJobStatus is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	TrainingJobStatus *[]*string `field:"optional" json:"trainingJobStatus" yaml:"trainingJobStatus"`
	// TrainingStartTime property.
	//
	// Specify an array of string values to match this event if the actual value of TrainingStartTime is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	TrainingStartTime *[]*string `field:"optional" json:"trainingStartTime" yaml:"trainingStartTime"`
}

