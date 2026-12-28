package previewawsec2events


// Type definition for LaunchTemplateConfigs.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { events as ec2_events } from '@aws-cdk/mixins-preview/aws-ec2';
//
//   declare const overrides: any;
//   const launchTemplateConfigs: ec2_events.AWSAPICallViaCloudTrail.LaunchTemplateConfigs = {
//     launchTemplateSpecification: {
//       launchTemplateId: ['launchTemplateId'],
//       version: ['version'],
//     },
//     overrides: [overrides],
//     tag: ['tag'],
//   };
//
// Experimental.
type AWSAPICallViaCloudTrail_LaunchTemplateConfigs struct {
	// LaunchTemplateSpecification property.
	//
	// Specify an array of string values to match this event if the actual value of LaunchTemplateSpecification is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	LaunchTemplateSpecification *AWSAPICallViaCloudTrail_LaunchTemplateSpecification `field:"optional" json:"launchTemplateSpecification" yaml:"launchTemplateSpecification"`
	// Overrides property.
	//
	// Specify an array of string values to match this event if the actual value of Overrides is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	Overrides *[]interface{} `field:"optional" json:"overrides" yaml:"overrides"`
	// tag property.
	//
	// Specify an array of string values to match this event if the actual value of tag is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	Tag *[]*string `field:"optional" json:"tag" yaml:"tag"`
}

