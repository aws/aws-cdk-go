package previewawsguarddutyevents


// Type definition for Resource.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { events as guardduty_events } from '@aws-cdk/mixins-preview/aws-guardduty';
//
//   declare const ipv6Addresses: any;
//   const resource: guardduty_events.GuardDutyFinding.Resource = {
//     accessKeyDetails: {
//       accessKeyId: ['accessKeyId'],
//       principalId: ['principalId'],
//       userName: ['userName'],
//       userType: ['userType'],
//     },
//     containerDetails: {
//       id: ['id'],
//       image: ['image'],
//       name: ['name'],
//     },
//     ebsVolumeDetails: {
//       scannedVolumeDetails: [{
//         deviceName: ['deviceName'],
//         encryptionType: ['encryptionType'],
//         kmsKeyArn: ['kmsKeyArn'],
//         snapshotArn: ['snapshotArn'],
//         volumeArn: ['volumeArn'],
//         volumeSizeInGb: ['volumeSizeInGb'],
//         volumeType: ['volumeType'],
//       }],
//       skippedVolumeDetails: ['skippedVolumeDetails'],
//     },
//     ecsClusterDetails: {
//       arn: ['arn'],
//       name: ['name'],
//       status: ['status'],
//       tags: [{
//         key: ['key'],
//         value: ['value'],
//       }],
//       taskDetails: {
//         arn: ['arn'],
//         containers: [{
//           image: ['image'],
//           name: ['name'],
//         }],
//         createdAt: ['createdAt'],
//         definitionArn: ['definitionArn'],
//         startedAt: ['startedAt'],
//         startedBy: ['startedBy'],
//         version: ['version'],
//       },
//     },
//     eksClusterDetails: {
//       arn: ['arn'],
//       createdAt: ['createdAt'],
//       name: ['name'],
//       status: ['status'],
//       tags: [{
//         key: ['key'],
//         value: ['value'],
//       }],
//       vpcId: ['vpcId'],
//     },
//     instanceDetails: {
//       availabilityZone: ['availabilityZone'],
//       iamInstanceProfile: {
//         arn: ['arn'],
//         id: ['id'],
//       },
//       imageDescription: ['imageDescription'],
//       imageId: ['imageId'],
//       instanceId: ['instanceId'],
//       instanceState: ['instanceState'],
//       instanceType: ['instanceType'],
//       launchTime: ['launchTime'],
//       networkInterfaces: [{
//         ipv6Addresses: [ipv6Addresses],
//         networkInterfaceId: ['networkInterfaceId'],
//         privateDnsName: ['privateDnsName'],
//         privateIpAddress: ['privateIpAddress'],
//         privateIpAddresses: [{
//           privateDnsName: ['privateDnsName'],
//           privateIpAddress: ['privateIpAddress'],
//         }],
//         publicDnsName: ['publicDnsName'],
//         publicIp: ['publicIp'],
//         securityGroups: [{
//           groupId: ['groupId'],
//           groupName: ['groupName'],
//         }],
//         subnetId: ['subnetId'],
//         vpcId: ['vpcId'],
//       }],
//       outpostArn: ['outpostArn'],
//       platform: ['platform'],
//       productCodes: [{
//         productCodeId: ['productCodeId'],
//         productCodeType: ['productCodeType'],
//       }],
//       tags: [{
//         key: ['key'],
//         value: ['value'],
//       }],
//     },
//     kubernetesDetails: {
//       kubernetesUserDetails: {
//         groups: ['groups'],
//         uid: ['uid'],
//         username: ['username'],
//       },
//       kubernetesWorkloadDetails: {
//         containers: [{
//           image: ['image'],
//           imagePrefix: ['imagePrefix'],
//           name: ['name'],
//           securityContext: {
//             privileged: ['privileged'],
//           },
//         }],
//         name: ['name'],
//         namespace: ['namespace'],
//         type: ['type'],
//         uid: ['uid'],
//       },
//     },
//     resourceType: ['resourceType'],
//     s3BucketDetails: [{
//       arn: ['arn'],
//       createdAt: ['createdAt'],
//       defaultServerSideEncryption: {
//         encryptionType: ['encryptionType'],
//         kmsMasterKeyArn: ['kmsMasterKeyArn'],
//       },
//       name: ['name'],
//       owner: {
//         id: ['id'],
//       },
//       publicAccess: {
//         effectivePermission: ['effectivePermission'],
//         permissionConfiguration: {
//           accountLevelPermissions: {
//             blockPublicAccess: {
//               blockPublicAcls: ['blockPublicAcls'],
//               blockPublicPolicy: ['blockPublicPolicy'],
//               ignorePublicAcls: ['ignorePublicAcls'],
//               restrictPublicBuckets: ['restrictPublicBuckets'],
//             },
//           },
//           bucketLevelPermissions: {
//             accessControlList: {
//               allowsPublicReadAccess: ['allowsPublicReadAccess'],
//               allowsPublicWriteAccess: ['allowsPublicWriteAccess'],
//             },
//             blockPublicAccess: {
//               blockPublicAcls: ['blockPublicAcls'],
//               blockPublicPolicy: ['blockPublicPolicy'],
//               ignorePublicAcls: ['ignorePublicAcls'],
//               restrictPublicBuckets: ['restrictPublicBuckets'],
//             },
//             bucketPolicy: {
//               allowsPublicReadAccess: ['allowsPublicReadAccess'],
//               allowsPublicWriteAccess: ['allowsPublicWriteAccess'],
//             },
//           },
//         },
//       },
//       tags: [{
//         key: ['key'],
//         value: ['value'],
//       }],
//       type: ['type'],
//     }],
//   };
//
// Experimental.
type GuardDutyFinding_Resource struct {
	// accessKeyDetails property.
	//
	// Specify an array of string values to match this event if the actual value of accessKeyDetails is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	AccessKeyDetails *GuardDutyFinding_AccessKeyDetails `field:"optional" json:"accessKeyDetails" yaml:"accessKeyDetails"`
	// containerDetails property.
	//
	// Specify an array of string values to match this event if the actual value of containerDetails is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	ContainerDetails *GuardDutyFinding_ContainerDetails `field:"optional" json:"containerDetails" yaml:"containerDetails"`
	// ebsVolumeDetails property.
	//
	// Specify an array of string values to match this event if the actual value of ebsVolumeDetails is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	EbsVolumeDetails *GuardDutyFinding_EbsVolumeDetails `field:"optional" json:"ebsVolumeDetails" yaml:"ebsVolumeDetails"`
	// ecsClusterDetails property.
	//
	// Specify an array of string values to match this event if the actual value of ecsClusterDetails is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	EcsClusterDetails *GuardDutyFinding_EcsClusterDetails `field:"optional" json:"ecsClusterDetails" yaml:"ecsClusterDetails"`
	// eksClusterDetails property.
	//
	// Specify an array of string values to match this event if the actual value of eksClusterDetails is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	EksClusterDetails *GuardDutyFinding_EksClusterDetails `field:"optional" json:"eksClusterDetails" yaml:"eksClusterDetails"`
	// instanceDetails property.
	//
	// Specify an array of string values to match this event if the actual value of instanceDetails is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	InstanceDetails *GuardDutyFinding_InstanceDetails `field:"optional" json:"instanceDetails" yaml:"instanceDetails"`
	// kubernetesDetails property.
	//
	// Specify an array of string values to match this event if the actual value of kubernetesDetails is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	KubernetesDetails *GuardDutyFinding_KubernetesDetails `field:"optional" json:"kubernetesDetails" yaml:"kubernetesDetails"`
	// resourceType property.
	//
	// Specify an array of string values to match this event if the actual value of resourceType is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	ResourceType *[]*string `field:"optional" json:"resourceType" yaml:"resourceType"`
	// s3BucketDetails property.
	//
	// Specify an array of string values to match this event if the actual value of s3BucketDetails is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	S3BucketDetails *[]*GuardDutyFinding_ResourceItem `field:"optional" json:"s3BucketDetails" yaml:"s3BucketDetails"`
}

