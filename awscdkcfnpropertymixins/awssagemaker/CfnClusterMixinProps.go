package awssagemaker

import (
	"github.com/aws/aws-cdk-go/awscdk/v2"
)

// Properties for CfnClusterPropsMixin.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { aws_sagemaker as sagemaker } from '@aws-cdk/cfn-property-mixins';
//
//   declare const onDemand: any;
//   declare const spot: any;
//   const cfnClusterMixinProps: sagemaker.CfnClusterMixinProps = {
//     autoScaling: {
//       autoScalerType: 'autoScalerType',
//       mode: 'mode',
//     },
//     clusterName: 'clusterName',
//     clusterRole: 'clusterRole',
//     instanceGroups: [{
//       autoPatchConfig: {
//         deploymentConfig: {
//           autoRollbackConfiguration: [{
//             alarmName: 'alarmName',
//           }],
//           rollingUpdatePolicy: {
//             maximumBatchSize: {
//               type: 'type',
//               value: 123,
//             },
//             rollbackMaximumBatchSize: {
//               type: 'type',
//               value: 123,
//             },
//           },
//           waitIntervalInSeconds: 123,
//         },
//         drainPolicy: {
//           drainTimeoutInSeconds: 123,
//           onDrainTimeout: 'onDrainTimeout',
//         },
//         idleWaitWindowInSeconds: 123,
//         patchingStrategy: 'patchingStrategy',
//         patchSchedule: {
//           nextPatchDate: 'nextPatchDate',
//         },
//       },
//       capacityRequirements: {
//         onDemand: onDemand,
//         spot: spot,
//       },
//       currentCount: 123,
//       deploymentConfig: {
//         autoRollbackConfiguration: [{
//           alarmName: 'alarmName',
//         }],
//         rollingUpdatePolicy: {
//           maximumBatchSize: {
//             type: 'type',
//             value: 123,
//           },
//           rollbackMaximumBatchSize: {
//             type: 'type',
//             value: 123,
//           },
//         },
//         waitIntervalInSeconds: 123,
//       },
//       executionRole: 'executionRole',
//       imageId: 'imageId',
//       imageReleaseVersion: 'imageReleaseVersion',
//       instanceCount: 123,
//       instanceGroupName: 'instanceGroupName',
//       instanceRequirements: {
//         instanceTypes: ['instanceTypes'],
//       },
//       instanceStorageConfigs: [{
//         ebsVolumeConfig: {
//           rootVolume: false,
//           volumeKmsKeyId: 'volumeKmsKeyId',
//           volumeSizeInGb: 123,
//         },
//         fsxLustreConfig: {
//           dnsName: 'dnsName',
//           mountName: 'mountName',
//           mountPath: 'mountPath',
//         },
//         fsxOpenZfsConfig: {
//           dnsName: 'dnsName',
//           mountPath: 'mountPath',
//         },
//       }],
//       instanceType: 'instanceType',
//       kubernetesConfig: {
//         labels: {
//           labelsKey: 'labels',
//         },
//         taints: [{
//           effect: 'effect',
//           key: 'key',
//           value: 'value',
//         }],
//       },
//       lifeCycleConfig: {
//         onCreate: 'onCreate',
//         onInitComplete: 'onInitComplete',
//         sourceS3Uri: 'sourceS3Uri',
//       },
//       minInstanceCount: 123,
//       networkInterface: {
//         interfaceType: 'interfaceType',
//       },
//       onStartDeepHealthChecks: ['onStartDeepHealthChecks'],
//       overrideVpcConfig: {
//         securityGroupIds: ['securityGroupIds'],
//         subnets: ['subnets'],
//       },
//       scheduledUpdateConfig: {
//         deploymentConfig: {
//           autoRollbackConfiguration: [{
//             alarmName: 'alarmName',
//           }],
//           rollingUpdatePolicy: {
//             maximumBatchSize: {
//               type: 'type',
//               value: 123,
//             },
//             rollbackMaximumBatchSize: {
//               type: 'type',
//               value: 123,
//             },
//           },
//           waitIntervalInSeconds: 123,
//         },
//         scheduleExpression: 'scheduleExpression',
//       },
//       slurmConfig: {
//         nodeType: 'nodeType',
//         partitionNames: ['partitionNames'],
//       },
//       threadsPerCore: 123,
//       trainingPlanArn: 'trainingPlanArn',
//     }],
//     nodeProvisioningMode: 'nodeProvisioningMode',
//     nodeRecovery: 'nodeRecovery',
//     orchestrator: {
//       eks: {
//         clusterArn: 'clusterArn',
//       },
//       slurm: {
//         accountingDatabase: {
//           endpoint: 'endpoint',
//           name: 'name',
//           port: 123,
//           secretArn: 'secretArn',
//         },
//         slurmConfigStrategy: 'slurmConfigStrategy',
//       },
//     },
//     restrictedInstanceGroups: [{
//       currentCount: 123,
//       environmentConfig: {
//         fSxLustreConfig: {
//           perUnitStorageThroughput: 123,
//           sizeInGiB: 123,
//         },
//       },
//       executionRole: 'executionRole',
//       instanceCount: 123,
//       instanceGroupName: 'instanceGroupName',
//       instanceStorageConfigs: [{
//         ebsVolumeConfig: {
//           rootVolume: false,
//           volumeKmsKeyId: 'volumeKmsKeyId',
//           volumeSizeInGb: 123,
//         },
//         fsxLustreConfig: {
//           dnsName: 'dnsName',
//           mountName: 'mountName',
//           mountPath: 'mountPath',
//         },
//         fsxOpenZfsConfig: {
//           dnsName: 'dnsName',
//           mountPath: 'mountPath',
//         },
//       }],
//       instanceType: 'instanceType',
//       onStartDeepHealthChecks: ['onStartDeepHealthChecks'],
//       overrideVpcConfig: {
//         securityGroupIds: ['securityGroupIds'],
//         subnets: ['subnets'],
//       },
//       threadsPerCore: 123,
//       trainingPlanArn: 'trainingPlanArn',
//     }],
//     restrictedInstanceGroupsConfig: {
//       sharedEnvironmentConfig: {
//         fSxLustreConfig: {
//           perUnitStorageThroughput: 123,
//           sizeInGiB: 123,
//         },
//         fSxLustreDeletionPolicy: 'fSxLustreDeletionPolicy',
//       },
//     },
//     tags: [{
//       key: 'key',
//       value: 'value',
//     }],
//     tieredStorageConfig: {
//       instanceMemoryAllocationPercentage: 123,
//       mode: 'mode',
//     },
//     vpcConfig: {
//       securityGroupIds: ['securityGroupIds'],
//       subnets: ['subnets'],
//     },
//   };
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-sagemaker-cluster.html
//
type CfnClusterMixinProps struct {
	// Configuration for cluster auto-scaling.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-sagemaker-cluster.html#cfn-sagemaker-cluster-autoscaling
	//
	AutoScaling interface{} `field:"optional" json:"autoScaling" yaml:"autoScaling"`
	// The name of the SageMaker HyperPod cluster.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-sagemaker-cluster.html#cfn-sagemaker-cluster-clustername
	//
	ClusterName *string `field:"optional" json:"clusterName" yaml:"clusterName"`
	// The cluster role for the autoscaler to assume.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-sagemaker-cluster.html#cfn-sagemaker-cluster-clusterrole
	//
	ClusterRole *string `field:"optional" json:"clusterRole" yaml:"clusterRole"`
	// The instance groups of the SageMaker HyperPod cluster.
	//
	// To delete an instance group, remove it from the array.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-sagemaker-cluster.html#cfn-sagemaker-cluster-instancegroups
	//
	InstanceGroups interface{} `field:"optional" json:"instanceGroups" yaml:"instanceGroups"`
	// Determines the scaling strategy for the SageMaker HyperPod cluster.
	//
	// When set to 'Continuous', enables continuous scaling which dynamically manages node provisioning. If the parameter is omitted, uses the standard scaling approach in previous release.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-sagemaker-cluster.html#cfn-sagemaker-cluster-nodeprovisioningmode
	//
	NodeProvisioningMode *string `field:"optional" json:"nodeProvisioningMode" yaml:"nodeProvisioningMode"`
	// Specifies whether to enable or disable the automatic node recovery feature of SageMaker HyperPod.
	//
	// Available values are `Automatic` for enabling and `None` for disabling.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-sagemaker-cluster.html#cfn-sagemaker-cluster-noderecovery
	//
	NodeRecovery *string `field:"optional" json:"nodeRecovery" yaml:"nodeRecovery"`
	// The orchestrator type for the SageMaker HyperPod cluster.
	//
	// Currently, `'eks'` is the only available option.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-sagemaker-cluster.html#cfn-sagemaker-cluster-orchestrator
	//
	Orchestrator interface{} `field:"optional" json:"orchestrator" yaml:"orchestrator"`
	// The restricted instance groups of the SageMaker HyperPod cluster.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-sagemaker-cluster.html#cfn-sagemaker-cluster-restrictedinstancegroups
	//
	RestrictedInstanceGroups interface{} `field:"optional" json:"restrictedInstanceGroups" yaml:"restrictedInstanceGroups"`
	// The cluster-level configuration for restricted instance groups, including shared environment settings for inter-RIG communication and FSx Lustre sharing.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-sagemaker-cluster.html#cfn-sagemaker-cluster-restrictedinstancegroupsconfig
	//
	RestrictedInstanceGroupsConfig interface{} `field:"optional" json:"restrictedInstanceGroupsConfig" yaml:"restrictedInstanceGroupsConfig"`
	// A tag object that consists of a key and an optional value, used to manage metadata for SageMaker AWS resources.
	//
	// You can add tags to notebook instances, training jobs, hyperparameter tuning jobs, batch transform jobs, models, labeling jobs, work teams, endpoint configurations, and endpoints. For more information on adding tags to SageMaker resources, see [AddTags](https://docs.aws.amazon.com/sagemaker/latest/APIReference/API_AddTags.html) .
	//
	// For more information on adding metadata to your AWS resources with tagging, see [Tagging AWS resources](https://docs.aws.amazon.com/general/latest/gr/aws_tagging.html) . For advice on best practices for managing AWS resources with tagging, see [Tagging Best Practices: Implement an Effective AWS Resource Tagging Strategy](https://docs.aws.amazon.com/https://d1.awsstatic.com/whitepapers/aws-tagging-best-practices.pdf) .
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-sagemaker-cluster.html#cfn-sagemaker-cluster-tags
	//
	Tags *[]*awscdk.CfnTag `field:"optional" json:"tags" yaml:"tags"`
	// Configuration for tiered storage in the SageMaker HyperPod cluster.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-sagemaker-cluster.html#cfn-sagemaker-cluster-tieredstorageconfig
	//
	TieredStorageConfig interface{} `field:"optional" json:"tieredStorageConfig" yaml:"tieredStorageConfig"`
	// Specifies an Amazon Virtual Private Cloud (VPC) that your SageMaker jobs, hosted models, and compute resources have access to.
	//
	// You can control access to and from your resources by configuring a VPC. For more information, see [Give SageMaker Access to Resources in your Amazon VPC](https://docs.aws.amazon.com/sagemaker/latest/dg/infrastructure-give-access.html) .
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-sagemaker-cluster.html#cfn-sagemaker-cluster-vpcconfig
	//
	VpcConfig interface{} `field:"optional" json:"vpcConfig" yaml:"vpcConfig"`
}

