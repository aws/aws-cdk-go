package previewawsecsevents


// Type definition for NetworkInterfaceDetails.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { events as ecs_events } from '@aws-cdk/mixins-preview/aws-ecs';
//   const networkInterfaceDetails: ecs_events.ECSTaskStateChange.NetworkInterfaceDetails = {
//     attachmentId: ['attachmentId'],
//     ipv6Address: ['ipv6Address'],
//     privateIpv4Address: ['privateIpv4Address'],
//   };
//
// Experimental.
type ECSTaskStateChange_NetworkInterfaceDetails struct {
	// attachmentId property.
	//
	// Specify an array of string values to match this event if the actual value of attachmentId is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	AttachmentId *[]*string `field:"optional" json:"attachmentId" yaml:"attachmentId"`
	// ipv6Address property.
	//
	// Specify an array of string values to match this event if the actual value of ipv6Address is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	Ipv6Address *[]*string `field:"optional" json:"ipv6Address" yaml:"ipv6Address"`
	// privateIpv4Address property.
	//
	// Specify an array of string values to match this event if the actual value of privateIpv4Address is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	PrivateIpv4Address *[]*string `field:"optional" json:"privateIpv4Address" yaml:"privateIpv4Address"`
}

