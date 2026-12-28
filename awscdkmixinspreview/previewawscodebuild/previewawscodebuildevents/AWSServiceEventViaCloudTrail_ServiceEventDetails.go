package previewawscodebuildevents


// Type definition for ServiceEventDetails.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { events as codebuild_events } from '@aws-cdk/mixins-preview/aws-codebuild';
//   const serviceEventDetails: codebuild_events.AWSServiceEventViaCloudTrail.ServiceEventDetails = {
//     response: ['response'],
//   };
//
// Experimental.
type AWSServiceEventViaCloudTrail_ServiceEventDetails struct {
	// response property.
	//
	// Specify an array of string values to match this event if the actual value of response is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	Response *[]*string `field:"optional" json:"response" yaml:"response"`
}

