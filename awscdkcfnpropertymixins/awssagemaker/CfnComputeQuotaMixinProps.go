package awssagemaker

import (
	"github.com/aws/aws-cdk-go/awscdk/v2"
)

// Properties for CfnComputeQuotaPropsMixin.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { aws_sagemaker as sagemaker } from '@aws-cdk/cfn-property-mixins';
//   const cfnComputeQuotaMixinProps: sagemaker.CfnComputeQuotaMixinProps = {
//     activationState: 'activationState',
//     clusterArn: 'clusterArn',
//     computeQuotaConfig: {
//       computeQuotaResources: [{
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
//       preemptTeamTasks: 'preemptTeamTasks',
//       resourceSharingConfig: {
//         absoluteBorrowLimits: [{
//           acceleratorPartition: {
//             count: 123,
//             type: 'type',
//           },
//           accelerators: 123,
//           count: 123,
//           instanceType: 'instanceType',
//           memoryInGiB: 123,
//           vCpu: 123,
//         }],
//         borrowLimit: 123,
//         strategy: 'strategy',
//       },
//     },
//     computeQuotaTarget: {
//       fairShareWeight: 123,
//       teamName: 'teamName',
//     },
//     description: 'description',
//     name: 'name',
//     tags: [{
//       key: 'key',
//       value: 'value',
//     }],
//   };
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-sagemaker-computequota.html
//
type CfnComputeQuotaMixinProps struct {
	// Whether the compute allocation rule is active.
	//
	// Defaults service-side to 'Enabled' when omitted on Create.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-sagemaker-computequota.html#cfn-sagemaker-computequota-activationstate
	//
	ActivationState *string `field:"optional" json:"activationState" yaml:"activationState"`
	// The ARN of the EKS-orchestrated SageMaker HyperPod cluster the compute allocation definition is bound to.
	//
	// Slurm-orchestrated clusters are rejected by the service.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-sagemaker-computequota.html#cfn-sagemaker-computequota-clusterarn
	//
	ClusterArn *string `field:"optional" json:"clusterArn" yaml:"clusterArn"`
	// Compute allocation rules: per-resource quotas, idle-borrowing strategy, and team-task preemption policy.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-sagemaker-computequota.html#cfn-sagemaker-computequota-computequotaconfig
	//
	ComputeQuotaConfig interface{} `field:"optional" json:"computeQuotaConfig" yaml:"computeQuotaConfig"`
	// The team this compute allocation rule applies to.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-sagemaker-computequota.html#cfn-sagemaker-computequota-computequotatarget
	//
	ComputeQuotaTarget interface{} `field:"optional" json:"computeQuotaTarget" yaml:"computeQuotaTarget"`
	// A free-form description of the compute allocation definition.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-sagemaker-computequota.html#cfn-sagemaker-computequota-description
	//
	Description *string `field:"optional" json:"description" yaml:"description"`
	// The name of the compute allocation definition.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-sagemaker-computequota.html#cfn-sagemaker-computequota-name
	//
	Name *string `field:"optional" json:"name" yaml:"name"`
	// Tags to associate with the compute allocation definition.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-sagemaker-computequota.html#cfn-sagemaker-computequota-tags
	//
	Tags *[]*awscdk.CfnTag `field:"optional" json:"tags" yaml:"tags"`
}

