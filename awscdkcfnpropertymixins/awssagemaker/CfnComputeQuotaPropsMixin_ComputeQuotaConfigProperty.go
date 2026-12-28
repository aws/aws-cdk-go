package awssagemaker


// Compute allocation rules: per-resource quotas, idle-borrowing strategy, and team-task preemption policy.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { aws_sagemaker as sagemaker } from '@aws-cdk/cfn-property-mixins';
//   const computeQuotaConfigProperty: sagemaker.CfnComputeQuotaPropsMixin.ComputeQuotaConfigProperty = {
//     computeQuotaResources: [{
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
//     preemptTeamTasks: 'preemptTeamTasks',
//     resourceSharingConfig: {
//       absoluteBorrowLimits: [{
//         acceleratorPartition: {
//           count: 123,
//           type: 'type',
//         },
//         accelerators: 123,
//         count: 123,
//         instanceType: 'instanceType',
//         memoryInGiB: 123,
//         vCpu: 123,
//       }],
//       borrowLimit: 123,
//       strategy: 'strategy',
//     },
//   };
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-sagemaker-computequota-computequotaconfig.html
//
type CfnComputeQuotaPropsMixin_ComputeQuotaConfigProperty struct {
	// Per-instance-type compute quotas for the team.
	//
	// When VCpu / MemoryInGiB / Accelerators are partially specified, SageMaker auto-fills the remaining fields ratio-proportionally to the underlying instance — Read may return values the customer did not supply (drift may flag this).
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-sagemaker-computequota-computequotaconfig.html#cfn-sagemaker-computequota-computequotaconfig-computequotaresources
	//
	ComputeQuotaResources interface{} `field:"optional" json:"computeQuotaResources" yaml:"computeQuotaResources"`
	// Team-task preemption policy.
	//
	// Defaults service-side to 'LowerPriority' when omitted on Create.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-sagemaker-computequota-computequotaconfig.html#cfn-sagemaker-computequota-computequotaconfig-preemptteamtasks
	//
	PreemptTeamTasks *string `field:"optional" json:"preemptTeamTasks" yaml:"preemptTeamTasks"`
	// Idle-resource-sharing strategy for this team's quota.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-sagemaker-computequota-computequotaconfig.html#cfn-sagemaker-computequota-computequotaconfig-resourcesharingconfig
	//
	ResourceSharingConfig interface{} `field:"optional" json:"resourceSharingConfig" yaml:"resourceSharingConfig"`
}

