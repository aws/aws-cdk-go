package previewawsiotanalyticsevents


// Type definition for PipelineActivity.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { events as iotanalytics_events } from '@aws-cdk/mixins-preview/aws-iotanalytics';
//   const pipelineActivity: iotanalytics_events.AWSAPICallViaCloudTrail.PipelineActivity = {
//     math: {
//       attribute: ['attribute'],
//       math: ['math'],
//       name: ['name'],
//     },
//   };
//
// Experimental.
type AWSAPICallViaCloudTrail_PipelineActivity struct {
	// math property.
	//
	// Specify an array of string values to match this event if the actual value of math is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	Math *AWSAPICallViaCloudTrail_MathType `field:"optional" json:"math" yaml:"math"`
}

