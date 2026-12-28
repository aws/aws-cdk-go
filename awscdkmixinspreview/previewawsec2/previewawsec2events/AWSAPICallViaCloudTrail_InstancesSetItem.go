package previewawsec2events


// Type definition for InstancesSetItem.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { events as ec2_events } from '@aws-cdk/mixins-preview/aws-ec2';
//   const instancesSetItem: ec2_events.AWSAPICallViaCloudTrail.InstancesSetItem = {
//     amiLaunchIndex: ['amiLaunchIndex'],
//     architecture: ['architecture'],
//     blockDeviceMapping: ['blockDeviceMapping'],
//     capacityReservationSpecification: {
//       capacityReservationPreference: ['capacityReservationPreference'],
//     },
//     clientToken: ['clientToken'],
//     cpuOptions: {
//       coreCount: ['coreCount'],
//       threadsPerCore: ['threadsPerCore'],
//     },
//     currentState: {
//       code: ['code'],
//       name: ['name'],
//     },
//     ebsOptimized: ['ebsOptimized'],
//     enclaveOptions: {
//       enabled: ['enabled'],
//     },
//     groupSet: {
//       items: [{
//         groupId: ['groupId'],
//         groupName: ['groupName'],
//       }],
//     },
//     hypervisor: ['hypervisor'],
//     imageId: ['imageId'],
//     instanceId: ['instanceId'],
//     instanceLifecycle: ['instanceLifecycle'],
//     instanceState: {
//       code: ['code'],
//       name: ['name'],
//     },
//     instanceType: ['instanceType'],
//     launchTime: ['launchTime'],
//     monitoring: {
//       state: ['state'],
//     },
//     networkInterfaceSet: {
//       items: [{
//         attachment: {
//           attachmentId: ['attachmentId'],
//           attachTime: ['attachTime'],
//           deleteOnTermination: ['deleteOnTermination'],
//           deviceIndex: ['deviceIndex'],
//           status: ['status'],
//         },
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
//         sourceDestCheck: ['sourceDestCheck'],
//         status: ['status'],
//         subnetId: ['subnetId'],
//         tagSet: ['tagSet'],
//         vpcId: ['vpcId'],
//       }],
//     },
//     placement: {
//       availabilityZone: ['availabilityZone'],
//       tenancy: ['tenancy'],
//     },
//     previousState: {
//       code: ['code'],
//       name: ['name'],
//     },
//     privateIpAddress: ['privateIpAddress'],
//     productCodes: ['productCodes'],
//     rootDeviceName: ['rootDeviceName'],
//     rootDeviceType: ['rootDeviceType'],
//     sourceDestCheck: ['sourceDestCheck'],
//     spotInstanceRequestId: ['spotInstanceRequestId'],
//     stateReason: {
//       code: ['code'],
//       message: ['message'],
//     },
//     subnetId: ['subnetId'],
//     tagSet: {
//       items: [{
//         key: ['key'],
//         value: ['value'],
//       }],
//     },
//     virtualizationType: ['virtualizationType'],
//     vpcId: ['vpcId'],
//   };
//
// Experimental.
type AWSAPICallViaCloudTrail_InstancesSetItem struct {
	// amiLaunchIndex property.
	//
	// Specify an array of string values to match this event if the actual value of amiLaunchIndex is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	AmiLaunchIndex *[]*string `field:"optional" json:"amiLaunchIndex" yaml:"amiLaunchIndex"`
	// architecture property.
	//
	// Specify an array of string values to match this event if the actual value of architecture is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	Architecture *[]*string `field:"optional" json:"architecture" yaml:"architecture"`
	// blockDeviceMapping property.
	//
	// Specify an array of string values to match this event if the actual value of blockDeviceMapping is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	BlockDeviceMapping *[]*string `field:"optional" json:"blockDeviceMapping" yaml:"blockDeviceMapping"`
	// capacityReservationSpecification property.
	//
	// Specify an array of string values to match this event if the actual value of capacityReservationSpecification is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	CapacityReservationSpecification *AWSAPICallViaCloudTrail_CapacityReservationSpecification `field:"optional" json:"capacityReservationSpecification" yaml:"capacityReservationSpecification"`
	// clientToken property.
	//
	// Specify an array of string values to match this event if the actual value of clientToken is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	ClientToken *[]*string `field:"optional" json:"clientToken" yaml:"clientToken"`
	// cpuOptions property.
	//
	// Specify an array of string values to match this event if the actual value of cpuOptions is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	CpuOptions *AWSAPICallViaCloudTrail_CpuOptions `field:"optional" json:"cpuOptions" yaml:"cpuOptions"`
	// currentState property.
	//
	// Specify an array of string values to match this event if the actual value of currentState is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	CurrentState *AWSAPICallViaCloudTrail_InstanceState `field:"optional" json:"currentState" yaml:"currentState"`
	// ebsOptimized property.
	//
	// Specify an array of string values to match this event if the actual value of ebsOptimized is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	EbsOptimized *[]*string `field:"optional" json:"ebsOptimized" yaml:"ebsOptimized"`
	// enclaveOptions property.
	//
	// Specify an array of string values to match this event if the actual value of enclaveOptions is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	EnclaveOptions *AWSAPICallViaCloudTrail_EnclaveOptions `field:"optional" json:"enclaveOptions" yaml:"enclaveOptions"`
	// groupSet property.
	//
	// Specify an array of string values to match this event if the actual value of groupSet is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	GroupSet *AWSAPICallViaCloudTrail_GroupSet2 `field:"optional" json:"groupSet" yaml:"groupSet"`
	// hypervisor property.
	//
	// Specify an array of string values to match this event if the actual value of hypervisor is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	Hypervisor *[]*string `field:"optional" json:"hypervisor" yaml:"hypervisor"`
	// imageId property.
	//
	// Specify an array of string values to match this event if the actual value of imageId is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	ImageId *[]*string `field:"optional" json:"imageId" yaml:"imageId"`
	// instanceId property.
	//
	// Specify an array of string values to match this event if the actual value of instanceId is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Filter with the Instance reference.
	//
	// Experimental.
	InstanceId *[]*string `field:"optional" json:"instanceId" yaml:"instanceId"`
	// instanceLifecycle property.
	//
	// Specify an array of string values to match this event if the actual value of instanceLifecycle is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	InstanceLifecycle *[]*string `field:"optional" json:"instanceLifecycle" yaml:"instanceLifecycle"`
	// instanceState property.
	//
	// Specify an array of string values to match this event if the actual value of instanceState is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	InstanceState *AWSAPICallViaCloudTrail_InstanceState `field:"optional" json:"instanceState" yaml:"instanceState"`
	// instanceType property.
	//
	// Specify an array of string values to match this event if the actual value of instanceType is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	InstanceType *[]*string `field:"optional" json:"instanceType" yaml:"instanceType"`
	// launchTime property.
	//
	// Specify an array of string values to match this event if the actual value of launchTime is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	LaunchTime *[]*string `field:"optional" json:"launchTime" yaml:"launchTime"`
	// monitoring property.
	//
	// Specify an array of string values to match this event if the actual value of monitoring is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	Monitoring *AWSAPICallViaCloudTrail_Monitoring1 `field:"optional" json:"monitoring" yaml:"monitoring"`
	// networkInterfaceSet property.
	//
	// Specify an array of string values to match this event if the actual value of networkInterfaceSet is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	NetworkInterfaceSet *AWSAPICallViaCloudTrail_NetworkInterfaceSet1 `field:"optional" json:"networkInterfaceSet" yaml:"networkInterfaceSet"`
	// placement property.
	//
	// Specify an array of string values to match this event if the actual value of placement is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	Placement *AWSAPICallViaCloudTrail_Placement `field:"optional" json:"placement" yaml:"placement"`
	// previousState property.
	//
	// Specify an array of string values to match this event if the actual value of previousState is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	PreviousState *AWSAPICallViaCloudTrail_InstanceState `field:"optional" json:"previousState" yaml:"previousState"`
	// privateIpAddress property.
	//
	// Specify an array of string values to match this event if the actual value of privateIpAddress is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	PrivateIpAddress *[]*string `field:"optional" json:"privateIpAddress" yaml:"privateIpAddress"`
	// productCodes property.
	//
	// Specify an array of string values to match this event if the actual value of productCodes is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	ProductCodes *[]*string `field:"optional" json:"productCodes" yaml:"productCodes"`
	// rootDeviceName property.
	//
	// Specify an array of string values to match this event if the actual value of rootDeviceName is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	RootDeviceName *[]*string `field:"optional" json:"rootDeviceName" yaml:"rootDeviceName"`
	// rootDeviceType property.
	//
	// Specify an array of string values to match this event if the actual value of rootDeviceType is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	RootDeviceType *[]*string `field:"optional" json:"rootDeviceType" yaml:"rootDeviceType"`
	// sourceDestCheck property.
	//
	// Specify an array of string values to match this event if the actual value of sourceDestCheck is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	SourceDestCheck *[]*string `field:"optional" json:"sourceDestCheck" yaml:"sourceDestCheck"`
	// spotInstanceRequestId property.
	//
	// Specify an array of string values to match this event if the actual value of spotInstanceRequestId is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	SpotInstanceRequestId *[]*string `field:"optional" json:"spotInstanceRequestId" yaml:"spotInstanceRequestId"`
	// stateReason property.
	//
	// Specify an array of string values to match this event if the actual value of stateReason is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	StateReason *AWSAPICallViaCloudTrail_StateReason `field:"optional" json:"stateReason" yaml:"stateReason"`
	// subnetId property.
	//
	// Specify an array of string values to match this event if the actual value of subnetId is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	SubnetId *[]*string `field:"optional" json:"subnetId" yaml:"subnetId"`
	// tagSet property.
	//
	// Specify an array of string values to match this event if the actual value of tagSet is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	TagSet *AWSAPICallViaCloudTrail_TagSet `field:"optional" json:"tagSet" yaml:"tagSet"`
	// virtualizationType property.
	//
	// Specify an array of string values to match this event if the actual value of virtualizationType is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	VirtualizationType *[]*string `field:"optional" json:"virtualizationType" yaml:"virtualizationType"`
	// vpcId property.
	//
	// Specify an array of string values to match this event if the actual value of vpcId is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	VpcId *[]*string `field:"optional" json:"vpcId" yaml:"vpcId"`
}

