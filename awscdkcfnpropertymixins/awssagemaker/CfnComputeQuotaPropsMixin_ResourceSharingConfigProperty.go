package awssagemaker


// Idle-resource-sharing strategy for this team's quota.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { aws_sagemaker as sagemaker } from '@aws-cdk/cfn-property-mixins';
//   const resourceSharingConfigProperty: sagemaker.CfnComputeQuotaPropsMixin.ResourceSharingConfigProperty = {
//     absoluteBorrowLimits: [{
//       acceleratorPartition: {
//         count: 123,
//         type: 'type',
//       },
//       accelerators: 123,
//       count: 123,
//       instanceType: 'instanceType',
//       memoryInGiB: 123,
//       vCpu: 123,
//     }],
//     borrowLimit: 123,
//     strategy: 'strategy',
//   };
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-sagemaker-computequota-resourcesharingconfig.html
//
type CfnComputeQuotaPropsMixin_ResourceSharingConfigProperty struct {
	// Per-instance-type absolute caps on resources this team can borrow.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-sagemaker-computequota-resourcesharingconfig.html#cfn-sagemaker-computequota-resourcesharingconfig-absoluteborrowlimits
	//
	AbsoluteBorrowLimits interface{} `field:"optional" json:"absoluteBorrowLimits" yaml:"absoluteBorrowLimits"`
	// Maximum percentage of the team's idle quota that can be borrowed by other teams.
	//
	// Smithy admits 0..10000; in practice the service-documented operational range is 1..500. Defaults service-side to 50 when omitted on Create.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-sagemaker-computequota-resourcesharingconfig.html#cfn-sagemaker-computequota-resourcesharingconfig-borrowlimit
	//
	BorrowLimit *float64 `field:"optional" json:"borrowLimit" yaml:"borrowLimit"`
	// How this team participates in idle-resource sharing.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-sagemaker-computequota-resourcesharingconfig.html#cfn-sagemaker-computequota-resourcesharingconfig-strategy
	//
	Strategy *string `field:"optional" json:"strategy" yaml:"strategy"`
}

