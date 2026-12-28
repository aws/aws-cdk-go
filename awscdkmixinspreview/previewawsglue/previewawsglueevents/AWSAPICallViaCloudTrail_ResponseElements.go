package previewawsglueevents


// Type definition for ResponseElements.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { events as glue_events } from '@aws-cdk/mixins-preview/aws-glue';
//   const responseElements: glue_events.AWSAPICallViaCloudTrail.ResponseElements = {
//     jobRunId: ['jobRunId'],
//   };
//
// Experimental.
type AWSAPICallViaCloudTrail_ResponseElements struct {
	// jobRunId property.
	//
	// Specify an array of string values to match this event if the actual value of jobRunId is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	JobRunId *[]*string `field:"optional" json:"jobRunId" yaml:"jobRunId"`
}

