package previewawsec2events


// Type definition for DeleteLaunchTemplateResponse.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { events as ec2_events } from '@aws-cdk/mixins-preview/aws-ec2';
//   const deleteLaunchTemplateResponse: ec2_events.AWSAPICallViaCloudTrail.DeleteLaunchTemplateResponse = {
//     launchTemplate: {
//       createdBy: ['createdBy'],
//       createTime: ['createTime'],
//       defaultVersionNumber: ['defaultVersionNumber'],
//       latestVersionNumber: ['latestVersionNumber'],
//       launchTemplateId: ['launchTemplateId'],
//       launchTemplateName: ['launchTemplateName'],
//     },
//     requestId: ['requestId'],
//     xmlns: ['xmlns'],
//   };
//
// Experimental.
type AWSAPICallViaCloudTrail_DeleteLaunchTemplateResponse struct {
	// launchTemplate property.
	//
	// Specify an array of string values to match this event if the actual value of launchTemplate is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	LaunchTemplate *AWSAPICallViaCloudTrail_LaunchTemplate1 `field:"optional" json:"launchTemplate" yaml:"launchTemplate"`
	// requestId property.
	//
	// Specify an array of string values to match this event if the actual value of requestId is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	RequestId *[]*string `field:"optional" json:"requestId" yaml:"requestId"`
	// xmlns property.
	//
	// Specify an array of string values to match this event if the actual value of xmlns is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	Xmlns *[]*string `field:"optional" json:"xmlns" yaml:"xmlns"`
}

