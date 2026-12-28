package previewawsiotanalyticsevents


// Type definition for LoggingOptions.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { events as iotanalytics_events } from '@aws-cdk/mixins-preview/aws-iotanalytics';
//   const loggingOptions: iotanalytics_events.AWSAPICallViaCloudTrail.LoggingOptions = {
//     enabled: ['enabled'],
//   };
//
// Experimental.
type AWSAPICallViaCloudTrail_LoggingOptions struct {
	// enabled property.
	//
	// Specify an array of string values to match this event if the actual value of enabled is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	Enabled *[]*string `field:"optional" json:"enabled" yaml:"enabled"`
}

