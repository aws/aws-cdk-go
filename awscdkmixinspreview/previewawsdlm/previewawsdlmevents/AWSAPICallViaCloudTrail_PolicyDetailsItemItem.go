package previewawsdlmevents


// Type definition for PolicyDetailsItemItem.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { events as dlm_events } from '@aws-cdk/mixins-preview/aws-dlm';
//   const policyDetailsItemItem: dlm_events.AWSAPICallViaCloudTrail.PolicyDetailsItemItem = {
//     key: ['key'],
//     value: ['value'],
//   };
//
// Experimental.
type AWSAPICallViaCloudTrail_PolicyDetailsItemItem struct {
	// Key property.
	//
	// Specify an array of string values to match this event if the actual value of Key is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	Key *[]*string `field:"optional" json:"key" yaml:"key"`
	// Value property.
	//
	// Specify an array of string values to match this event if the actual value of Value is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	Value *[]*string `field:"optional" json:"value" yaml:"value"`
}

