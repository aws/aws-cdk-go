package previewawsec2events


// Type definition for InstancesSet.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { events as ec2_events } from '@aws-cdk/mixins-preview/aws-ec2';
//   const instancesSet: ec2_events.AWSAPICallViaCloudTrail.InstancesSet = {
//     items: [{
//       amiLaunchIndex: ['amiLaunchIndex'],
//       architecture: ['architecture'],
//       blockDeviceMapping: ['blockDeviceMapping'],
//       capacityReservationSpecification: {
//         capacityReservationPreference: ['capacityReservationPreference'],
//       },
//       clientToken: ['clientToken'],
//       cpuOptions: {
//         coreCount: ['coreCount'],
//         threadsPerCore: ['threadsPerCore'],
//       },
//       currentState: {
//         code: ['code'],
//         name: ['name'],
//       },
//       ebsOptimized: ['ebsOptimized'],
//       enclaveOptions: {
//         enabled: ['enabled'],
//       },
//       groupSet: {
//         items: [{
//           groupId: ['groupId'],
//           groupName: ['groupName'],
//         }],
//       },
//       hypervisor: ['hypervisor'],
//       imageId: ['imageId'],
//       instanceId: ['instanceId'],
//       instanceLifecycle: ['instanceLifecycle'],
//       instanceState: {
//         code: ['code'],
//         name: ['name'],
//       },
//       instanceType: ['instanceType'],
//       launchTime: ['launchTime'],
//       monitoring: {
//         state: ['state'],
//       },
//       networkInterfaceSet: {
//         items: [{
//           attachment: {
//             attachmentId: ['attachmentId'],
//             attachTime: ['attachTime'],
//             deleteOnTermination: ['deleteOnTermination'],
//             deviceIndex: ['deviceIndex'],
//             status: ['status'],
//           },
//           groupSet: {
//             items: [{
//               groupId: ['groupId'],
//               groupName: ['groupName'],
//             }],
//           },
//           interfaceType: ['interfaceType'],
//           ipv6AddressesSet: ['ipv6AddressesSet'],
//           macAddress: ['macAddress'],
//           networkInterfaceId: ['networkInterfaceId'],
//           ownerId: ['ownerId'],
//           privateIpAddress: ['privateIpAddress'],
//           privateIpAddressesSet: {
//             item: [{
//               primary: ['primary'],
//               privateIpAddress: ['privateIpAddress'],
//             }],
//           },
//           sourceDestCheck: ['sourceDestCheck'],
//           status: ['status'],
//           subnetId: ['subnetId'],
//           tagSet: ['tagSet'],
//           vpcId: ['vpcId'],
//         }],
//       },
//       placement: {
//         availabilityZone: ['availabilityZone'],
//         tenancy: ['tenancy'],
//       },
//       previousState: {
//         code: ['code'],
//         name: ['name'],
//       },
//       privateIpAddress: ['privateIpAddress'],
//       productCodes: ['productCodes'],
//       rootDeviceName: ['rootDeviceName'],
//       rootDeviceType: ['rootDeviceType'],
//       sourceDestCheck: ['sourceDestCheck'],
//       spotInstanceRequestId: ['spotInstanceRequestId'],
//       stateReason: {
//         code: ['code'],
//         message: ['message'],
//       },
//       subnetId: ['subnetId'],
//       tagSet: {
//         items: [{
//           key: ['key'],
//           value: ['value'],
//         }],
//       },
//       virtualizationType: ['virtualizationType'],
//       vpcId: ['vpcId'],
//     }],
//   };
//
// Experimental.
type AWSAPICallViaCloudTrail_InstancesSet struct {
	// items property.
	//
	// Specify an array of string values to match this event if the actual value of items is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	Items *[]*AWSAPICallViaCloudTrail_InstancesSetItem `field:"optional" json:"items" yaml:"items"`
}

