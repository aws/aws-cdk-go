package previewawscodebuildevents


// Type definition for Artifacts.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { events as codebuild_events } from '@aws-cdk/mixins-preview/aws-codebuild';
//   const artifacts: codebuild_events.AWSAPICallViaCloudTrail.Artifacts = {
//     encryptionDisabled: ['encryptionDisabled'],
//     location: ['location'],
//   };
//
// Experimental.
type AWSAPICallViaCloudTrail_Artifacts struct {
	// encryptionDisabled property.
	//
	// Specify an array of string values to match this event if the actual value of encryptionDisabled is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	EncryptionDisabled *[]*string `field:"optional" json:"encryptionDisabled" yaml:"encryptionDisabled"`
	// location property.
	//
	// Specify an array of string values to match this event if the actual value of location is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	Location *[]*string `field:"optional" json:"location" yaml:"location"`
}

