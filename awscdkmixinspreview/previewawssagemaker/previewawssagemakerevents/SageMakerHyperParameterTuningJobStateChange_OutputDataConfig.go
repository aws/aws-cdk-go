package previewawssagemakerevents


// Type definition for OutputDataConfig.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { events as sagemaker_events } from '@aws-cdk/mixins-preview/aws-sagemaker';
//   const outputDataConfig: sagemaker_events.SageMakerHyperParameterTuningJobStateChange.OutputDataConfig = {
//     kmsKeyId: ['kmsKeyId'],
//     s3OutputPath: ['s3OutputPath'],
//   };
//
// Experimental.
type SageMakerHyperParameterTuningJobStateChange_OutputDataConfig struct {
	// KmsKeyId property.
	//
	// Specify an array of string values to match this event if the actual value of KmsKeyId is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	KmsKeyId *[]*string `field:"optional" json:"kmsKeyId" yaml:"kmsKeyId"`
	// S3OutputPath property.
	//
	// Specify an array of string values to match this event if the actual value of S3OutputPath is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	S3OutputPath *[]*string `field:"optional" json:"s3OutputPath" yaml:"s3OutputPath"`
}

