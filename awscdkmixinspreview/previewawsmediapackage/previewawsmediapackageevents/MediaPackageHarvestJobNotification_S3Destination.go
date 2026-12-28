package previewawsmediapackageevents


// Type definition for S3_destination.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { events as mediapackage_events } from '@aws-cdk/mixins-preview/aws-mediapackage';
//   const s3Destination: mediapackage_events.MediaPackageHarvestJobNotification.S3Destination = {
//     bucketName: ['bucketName'],
//     manifestKey: ['manifestKey'],
//     roleArn: ['roleArn'],
//   };
//
// Experimental.
type MediaPackageHarvestJobNotification_S3Destination struct {
	// bucket_name property.
	//
	// Specify an array of string values to match this event if the actual value of bucket_name is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	BucketName *[]*string `field:"optional" json:"bucketName" yaml:"bucketName"`
	// manifest_key property.
	//
	// Specify an array of string values to match this event if the actual value of manifest_key is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	ManifestKey *[]*string `field:"optional" json:"manifestKey" yaml:"manifestKey"`
	// role_arn property.
	//
	// Specify an array of string values to match this event if the actual value of role_arn is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	RoleArn *[]*string `field:"optional" json:"roleArn" yaml:"roleArn"`
}

