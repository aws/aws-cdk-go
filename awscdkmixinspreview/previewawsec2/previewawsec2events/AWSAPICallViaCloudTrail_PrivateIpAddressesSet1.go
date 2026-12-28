package previewawsec2events


// Type definition for PrivateIpAddressesSet_1.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { events as ec2_events } from '@aws-cdk/mixins-preview/aws-ec2';
//   const privateIpAddressesSet1: ec2_events.AWSAPICallViaCloudTrail.PrivateIpAddressesSet1 = {
//     item: [{
//       primary: ['primary'],
//       privateIpAddress: ['privateIpAddress'],
//     }],
//   };
//
// Experimental.
type AWSAPICallViaCloudTrail_PrivateIpAddressesSet1 struct {
	// item property.
	//
	// Specify an array of string values to match this event if the actual value of item is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	Item *[]*AWSAPICallViaCloudTrail_PrivateIpAddressesSet1Item `field:"optional" json:"item" yaml:"item"`
}

