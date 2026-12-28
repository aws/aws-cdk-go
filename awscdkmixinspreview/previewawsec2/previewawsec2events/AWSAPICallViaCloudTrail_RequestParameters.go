package previewawsec2events


// Type definition for RequestParameters.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { events as ec2_events } from '@aws-cdk/mixins-preview/aws-ec2';
//
//   declare const overrides: any;
//   const requestParameters: ec2_events.AWSAPICallViaCloudTrail.RequestParameters = {
//     availabilityZone: ['availabilityZone'],
//     blockDeviceMapping: ['blockDeviceMapping'],
//     clientToken: ['clientToken'],
//     createFleetRequest: {
//       clientToken: ['clientToken'],
//       existingInstances: {
//         availabilityZone: ['availabilityZone'],
//         count: ['count'],
//         instanceType: ['instanceType'],
//         marketOption: ['marketOption'],
//         operatingSystem: ['operatingSystem'],
//         tag: ['tag'],
//       },
//       launchTemplateConfigs: {
//         launchTemplateSpecification: {
//           launchTemplateId: ['launchTemplateId'],
//           version: ['version'],
//         },
//         overrides: [overrides],
//         tag: ['tag'],
//       },
//       onDemandOptions: {
//         allocationStrategy: ['allocationStrategy'],
//         instancePoolConstraintFilterDisabled: ['instancePoolConstraintFilterDisabled'],
//         maxInstanceCount: ['maxInstanceCount'],
//         maxTargetCapacity: ['maxTargetCapacity'],
//       },
//       spotOptions: {
//         allocationStrategy: ['allocationStrategy'],
//         instancePoolConstraintFilterDisabled: ['instancePoolConstraintFilterDisabled'],
//         instancePoolsToUseCount: ['instancePoolsToUseCount'],
//         maxInstanceCount: ['maxInstanceCount'],
//         maxTargetCapacity: ['maxTargetCapacity'],
//       },
//       tagSpecification: {
//         resourceType: ['resourceType'],
//         tag: {
//           key: ['key'],
//           tag: ['tag'],
//           value: ['value'],
//         },
//       },
//       targetCapacitySpecification: {
//         defaultTargetCapacityType: ['defaultTargetCapacityType'],
//         onDemandTargetCapacity: ['onDemandTargetCapacity'],
//         spotTargetCapacity: ['spotTargetCapacity'],
//         totalTargetCapacity: ['totalTargetCapacity'],
//       },
//       type: ['type'],
//     },
//     createLaunchTemplateRequest: {
//       launchTemplateData: {
//         imageId: ['imageId'],
//         instanceMarketOptions: {
//           marketType: ['marketType'],
//           spotOptions: {
//             maxPrice: ['maxPrice'],
//             spotInstanceType: ['spotInstanceType'],
//           },
//         },
//         instanceType: ['instanceType'],
//         networkInterface: {
//           deviceIndex: ['deviceIndex'],
//           securityGroupId: {
//             content: ['content'],
//             tag: ['tag'],
//           },
//           subnetId: ['subnetId'],
//           tag: ['tag'],
//         },
//         userData: ['userData'],
//       },
//       launchTemplateName: ['launchTemplateName'],
//     },
//     deleteLaunchTemplateRequest: {
//       launchTemplateName: ['launchTemplateName'],
//     },
//     description: ['description'],
//     disableApiTermination: ['disableApiTermination'],
//     groupDescription: ['groupDescription'],
//     groupId: ['groupId'],
//     groupName: ['groupName'],
//     groupSet: {
//       items: [{
//         groupId: ['groupId'],
//       }],
//     },
//     instanceMarketOptions: {
//       marketType: ['marketType'],
//       spotOptions: {
//         maxPrice: ['maxPrice'],
//         spotInstanceType: ['spotInstanceType'],
//       },
//     },
//     instancesSet: {
//       items: [{
//         imageId: ['imageId'],
//         instanceId: ['instanceId'],
//         maxCount: ['maxCount'],
//         minCount: ['minCount'],
//       }],
//     },
//     instanceType: ['instanceType'],
//     ipv6AddressCount: ['ipv6AddressCount'],
//     launchTemplate: {
//       launchTemplateId: ['launchTemplateId'],
//       version: ['version'],
//     },
//     monitoring: {
//       enabled: ['enabled'],
//     },
//     networkInterfaceId: ['networkInterfaceId'],
//     networkInterfaceSet: {
//       items: [{
//         deviceIndex: ['deviceIndex'],
//         subnetId: ['subnetId'],
//       }],
//     },
//     privateIpAddressesSet: ['privateIpAddressesSet'],
//     subnetId: ['subnetId'],
//     tagSpecificationSet: {
//       items: [{
//         resourceType: ['resourceType'],
//         tags: [{
//           key: ['key'],
//           value: ['value'],
//         }],
//       }],
//     },
//     userData: ['userData'],
//     vpcId: ['vpcId'],
//   };
//
// Experimental.
type AWSAPICallViaCloudTrail_RequestParameters struct {
	// availabilityZone property.
	//
	// Specify an array of string values to match this event if the actual value of availabilityZone is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	AvailabilityZone *[]*string `field:"optional" json:"availabilityZone" yaml:"availabilityZone"`
	// blockDeviceMapping property.
	//
	// Specify an array of string values to match this event if the actual value of blockDeviceMapping is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	BlockDeviceMapping *[]*string `field:"optional" json:"blockDeviceMapping" yaml:"blockDeviceMapping"`
	// clientToken property.
	//
	// Specify an array of string values to match this event if the actual value of clientToken is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	ClientToken *[]*string `field:"optional" json:"clientToken" yaml:"clientToken"`
	// CreateFleetRequest property.
	//
	// Specify an array of string values to match this event if the actual value of CreateFleetRequest is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	CreateFleetRequest *AWSAPICallViaCloudTrail_CreateFleetRequest `field:"optional" json:"createFleetRequest" yaml:"createFleetRequest"`
	// CreateLaunchTemplateRequest property.
	//
	// Specify an array of string values to match this event if the actual value of CreateLaunchTemplateRequest is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	CreateLaunchTemplateRequest *AWSAPICallViaCloudTrail_CreateLaunchTemplateRequest `field:"optional" json:"createLaunchTemplateRequest" yaml:"createLaunchTemplateRequest"`
	// DeleteLaunchTemplateRequest property.
	//
	// Specify an array of string values to match this event if the actual value of DeleteLaunchTemplateRequest is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	DeleteLaunchTemplateRequest *AWSAPICallViaCloudTrail_DeleteLaunchTemplateRequest `field:"optional" json:"deleteLaunchTemplateRequest" yaml:"deleteLaunchTemplateRequest"`
	// description property.
	//
	// Specify an array of string values to match this event if the actual value of description is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	Description *[]*string `field:"optional" json:"description" yaml:"description"`
	// disableApiTermination property.
	//
	// Specify an array of string values to match this event if the actual value of disableApiTermination is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	DisableApiTermination *[]*string `field:"optional" json:"disableApiTermination" yaml:"disableApiTermination"`
	// groupDescription property.
	//
	// Specify an array of string values to match this event if the actual value of groupDescription is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	GroupDescription *[]*string `field:"optional" json:"groupDescription" yaml:"groupDescription"`
	// groupId property.
	//
	// Specify an array of string values to match this event if the actual value of groupId is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	GroupId *[]*string `field:"optional" json:"groupId" yaml:"groupId"`
	// groupName property.
	//
	// Specify an array of string values to match this event if the actual value of groupName is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	GroupName *[]*string `field:"optional" json:"groupName" yaml:"groupName"`
	// groupSet property.
	//
	// Specify an array of string values to match this event if the actual value of groupSet is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	GroupSet *AWSAPICallViaCloudTrail_GroupSet1 `field:"optional" json:"groupSet" yaml:"groupSet"`
	// instanceMarketOptions property.
	//
	// Specify an array of string values to match this event if the actual value of instanceMarketOptions is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	InstanceMarketOptions *AWSAPICallViaCloudTrail_InstanceMarketOptions `field:"optional" json:"instanceMarketOptions" yaml:"instanceMarketOptions"`
	// instancesSet property.
	//
	// Specify an array of string values to match this event if the actual value of instancesSet is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	InstancesSet *AWSAPICallViaCloudTrail_InstancesSet1 `field:"optional" json:"instancesSet" yaml:"instancesSet"`
	// instanceType property.
	//
	// Specify an array of string values to match this event if the actual value of instanceType is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	InstanceType *[]*string `field:"optional" json:"instanceType" yaml:"instanceType"`
	// ipv6AddressCount property.
	//
	// Specify an array of string values to match this event if the actual value of ipv6AddressCount is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	Ipv6AddressCount *[]*string `field:"optional" json:"ipv6AddressCount" yaml:"ipv6AddressCount"`
	// launchTemplate property.
	//
	// Specify an array of string values to match this event if the actual value of launchTemplate is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	LaunchTemplate *AWSAPICallViaCloudTrail_LaunchTemplate `field:"optional" json:"launchTemplate" yaml:"launchTemplate"`
	// monitoring property.
	//
	// Specify an array of string values to match this event if the actual value of monitoring is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	Monitoring *AWSAPICallViaCloudTrail_Monitoring `field:"optional" json:"monitoring" yaml:"monitoring"`
	// networkInterfaceId property.
	//
	// Specify an array of string values to match this event if the actual value of networkInterfaceId is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	NetworkInterfaceId *[]*string `field:"optional" json:"networkInterfaceId" yaml:"networkInterfaceId"`
	// networkInterfaceSet property.
	//
	// Specify an array of string values to match this event if the actual value of networkInterfaceSet is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	NetworkInterfaceSet *AWSAPICallViaCloudTrail_NetworkInterfaceSet `field:"optional" json:"networkInterfaceSet" yaml:"networkInterfaceSet"`
	// privateIpAddressesSet property.
	//
	// Specify an array of string values to match this event if the actual value of privateIpAddressesSet is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	PrivateIpAddressesSet *[]*string `field:"optional" json:"privateIpAddressesSet" yaml:"privateIpAddressesSet"`
	// subnetId property.
	//
	// Specify an array of string values to match this event if the actual value of subnetId is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	SubnetId *[]*string `field:"optional" json:"subnetId" yaml:"subnetId"`
	// tagSpecificationSet property.
	//
	// Specify an array of string values to match this event if the actual value of tagSpecificationSet is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	TagSpecificationSet *AWSAPICallViaCloudTrail_TagSpecificationSet `field:"optional" json:"tagSpecificationSet" yaml:"tagSpecificationSet"`
	// userData property.
	//
	// Specify an array of string values to match this event if the actual value of userData is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	UserData *[]*string `field:"optional" json:"userData" yaml:"userData"`
	// vpcId property.
	//
	// Specify an array of string values to match this event if the actual value of vpcId is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	VpcId *[]*string `field:"optional" json:"vpcId" yaml:"vpcId"`
}

