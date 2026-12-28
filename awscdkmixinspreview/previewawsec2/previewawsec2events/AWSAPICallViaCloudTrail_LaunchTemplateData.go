package previewawsec2events


// Type definition for LaunchTemplateData.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { events as ec2_events } from '@aws-cdk/mixins-preview/aws-ec2';
//   const launchTemplateData: ec2_events.AWSAPICallViaCloudTrail.LaunchTemplateData = {
//     imageId: ['imageId'],
//     instanceMarketOptions: {
//       marketType: ['marketType'],
//       spotOptions: {
//         maxPrice: ['maxPrice'],
//         spotInstanceType: ['spotInstanceType'],
//       },
//     },
//     instanceType: ['instanceType'],
//     networkInterface: {
//       deviceIndex: ['deviceIndex'],
//       securityGroupId: {
//         content: ['content'],
//         tag: ['tag'],
//       },
//       subnetId: ['subnetId'],
//       tag: ['tag'],
//     },
//     userData: ['userData'],
//   };
//
// Experimental.
type AWSAPICallViaCloudTrail_LaunchTemplateData struct {
	// ImageId property.
	//
	// Specify an array of string values to match this event if the actual value of ImageId is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	ImageId *[]*string `field:"optional" json:"imageId" yaml:"imageId"`
	// InstanceMarketOptions property.
	//
	// Specify an array of string values to match this event if the actual value of InstanceMarketOptions is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	InstanceMarketOptions *AWSAPICallViaCloudTrail_InstanceMarketOptions1 `field:"optional" json:"instanceMarketOptions" yaml:"instanceMarketOptions"`
	// InstanceType property.
	//
	// Specify an array of string values to match this event if the actual value of InstanceType is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	InstanceType *[]*string `field:"optional" json:"instanceType" yaml:"instanceType"`
	// NetworkInterface property.
	//
	// Specify an array of string values to match this event if the actual value of NetworkInterface is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	NetworkInterface *AWSAPICallViaCloudTrail_NetworkInterface1 `field:"optional" json:"networkInterface" yaml:"networkInterface"`
	// UserData property.
	//
	// Specify an array of string values to match this event if the actual value of UserData is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	UserData *[]*string `field:"optional" json:"userData" yaml:"userData"`
}

