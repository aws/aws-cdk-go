package previewawssagemakerevents


// Type definition for TrainingJobDefinition.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { events as sagemaker_events } from '@aws-cdk/mixins-preview/aws-sagemaker';
//   const trainingJobDefinition: sagemaker_events.SageMakerHyperParameterTuningJobStateChange.TrainingJobDefinition = {
//     algorithmSpecification: {
//       metricDefinitions: [{
//         name: ['name'],
//         regex: ['regex'],
//       }],
//       trainingImage: ['trainingImage'],
//       trainingInputMode: ['trainingInputMode'],
//     },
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
//     outputDataConfig: {
//       kmsKeyId: ['kmsKeyId'],
//       s3OutputPath: ['s3OutputPath'],
//     },
//     resourceConfig: {
//       instanceCount: ['instanceCount'],
//       instanceType: ['instanceType'],
//       volumeKmsKeyId: ['volumeKmsKeyId'],
//       volumeSizeInGb: ['volumeSizeInGb'],
//     },
//     roleArn: ['roleArn'],
//     staticHyperParameters: {
//       key: ['key'],
//       value: ['value'],
//     },
//     stoppingCondition: {
//       maxRuntimeInSeconds: ['maxRuntimeInSeconds'],
//     },
//     vpcConfig: {
//       securityGroupIds: ['securityGroupIds'],
//       subnets: ['subnets'],
//     },
//   };
//
// Experimental.
type SageMakerHyperParameterTuningJobStateChange_TrainingJobDefinition struct {
	// AlgorithmSpecification property.
	//
	// Specify an array of string values to match this event if the actual value of AlgorithmSpecification is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	AlgorithmSpecification *SageMakerHyperParameterTuningJobStateChange_AlgorithmSpecification `field:"optional" json:"algorithmSpecification" yaml:"algorithmSpecification"`
	// InputDataConfig property.
	//
	// Specify an array of string values to match this event if the actual value of InputDataConfig is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	InputDataConfig *[]*SageMakerHyperParameterTuningJobStateChange_TrainingJobDefinitionItem `field:"optional" json:"inputDataConfig" yaml:"inputDataConfig"`
	// OutputDataConfig property.
	//
	// Specify an array of string values to match this event if the actual value of OutputDataConfig is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	OutputDataConfig *SageMakerHyperParameterTuningJobStateChange_OutputDataConfig `field:"optional" json:"outputDataConfig" yaml:"outputDataConfig"`
	// ResourceConfig property.
	//
	// Specify an array of string values to match this event if the actual value of ResourceConfig is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	ResourceConfig *SageMakerHyperParameterTuningJobStateChange_ResourceConfig `field:"optional" json:"resourceConfig" yaml:"resourceConfig"`
	// RoleArn property.
	//
	// Specify an array of string values to match this event if the actual value of RoleArn is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	RoleArn *[]*string `field:"optional" json:"roleArn" yaml:"roleArn"`
	// StaticHyperParameters property.
	//
	// Specify an array of string values to match this event if the actual value of StaticHyperParameters is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	StaticHyperParameters *SageMakerHyperParameterTuningJobStateChange_Tags `field:"optional" json:"staticHyperParameters" yaml:"staticHyperParameters"`
	// StoppingCondition property.
	//
	// Specify an array of string values to match this event if the actual value of StoppingCondition is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	StoppingCondition *SageMakerHyperParameterTuningJobStateChange_StoppingCondition `field:"optional" json:"stoppingCondition" yaml:"stoppingCondition"`
	// VpcConfig property.
	//
	// Specify an array of string values to match this event if the actual value of VpcConfig is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	VpcConfig *SageMakerHyperParameterTuningJobStateChange_VpcConfig `field:"optional" json:"vpcConfig" yaml:"vpcConfig"`
}

