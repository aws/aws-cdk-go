package previewawsec2events


// Type definition for LaunchTemplateSpecification.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { events as ec2_events } from '@aws-cdk/mixins-preview/aws-ec2';
//   const launchTemplateSpecification: ec2_events.AWSAPICallViaCloudTrail.LaunchTemplateSpecification = {
//     launchTemplateId: ['launchTemplateId'],
//     version: ['version'],
//   };
//
// Experimental.
type AWSAPICallViaCloudTrail_LaunchTemplateSpecification struct {
	// LaunchTemplateId property.
	//
	// Specify an array of string values to match this event if the actual value of LaunchTemplateId is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	LaunchTemplateId *[]*string `field:"optional" json:"launchTemplateId" yaml:"launchTemplateId"`
	// Version property.
	//
	// Specify an array of string values to match this event if the actual value of Version is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	Version *[]*string `field:"optional" json:"version" yaml:"version"`
}

