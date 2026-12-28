package previewawsiotanalyticsevents


// Type definition for Math.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { events as iotanalytics_events } from '@aws-cdk/mixins-preview/aws-iotanalytics';
//   const mathType: iotanalytics_events.AWSAPICallViaCloudTrail.MathType = {
//     attribute: ['attribute'],
//     math: ['math'],
//     name: ['name'],
//   };
//
// Experimental.
type AWSAPICallViaCloudTrail_MathType struct {
	// attribute property.
	//
	// Specify an array of string values to match this event if the actual value of attribute is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	Attribute *[]*string `field:"optional" json:"attribute" yaml:"attribute"`
	// math property.
	//
	// Specify an array of string values to match this event if the actual value of math is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	Math *[]*string `field:"optional" json:"math" yaml:"math"`
	// name property.
	//
	// Specify an array of string values to match this event if the actual value of name is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	Name *[]*string `field:"optional" json:"name" yaml:"name"`
}

