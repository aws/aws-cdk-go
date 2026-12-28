package previewawscodebuildevents


// Type definition for Network-interface.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { events as codebuild_events } from '@aws-cdk/mixins-preview/aws-codebuild';
//   const networkInterface: codebuild_events.CodeBuildBuildPhaseChange.NetworkInterface = {
//     eniId: ['eniId'],
//     subnetId: ['subnetId'],
//   };
//
// Experimental.
type CodeBuildBuildPhaseChange_NetworkInterface struct {
	// eni-id property.
	//
	// Specify an array of string values to match this event if the actual value of eni-id is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	EniId *[]*string `field:"optional" json:"eniId" yaml:"eniId"`
	// subnet-id property.
	//
	// Specify an array of string values to match this event if the actual value of subnet-id is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	SubnetId *[]*string `field:"optional" json:"subnetId" yaml:"subnetId"`
}

