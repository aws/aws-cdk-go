package previewawscodebuildevents


// Type definition for RequestParameters.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { events as codebuild_events } from '@aws-cdk/mixins-preview/aws-codebuild';
//   const requestParameters: codebuild_events.AWSAPICallViaCloudTrail.RequestParameters = {
//     awsActId: ['awsActId'],
//     invokedBy: ['invokedBy'],
//     payerId: ['payerId'],
//     userArn: ['userArn'],
//   };
//
// Experimental.
type AWSAPICallViaCloudTrail_RequestParameters struct {
	// awsActId property.
	//
	// Specify an array of string values to match this event if the actual value of awsActId is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	AwsActId *[]*string `field:"optional" json:"awsActId" yaml:"awsActId"`
	// invokedBy property.
	//
	// Specify an array of string values to match this event if the actual value of invokedBy is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	InvokedBy *[]*string `field:"optional" json:"invokedBy" yaml:"invokedBy"`
	// payerId property.
	//
	// Specify an array of string values to match this event if the actual value of payerId is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	PayerId *[]*string `field:"optional" json:"payerId" yaml:"payerId"`
	// userArn property.
	//
	// Specify an array of string values to match this event if the actual value of userArn is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	UserArn *[]*string `field:"optional" json:"userArn" yaml:"userArn"`
}

