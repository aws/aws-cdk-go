package previewawssagemakerevents


// Type definition for S3DataSource.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { events as sagemaker_events } from '@aws-cdk/mixins-preview/aws-sagemaker';
//   const s3DataSource: sagemaker_events.SageMakerHyperParameterTuningJobStateChange.S3DataSource = {
//     s3DataDistributionType: ['s3DataDistributionType'],
//     s3DataType: ['s3DataType'],
//     s3Uri: ['s3Uri'],
//   };
//
// Experimental.
type SageMakerHyperParameterTuningJobStateChange_S3DataSource struct {
	// S3DataDistributionType property.
	//
	// Specify an array of string values to match this event if the actual value of S3DataDistributionType is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	S3DataDistributionType *[]*string `field:"optional" json:"s3DataDistributionType" yaml:"s3DataDistributionType"`
	// S3DataType property.
	//
	// Specify an array of string values to match this event if the actual value of S3DataType is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	S3DataType *[]*string `field:"optional" json:"s3DataType" yaml:"s3DataType"`
	// S3Uri property.
	//
	// Specify an array of string values to match this event if the actual value of S3Uri is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	S3Uri *[]*string `field:"optional" json:"s3Uri" yaml:"s3Uri"`
}

