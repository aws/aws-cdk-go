package previewawsbatchevents


// Type definition for JobDependency.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { events as batch_events } from '@aws-cdk/mixins-preview/aws-batch';
//   const jobDependency: batch_events.BatchJobStateChange.JobDependency = {
//     jobId: ['jobId'],
//     type: ['type'],
//   };
//
// Experimental.
type BatchJobStateChange_JobDependency struct {
	// jobId property.
	//
	// Specify an array of string values to match this event if the actual value of jobId is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	JobId *[]*string `field:"optional" json:"jobId" yaml:"jobId"`
	// type property.
	//
	// Specify an array of string values to match this event if the actual value of type is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	Type *[]*string `field:"optional" json:"type" yaml:"type"`
}

