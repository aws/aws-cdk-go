package previewawsiotanalyticsevents


// Type definition for RetentionPeriod_1.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { events as iotanalytics_events } from '@aws-cdk/mixins-preview/aws-iotanalytics';
//   const retentionPeriod1: iotanalytics_events.AWSAPICallViaCloudTrail.RetentionPeriod1 = {
//     numberOfDays: ['numberOfDays'],
//     unlimited: ['unlimited'],
//   };
//
// Experimental.
type AWSAPICallViaCloudTrail_RetentionPeriod1 struct {
	// numberOfDays property.
	//
	// Specify an array of string values to match this event if the actual value of numberOfDays is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	NumberOfDays *[]*string `field:"optional" json:"numberOfDays" yaml:"numberOfDays"`
	// unlimited property.
	//
	// Specify an array of string values to match this event if the actual value of unlimited is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	Unlimited *[]*string `field:"optional" json:"unlimited" yaml:"unlimited"`
}

