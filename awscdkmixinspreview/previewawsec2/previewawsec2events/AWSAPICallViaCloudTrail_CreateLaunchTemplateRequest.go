package previewawsec2events


// Type definition for CreateLaunchTemplateRequest.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { events as ec2_events } from '@aws-cdk/mixins-preview/aws-ec2';
//   const createLaunchTemplateRequest: ec2_events.AWSAPICallViaCloudTrail.CreateLaunchTemplateRequest = {
//     launchTemplateData: {
//       imageId: ['imageId'],
//       instanceMarketOptions: {
//         marketType: ['marketType'],
//         spotOptions: {
//           maxPrice: ['maxPrice'],
//           spotInstanceType: ['spotInstanceType'],
//         },
//       },
//       instanceType: ['instanceType'],
//       networkInterface: {
//         deviceIndex: ['deviceIndex'],
//         securityGroupId: {
//           content: ['content'],
//           tag: ['tag'],
//         },
//         subnetId: ['subnetId'],
//         tag: ['tag'],
//       },
//       userData: ['userData'],
//     },
//     launchTemplateName: ['launchTemplateName'],
//   };
//
// Experimental.
type AWSAPICallViaCloudTrail_CreateLaunchTemplateRequest struct {
	// LaunchTemplateData property.
	//
	// Specify an array of string values to match this event if the actual value of LaunchTemplateData is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	LaunchTemplateData *AWSAPICallViaCloudTrail_LaunchTemplateData `field:"optional" json:"launchTemplateData" yaml:"launchTemplateData"`
	// LaunchTemplateName property.
	//
	// Specify an array of string values to match this event if the actual value of LaunchTemplateName is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	LaunchTemplateName *[]*string `field:"optional" json:"launchTemplateName" yaml:"launchTemplateName"`
}

