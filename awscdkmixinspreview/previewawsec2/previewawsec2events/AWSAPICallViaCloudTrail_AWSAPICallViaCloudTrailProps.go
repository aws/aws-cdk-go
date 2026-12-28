package previewawsec2events

import (
	"github.com/aws/aws-cdk-go/awscdk/v2"
)

// Props type for aws.ec2@AWSAPICallViaCloudTrail event.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { events as ec2_events } from '@aws-cdk/mixins-preview/aws-ec2';
//
//   declare const overrides: any;
//   const aWSAPICallViaCloudTrailProps: ec2_events.AWSAPICallViaCloudTrail.AWSAPICallViaCloudTrailProps = {
//     awsRegion: ['awsRegion'],
//     errorCode: ['errorCode'],
//     errorMessage: ['errorMessage'],
//     eventId: ['eventId'],
//     eventMetadata: {
//       region: ['region'],
//       resources: ['resources'],
//       version: ['version'],
//     },
//     eventName: ['eventName'],
//     eventSource: ['eventSource'],
//     eventTime: ['eventTime'],
//     eventType: ['eventType'],
//     eventVersion: ['eventVersion'],
//     requestId: ['requestId'],
//     requestParameters: {
//       availabilityZone: ['availabilityZone'],
//       blockDeviceMapping: ['blockDeviceMapping'],
//       clientToken: ['clientToken'],
//       createFleetRequest: {
//         clientToken: ['clientToken'],
//         existingInstances: {
//           availabilityZone: ['availabilityZone'],
//           count: ['count'],
//           instanceType: ['instanceType'],
//           marketOption: ['marketOption'],
//           operatingSystem: ['operatingSystem'],
//           tag: ['tag'],
//         },
//         launchTemplateConfigs: {
//           launchTemplateSpecification: {
//             launchTemplateId: ['launchTemplateId'],
//             version: ['version'],
//           },
//           overrides: [overrides],
//           tag: ['tag'],
//         },
//         onDemandOptions: {
//           allocationStrategy: ['allocationStrategy'],
//           instancePoolConstraintFilterDisabled: ['instancePoolConstraintFilterDisabled'],
//           maxInstanceCount: ['maxInstanceCount'],
//           maxTargetCapacity: ['maxTargetCapacity'],
//         },
//         spotOptions: {
//           allocationStrategy: ['allocationStrategy'],
//           instancePoolConstraintFilterDisabled: ['instancePoolConstraintFilterDisabled'],
//           instancePoolsToUseCount: ['instancePoolsToUseCount'],
//           maxInstanceCount: ['maxInstanceCount'],
//           maxTargetCapacity: ['maxTargetCapacity'],
//         },
//         tagSpecification: {
//           resourceType: ['resourceType'],
//           tag: {
//             key: ['key'],
//             tag: ['tag'],
//             value: ['value'],
//           },
//         },
//         targetCapacitySpecification: {
//           defaultTargetCapacityType: ['defaultTargetCapacityType'],
//           onDemandTargetCapacity: ['onDemandTargetCapacity'],
//           spotTargetCapacity: ['spotTargetCapacity'],
//           totalTargetCapacity: ['totalTargetCapacity'],
//         },
//         type: ['type'],
//       },
//       createLaunchTemplateRequest: {
//         launchTemplateData: {
//           imageId: ['imageId'],
//           instanceMarketOptions: {
//             marketType: ['marketType'],
//             spotOptions: {
//               maxPrice: ['maxPrice'],
//               spotInstanceType: ['spotInstanceType'],
//             },
//           },
//           instanceType: ['instanceType'],
//           networkInterface: {
//             deviceIndex: ['deviceIndex'],
//             securityGroupId: {
//               content: ['content'],
//               tag: ['tag'],
//             },
//             subnetId: ['subnetId'],
//             tag: ['tag'],
//           },
//           userData: ['userData'],
//         },
//         launchTemplateName: ['launchTemplateName'],
//       },
//       deleteLaunchTemplateRequest: {
//         launchTemplateName: ['launchTemplateName'],
//       },
//       description: ['description'],
//       disableApiTermination: ['disableApiTermination'],
//       groupDescription: ['groupDescription'],
//       groupId: ['groupId'],
//       groupName: ['groupName'],
//       groupSet: {
//         items: [{
//           groupId: ['groupId'],
//         }],
//       },
//       instanceMarketOptions: {
//         marketType: ['marketType'],
//         spotOptions: {
//           maxPrice: ['maxPrice'],
//           spotInstanceType: ['spotInstanceType'],
//         },
//       },
//       instancesSet: {
//         items: [{
//           imageId: ['imageId'],
//           instanceId: ['instanceId'],
//           maxCount: ['maxCount'],
//           minCount: ['minCount'],
//         }],
//       },
//       instanceType: ['instanceType'],
//       ipv6AddressCount: ['ipv6AddressCount'],
//       launchTemplate: {
//         launchTemplateId: ['launchTemplateId'],
//         version: ['version'],
//       },
//       monitoring: {
//         enabled: ['enabled'],
//       },
//       networkInterfaceId: ['networkInterfaceId'],
//       networkInterfaceSet: {
//         items: [{
//           deviceIndex: ['deviceIndex'],
//           subnetId: ['subnetId'],
//         }],
//       },
//       privateIpAddressesSet: ['privateIpAddressesSet'],
//       subnetId: ['subnetId'],
//       tagSpecificationSet: {
//         items: [{
//           resourceType: ['resourceType'],
//           tags: [{
//             key: ['key'],
//             value: ['value'],
//           }],
//         }],
//       },
//       userData: ['userData'],
//       vpcId: ['vpcId'],
//     },
//     responseElements: {
//       createFleetResponse: {
//         errorSet: ['errorSet'],
//         fleetId: ['fleetId'],
//         fleetInstanceSet: ['fleetInstanceSet'],
//         requestId: ['requestId'],
//         xmlns: ['xmlns'],
//       },
//       createLaunchTemplateResponse: {
//         launchTemplate: {
//           createdBy: ['createdBy'],
//           createTime: ['createTime'],
//           defaultVersionNumber: ['defaultVersionNumber'],
//           latestVersionNumber: ['latestVersionNumber'],
//           launchTemplateId: ['launchTemplateId'],
//           launchTemplateName: ['launchTemplateName'],
//         },
//         requestId: ['requestId'],
//         xmlns: ['xmlns'],
//       },
//       deleteLaunchTemplateResponse: {
//         launchTemplate: {
//           createdBy: ['createdBy'],
//           createTime: ['createTime'],
//           defaultVersionNumber: ['defaultVersionNumber'],
//           latestVersionNumber: ['latestVersionNumber'],
//           launchTemplateId: ['launchTemplateId'],
//           launchTemplateName: ['launchTemplateName'],
//         },
//         requestId: ['requestId'],
//         xmlns: ['xmlns'],
//       },
//       groupId: ['groupId'],
//       groupSet: ['groupSet'],
//       instancesSet: {
//         items: [{
//           amiLaunchIndex: ['amiLaunchIndex'],
//           architecture: ['architecture'],
//           blockDeviceMapping: ['blockDeviceMapping'],
//           capacityReservationSpecification: {
//             capacityReservationPreference: ['capacityReservationPreference'],
//           },
//           clientToken: ['clientToken'],
//           cpuOptions: {
//             coreCount: ['coreCount'],
//             threadsPerCore: ['threadsPerCore'],
//           },
//           currentState: {
//             code: ['code'],
//             name: ['name'],
//           },
//           ebsOptimized: ['ebsOptimized'],
//           enclaveOptions: {
//             enabled: ['enabled'],
//           },
//           groupSet: {
//             items: [{
//               groupId: ['groupId'],
//               groupName: ['groupName'],
//             }],
//           },
//           hypervisor: ['hypervisor'],
//           imageId: ['imageId'],
//           instanceId: ['instanceId'],
//           instanceLifecycle: ['instanceLifecycle'],
//           instanceState: {
//             code: ['code'],
//             name: ['name'],
//           },
//           instanceType: ['instanceType'],
//           launchTime: ['launchTime'],
//           monitoring: {
//             state: ['state'],
//           },
//           networkInterfaceSet: {
//             items: [{
//               attachment: {
//                 attachmentId: ['attachmentId'],
//                 attachTime: ['attachTime'],
//                 deleteOnTermination: ['deleteOnTermination'],
//                 deviceIndex: ['deviceIndex'],
//                 status: ['status'],
//               },
//               groupSet: {
//                 items: [{
//                   groupId: ['groupId'],
//                   groupName: ['groupName'],
//                 }],
//               },
//               interfaceType: ['interfaceType'],
//               ipv6AddressesSet: ['ipv6AddressesSet'],
//               macAddress: ['macAddress'],
//               networkInterfaceId: ['networkInterfaceId'],
//               ownerId: ['ownerId'],
//               privateIpAddress: ['privateIpAddress'],
//               privateIpAddressesSet: {
//                 item: [{
//                   primary: ['primary'],
//                   privateIpAddress: ['privateIpAddress'],
//                 }],
//               },
//               sourceDestCheck: ['sourceDestCheck'],
//               status: ['status'],
//               subnetId: ['subnetId'],
//               tagSet: ['tagSet'],
//               vpcId: ['vpcId'],
//             }],
//           },
//           placement: {
//             availabilityZone: ['availabilityZone'],
//             tenancy: ['tenancy'],
//           },
//           previousState: {
//             code: ['code'],
//             name: ['name'],
//           },
//           privateIpAddress: ['privateIpAddress'],
//           productCodes: ['productCodes'],
//           rootDeviceName: ['rootDeviceName'],
//           rootDeviceType: ['rootDeviceType'],
//           sourceDestCheck: ['sourceDestCheck'],
//           spotInstanceRequestId: ['spotInstanceRequestId'],
//           stateReason: {
//             code: ['code'],
//             message: ['message'],
//           },
//           subnetId: ['subnetId'],
//           tagSet: {
//             items: [{
//               key: ['key'],
//               value: ['value'],
//             }],
//           },
//           virtualizationType: ['virtualizationType'],
//           vpcId: ['vpcId'],
//         }],
//       },
//       networkInterface: {
//         availabilityZone: ['availabilityZone'],
//         description: ['description'],
//         groupSet: {
//           items: [{
//             groupId: ['groupId'],
//             groupName: ['groupName'],
//           }],
//         },
//         interfaceType: ['interfaceType'],
//         ipv6AddressesSet: ['ipv6AddressesSet'],
//         macAddress: ['macAddress'],
//         networkInterfaceId: ['networkInterfaceId'],
//         ownerId: ['ownerId'],
//         privateIpAddress: ['privateIpAddress'],
//         privateIpAddressesSet: {
//           item: [{
//             primary: ['primary'],
//             privateIpAddress: ['privateIpAddress'],
//           }],
//         },
//         requesterId: ['requesterId'],
//         requesterManaged: ['requesterManaged'],
//         sourceDestCheck: ['sourceDestCheck'],
//         status: ['status'],
//         subnetId: ['subnetId'],
//         tagSet: ['tagSet'],
//         vpcId: ['vpcId'],
//       },
//       ownerId: ['ownerId'],
//       requesterId: ['requesterId'],
//       requestId: ['requestId'],
//       reservationId: ['reservationId'],
//       return: ['return'],
//     },
//     sourceIpAddress: ['sourceIpAddress'],
//     userAgent: ['userAgent'],
//     userIdentity: {
//       accessKeyId: ['accessKeyId'],
//       accountId: ['accountId'],
//       arn: ['arn'],
//       invokedBy: ['invokedBy'],
//       principalId: ['principalId'],
//       sessionContext: {
//         attributes: {
//           creationDate: ['creationDate'],
//           mfaAuthenticated: ['mfaAuthenticated'],
//         },
//         sessionIssuer: {
//           accountId: ['accountId'],
//           arn: ['arn'],
//           principalId: ['principalId'],
//           type: ['type'],
//           userName: ['userName'],
//         },
//         webIdFederationData: ['webIdFederationData'],
//       },
//       type: ['type'],
//     },
//   };
//
// Experimental.
type AWSAPICallViaCloudTrail_AWSAPICallViaCloudTrailProps struct {
	// awsRegion property.
	//
	// Specify an array of string values to match this event if the actual value of awsRegion is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	AwsRegion *[]*string `field:"optional" json:"awsRegion" yaml:"awsRegion"`
	// errorCode property.
	//
	// Specify an array of string values to match this event if the actual value of errorCode is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	ErrorCode *[]*string `field:"optional" json:"errorCode" yaml:"errorCode"`
	// errorMessage property.
	//
	// Specify an array of string values to match this event if the actual value of errorMessage is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	ErrorMessage *[]*string `field:"optional" json:"errorMessage" yaml:"errorMessage"`
	// eventID property.
	//
	// Specify an array of string values to match this event if the actual value of eventID is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	EventId *[]*string `field:"optional" json:"eventId" yaml:"eventId"`
	// EventBridge event metadata.
	// Default: - -.
	//
	// Experimental.
	EventMetadata *awscdk.AWSEventMetadataProps `field:"optional" json:"eventMetadata" yaml:"eventMetadata"`
	// eventName property.
	//
	// Specify an array of string values to match this event if the actual value of eventName is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	EventName *[]*string `field:"optional" json:"eventName" yaml:"eventName"`
	// eventSource property.
	//
	// Specify an array of string values to match this event if the actual value of eventSource is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	EventSource *[]*string `field:"optional" json:"eventSource" yaml:"eventSource"`
	// eventTime property.
	//
	// Specify an array of string values to match this event if the actual value of eventTime is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	EventTime *[]*string `field:"optional" json:"eventTime" yaml:"eventTime"`
	// eventType property.
	//
	// Specify an array of string values to match this event if the actual value of eventType is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	EventType *[]*string `field:"optional" json:"eventType" yaml:"eventType"`
	// eventVersion property.
	//
	// Specify an array of string values to match this event if the actual value of eventVersion is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	EventVersion *[]*string `field:"optional" json:"eventVersion" yaml:"eventVersion"`
	// requestID property.
	//
	// Specify an array of string values to match this event if the actual value of requestID is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	RequestId *[]*string `field:"optional" json:"requestId" yaml:"requestId"`
	// requestParameters property.
	//
	// Specify an array of string values to match this event if the actual value of requestParameters is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	RequestParameters *AWSAPICallViaCloudTrail_RequestParameters `field:"optional" json:"requestParameters" yaml:"requestParameters"`
	// responseElements property.
	//
	// Specify an array of string values to match this event if the actual value of responseElements is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	ResponseElements *AWSAPICallViaCloudTrail_ResponseElements `field:"optional" json:"responseElements" yaml:"responseElements"`
	// sourceIPAddress property.
	//
	// Specify an array of string values to match this event if the actual value of sourceIPAddress is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	SourceIpAddress *[]*string `field:"optional" json:"sourceIpAddress" yaml:"sourceIpAddress"`
	// userAgent property.
	//
	// Specify an array of string values to match this event if the actual value of userAgent is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	UserAgent *[]*string `field:"optional" json:"userAgent" yaml:"userAgent"`
	// userIdentity property.
	//
	// Specify an array of string values to match this event if the actual value of userIdentity is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	UserIdentity *AWSAPICallViaCloudTrail_UserIdentity `field:"optional" json:"userIdentity" yaml:"userIdentity"`
}

