package previewawsec2events


// Type definition for NetworkInterfaceSet_1.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { events as ec2_events } from '@aws-cdk/mixins-preview/aws-ec2';
//   const networkInterfaceSet1: ec2_events.AWSAPICallViaCloudTrail.NetworkInterfaceSet1 = {
//     items: [{
//       attachment: {
//         attachmentId: ['attachmentId'],
//         attachTime: ['attachTime'],
//         deleteOnTermination: ['deleteOnTermination'],
//         deviceIndex: ['deviceIndex'],
//         status: ['status'],
//       },
//       groupSet: {
//         items: [{
//           groupId: ['groupId'],
//           groupName: ['groupName'],
//         }],
//       },
//       interfaceType: ['interfaceType'],
//       ipv6AddressesSet: ['ipv6AddressesSet'],
//       macAddress: ['macAddress'],
//       networkInterfaceId: ['networkInterfaceId'],
//       ownerId: ['ownerId'],
//       privateIpAddress: ['privateIpAddress'],
//       privateIpAddressesSet: {
//         item: [{
//           primary: ['primary'],
//           privateIpAddress: ['privateIpAddress'],
//         }],
//       },
//       sourceDestCheck: ['sourceDestCheck'],
//       status: ['status'],
//       subnetId: ['subnetId'],
//       tagSet: ['tagSet'],
//       vpcId: ['vpcId'],
//     }],
//   };
//
// Experimental.
type AWSAPICallViaCloudTrail_NetworkInterfaceSet1 struct {
	// items property.
	//
	// Specify an array of string values to match this event if the actual value of items is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	Items *[]*AWSAPICallViaCloudTrail_NetworkInterfaceSet1Item `field:"optional" json:"items" yaml:"items"`
}

