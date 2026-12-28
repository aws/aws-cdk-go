package previewawscodecommitevents


// Type definition for RequestParametersItem.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { events as codecommit_events } from '@aws-cdk/mixins-preview/aws-codecommit';
//   const requestParametersItem: codecommit_events.AWSAPICallViaCloudTrail.RequestParametersItem = {
//     filePath: ['filePath'],
//   };
//
// Experimental.
type AWSAPICallViaCloudTrail_RequestParametersItem struct {
	// filePath property.
	//
	// Specify an array of string values to match this event if the actual value of filePath is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	FilePath *[]*string `field:"optional" json:"filePath" yaml:"filePath"`
}

