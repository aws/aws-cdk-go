package previewawssagemakerevents


// Type definition for TransformInput.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { events as sagemaker_events } from '@aws-cdk/mixins-preview/aws-sagemaker';
//   const transformInput: sagemaker_events.AWSAPICallViaCloudTrail.TransformInput = {
//     compressionType: ['compressionType'],
//     contentType: ['contentType'],
//     dataSource: {
//       s3DataSource: {
//         s3DataType: ['s3DataType'],
//         s3Uri: ['s3Uri'],
//       },
//     },
//   };
//
// Experimental.
type AWSAPICallViaCloudTrail_TransformInput struct {
	// compressionType property.
	//
	// Specify an array of string values to match this event if the actual value of compressionType is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	CompressionType *[]*string `field:"optional" json:"compressionType" yaml:"compressionType"`
	// contentType property.
	//
	// Specify an array of string values to match this event if the actual value of contentType is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	ContentType *[]*string `field:"optional" json:"contentType" yaml:"contentType"`
	// dataSource property.
	//
	// Specify an array of string values to match this event if the actual value of dataSource is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	DataSource *AWSAPICallViaCloudTrail_DataSource `field:"optional" json:"dataSource" yaml:"dataSource"`
}

