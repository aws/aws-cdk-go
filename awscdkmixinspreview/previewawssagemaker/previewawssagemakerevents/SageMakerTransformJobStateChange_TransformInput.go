package previewawssagemakerevents


// Type definition for TransformInput.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { events as sagemaker_events } from '@aws-cdk/mixins-preview/aws-sagemaker';
//   const transformInput: sagemaker_events.SageMakerTransformJobStateChange.TransformInput = {
//     compressionType: ['compressionType'],
//     contentType: ['contentType'],
//     dataSource: {
//       s3DataSource: {
//         s3DataType: ['s3DataType'],
//         s3Uri: ['s3Uri'],
//       },
//     },
//     splitType: ['splitType'],
//   };
//
// Experimental.
type SageMakerTransformJobStateChange_TransformInput struct {
	// CompressionType property.
	//
	// Specify an array of string values to match this event if the actual value of CompressionType is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	CompressionType *[]*string `field:"optional" json:"compressionType" yaml:"compressionType"`
	// ContentType property.
	//
	// Specify an array of string values to match this event if the actual value of ContentType is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	ContentType *[]*string `field:"optional" json:"contentType" yaml:"contentType"`
	// DataSource property.
	//
	// Specify an array of string values to match this event if the actual value of DataSource is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	DataSource *SageMakerTransformJobStateChange_DataSource `field:"optional" json:"dataSource" yaml:"dataSource"`
	// SplitType property.
	//
	// Specify an array of string values to match this event if the actual value of SplitType is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	SplitType *[]*string `field:"optional" json:"splitType" yaml:"splitType"`
}

