package previewawsbatchevents


// Type definition for Volumes.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { events as batch_events } from '@aws-cdk/mixins-preview/aws-batch';
//   const volumes: batch_events.BatchJobStateChange.Volumes = {
//     host: {
//       sourcePath: ['sourcePath'],
//     },
//     name: ['name'],
//   };
//
// Experimental.
type BatchJobStateChange_Volumes struct {
	// host property.
	//
	// Specify an array of string values to match this event if the actual value of host is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	Host *BatchJobStateChange_Host `field:"optional" json:"host" yaml:"host"`
	// name property.
	//
	// Specify an array of string values to match this event if the actual value of name is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	Name *[]*string `field:"optional" json:"name" yaml:"name"`
}

