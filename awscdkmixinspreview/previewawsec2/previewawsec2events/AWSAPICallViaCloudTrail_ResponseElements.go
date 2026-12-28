package previewawsec2events


// Type definition for ResponseElements.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { events as ec2_events } from '@aws-cdk/mixins-preview/aws-ec2';
//   const responseElements: ec2_events.AWSAPICallViaCloudTrail.ResponseElements = {
//     createFleetResponse: {
//       errorSet: ['errorSet'],
//       fleetId: ['fleetId'],
//       fleetInstanceSet: ['fleetInstanceSet'],
//       requestId: ['requestId'],
//       xmlns: ['xmlns'],
//     },
//     createLaunchTemplateResponse: {
//       launchTemplate: {
//         createdBy: ['createdBy'],
//         createTime: ['createTime'],
//         defaultVersionNumber: ['defaultVersionNumber'],
//         latestVersionNumber: ['latestVersionNumber'],
//         launchTemplateId: ['launchTemplateId'],
//         launchTemplateName: ['launchTemplateName'],
//       },
//       requestId: ['requestId'],
//       xmlns: ['xmlns'],
//     },
//     deleteLaunchTemplateResponse: {
//       launchTemplate: {
//         createdBy: ['createdBy'],
//         createTime: ['createTime'],
//         defaultVersionNumber: ['defaultVersionNumber'],
//         latestVersionNumber: ['latestVersionNumber'],
//         launchTemplateId: ['launchTemplateId'],
//         launchTemplateName: ['launchTemplateName'],
//       },
//       requestId: ['requestId'],
//       xmlns: ['xmlns'],
//     },
//     groupId: ['groupId'],
//     groupSet: ['groupSet'],
//     instancesSet: {
//       items: [{
//         amiLaunchIndex: ['amiLaunchIndex'],
//         architecture: ['architecture'],
//         blockDeviceMapping: ['blockDeviceMapping'],
//         capacityReservationSpecification: {
//           capacityReservationPreference: ['capacityReservationPreference'],
//         },
//         clientToken: ['clientToken'],
//         cpuOptions: {
//           coreCount: ['coreCount'],
//           threadsPerCore: ['threadsPerCore'],
//         },
//         currentState: {
//           code: ['code'],
//           name: ['name'],
//         },
//         ebsOptimized: ['ebsOptimized'],
//         enclaveOptions: {
//           enabled: ['enabled'],
//         },
//         groupSet: {
//           items: [{
//             groupId: ['groupId'],
//             groupName: ['groupName'],
//           }],
//         },
//         hypervisor: ['hypervisor'],
//         imageId: ['imageId'],
//         instanceId: ['instanceId'],
//         instanceLifecycle: ['instanceLifecycle'],
//         instanceState: {
//           code: ['code'],
//           name: ['name'],
//         },
//         instanceType: ['instanceType'],
//         launchTime: ['launchTime'],
//         monitoring: {
//           state: ['state'],
//         },
//         networkInterfaceSet: {
//           items: [{
//             attachment: {
//               attachmentId: ['attachmentId'],
//               attachTime: ['attachTime'],
//               deleteOnTermination: ['deleteOnTermination'],
//               deviceIndex: ['deviceIndex'],
//               status: ['status'],
//             },
//             groupSet: {
//               items: [{
//                 groupId: ['groupId'],
//                 groupName: ['groupName'],
//               }],
//             },
//             interfaceType: ['interfaceType'],
//             ipv6AddressesSet: ['ipv6AddressesSet'],
//             macAddress: ['macAddress'],
//             networkInterfaceId: ['networkInterfaceId'],
//             ownerId: ['ownerId'],
//             privateIpAddress: ['privateIpAddress'],
//             privateIpAddressesSet: {
//               item: [{
//                 primary: ['primary'],
//                 privateIpAddress: ['privateIpAddress'],
//               }],
//             },
//             sourceDestCheck: ['sourceDestCheck'],
//             status: ['status'],
//             subnetId: ['subnetId'],
//             tagSet: ['tagSet'],
//             vpcId: ['vpcId'],
//           }],
//         },
//         placement: {
//           availabilityZone: ['availabilityZone'],
//           tenancy: ['tenancy'],
//         },
//         previousState: {
//           code: ['code'],
//           name: ['name'],
//         },
//         privateIpAddress: ['privateIpAddress'],
//         productCodes: ['productCodes'],
//         rootDeviceName: ['rootDeviceName'],
//         rootDeviceType: ['rootDeviceType'],
//         sourceDestCheck: ['sourceDestCheck'],
//         spotInstanceRequestId: ['spotInstanceRequestId'],
//         stateReason: {
//           code: ['code'],
//           message: ['message'],
//         },
//         subnetId: ['subnetId'],
//         tagSet: {
//           items: [{
//             key: ['key'],
//             value: ['value'],
//           }],
//         },
//         virtualizationType: ['virtualizationType'],
//         vpcId: ['vpcId'],
//       }],
//     },
//     networkInterface: {
//       availabilityZone: ['availabilityZone'],
//       description: ['description'],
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
//       requesterId: ['requesterId'],
//       requesterManaged: ['requesterManaged'],
//       sourceDestCheck: ['sourceDestCheck'],
//       status: ['status'],
//       subnetId: ['subnetId'],
//       tagSet: ['tagSet'],
//       vpcId: ['vpcId'],
//     },
//     ownerId: ['ownerId'],
//     requesterId: ['requesterId'],
//     requestId: ['requestId'],
//     reservationId: ['reservationId'],
//     return: ['return'],
//   };
//
// Experimental.
type AWSAPICallViaCloudTrail_ResponseElements struct {
	// CreateFleetResponse property.
	//
	// Specify an array of string values to match this event if the actual value of CreateFleetResponse is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	CreateFleetResponse *AWSAPICallViaCloudTrail_CreateFleetResponse `field:"optional" json:"createFleetResponse" yaml:"createFleetResponse"`
	// CreateLaunchTemplateResponse property.
	//
	// Specify an array of string values to match this event if the actual value of CreateLaunchTemplateResponse is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	CreateLaunchTemplateResponse *AWSAPICallViaCloudTrail_DeleteLaunchTemplateResponse `field:"optional" json:"createLaunchTemplateResponse" yaml:"createLaunchTemplateResponse"`
	// DeleteLaunchTemplateResponse property.
	//
	// Specify an array of string values to match this event if the actual value of DeleteLaunchTemplateResponse is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	DeleteLaunchTemplateResponse *AWSAPICallViaCloudTrail_DeleteLaunchTemplateResponse `field:"optional" json:"deleteLaunchTemplateResponse" yaml:"deleteLaunchTemplateResponse"`
	// groupId property.
	//
	// Specify an array of string values to match this event if the actual value of groupId is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	GroupId *[]*string `field:"optional" json:"groupId" yaml:"groupId"`
	// groupSet property.
	//
	// Specify an array of string values to match this event if the actual value of groupSet is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	GroupSet *[]*string `field:"optional" json:"groupSet" yaml:"groupSet"`
	// instancesSet property.
	//
	// Specify an array of string values to match this event if the actual value of instancesSet is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	InstancesSet *AWSAPICallViaCloudTrail_InstancesSet `field:"optional" json:"instancesSet" yaml:"instancesSet"`
	// networkInterface property.
	//
	// Specify an array of string values to match this event if the actual value of networkInterface is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	NetworkInterface *AWSAPICallViaCloudTrail_NetworkInterface `field:"optional" json:"networkInterface" yaml:"networkInterface"`
	// ownerId property.
	//
	// Specify an array of string values to match this event if the actual value of ownerId is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	OwnerId *[]*string `field:"optional" json:"ownerId" yaml:"ownerId"`
	// requesterId property.
	//
	// Specify an array of string values to match this event if the actual value of requesterId is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	RequesterId *[]*string `field:"optional" json:"requesterId" yaml:"requesterId"`
	// requestId property.
	//
	// Specify an array of string values to match this event if the actual value of requestId is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	RequestId *[]*string `field:"optional" json:"requestId" yaml:"requestId"`
	// reservationId property.
	//
	// Specify an array of string values to match this event if the actual value of reservationId is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	ReservationId *[]*string `field:"optional" json:"reservationId" yaml:"reservationId"`
	// _return property.
	//
	// Specify an array of string values to match this event if the actual value of _return is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	Return *[]*string `field:"optional" json:"return" yaml:"return"`
}

