package previewawsecrevents


// Type definition for AWSAPICallViaCloudTrailItem.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { events as ecr_events } from '@aws-cdk/mixins-preview/aws-ecr';
//   const awsapiCallViaCloudTrailItem: ecr_events.AWSAPICallViaCloudTrail.AwsapiCallViaCloudTrailItem = {
//     accountId: ['accountId'],
//     arn: ['arn'],
//   };
//
// Experimental.
type AWSAPICallViaCloudTrail_AwsapiCallViaCloudTrailItem struct {
	// accountId property.
	//
	// Specify an array of string values to match this event if the actual value of accountId is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	AccountId *[]*string `field:"optional" json:"accountId" yaml:"accountId"`
	// ARN property.
	//
	// Specify an array of string values to match this event if the actual value of ARN is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	Arn *[]*string `field:"optional" json:"arn" yaml:"arn"`
}

