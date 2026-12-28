package previewawsb2bievents


// Type definition for Output-file-s3-attributes.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { events as b2bi_events } from '@aws-cdk/mixins-preview/aws-b2bi';
//   const outputFileS3Attributes: b2bi_events.TransformationCompleted.OutputFileS3Attributes = {
//     bucket: ['bucket'],
//     objectKey: ['objectKey'],
//     objectSizeBytes: ['objectSizeBytes'],
//   };
//
// Experimental.
type TransformationCompleted_OutputFileS3Attributes struct {
	// bucket property.
	//
	// Specify an array of string values to match this event if the actual value of bucket is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	Bucket *[]*string `field:"optional" json:"bucket" yaml:"bucket"`
	// object-key property.
	//
	// Specify an array of string values to match this event if the actual value of object-key is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	ObjectKey *[]*string `field:"optional" json:"objectKey" yaml:"objectKey"`
	// object-size-bytes property.
	//
	// Specify an array of string values to match this event if the actual value of object-size-bytes is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	ObjectSizeBytes *[]*string `field:"optional" json:"objectSizeBytes" yaml:"objectSizeBytes"`
}

