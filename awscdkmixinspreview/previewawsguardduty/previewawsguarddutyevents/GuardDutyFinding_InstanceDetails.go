package previewawsguarddutyevents


// Type definition for InstanceDetails.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { events as guardduty_events } from '@aws-cdk/mixins-preview/aws-guardduty';
//
//   declare const ipv6Addresses: any;
//   const instanceDetails: guardduty_events.GuardDutyFinding.InstanceDetails = {
//     availabilityZone: ['availabilityZone'],
//     iamInstanceProfile: {
//       arn: ['arn'],
//       id: ['id'],
//     },
//     imageDescription: ['imageDescription'],
//     imageId: ['imageId'],
//     instanceId: ['instanceId'],
//     instanceState: ['instanceState'],
//     instanceType: ['instanceType'],
//     launchTime: ['launchTime'],
//     networkInterfaces: [{
//       ipv6Addresses: [ipv6Addresses],
//       networkInterfaceId: ['networkInterfaceId'],
//       privateDnsName: ['privateDnsName'],
//       privateIpAddress: ['privateIpAddress'],
//       privateIpAddresses: [{
//         privateDnsName: ['privateDnsName'],
//         privateIpAddress: ['privateIpAddress'],
//       }],
//       publicDnsName: ['publicDnsName'],
//       publicIp: ['publicIp'],
//       securityGroups: [{
//         groupId: ['groupId'],
//         groupName: ['groupName'],
//       }],
//       subnetId: ['subnetId'],
//       vpcId: ['vpcId'],
//     }],
//     outpostArn: ['outpostArn'],
//     platform: ['platform'],
//     productCodes: [{
//       productCodeId: ['productCodeId'],
//       productCodeType: ['productCodeType'],
//     }],
//     tags: [{
//       key: ['key'],
//       value: ['value'],
//     }],
//   };
//
// Experimental.
type GuardDutyFinding_InstanceDetails struct {
	// availabilityZone property.
	//
	// Specify an array of string values to match this event if the actual value of availabilityZone is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	AvailabilityZone *[]*string `field:"optional" json:"availabilityZone" yaml:"availabilityZone"`
	// iamInstanceProfile property.
	//
	// Specify an array of string values to match this event if the actual value of iamInstanceProfile is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	IamInstanceProfile *GuardDutyFinding_IamInstanceProfile `field:"optional" json:"iamInstanceProfile" yaml:"iamInstanceProfile"`
	// imageDescription property.
	//
	// Specify an array of string values to match this event if the actual value of imageDescription is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	ImageDescription *[]*string `field:"optional" json:"imageDescription" yaml:"imageDescription"`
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
	// Default: - Do not filter on this field.
	//
	// Experimental.
	InstanceId *[]*string `field:"optional" json:"instanceId" yaml:"instanceId"`
	// instanceState property.
	//
	// Specify an array of string values to match this event if the actual value of instanceState is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	InstanceState *[]*string `field:"optional" json:"instanceState" yaml:"instanceState"`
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
	// networkInterfaces property.
	//
	// Specify an array of string values to match this event if the actual value of networkInterfaces is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	NetworkInterfaces *[]*GuardDutyFinding_InstanceDetailsItem `field:"optional" json:"networkInterfaces" yaml:"networkInterfaces"`
	// outpostArn property.
	//
	// Specify an array of string values to match this event if the actual value of outpostArn is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	OutpostArn *[]*string `field:"optional" json:"outpostArn" yaml:"outpostArn"`
	// platform property.
	//
	// Specify an array of string values to match this event if the actual value of platform is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	Platform *[]*string `field:"optional" json:"platform" yaml:"platform"`
	// productCodes property.
	//
	// Specify an array of string values to match this event if the actual value of productCodes is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	ProductCodes *[]*GuardDutyFinding_InstanceDetailsItem1 `field:"optional" json:"productCodes" yaml:"productCodes"`
	// tags property.
	//
	// Specify an array of string values to match this event if the actual value of tags is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	Tags *[]*GuardDutyFinding_EcsClusterDetailsItem `field:"optional" json:"tags" yaml:"tags"`
}

