package awssagemaker


// The configuration for automatic patching of the instance group.
//
// Enables workload-aware, patch-level AMI updates.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { aws_sagemaker as sagemaker } from '@aws-cdk/cfn-property-mixins';
//   const autoPatchConfigProperty: sagemaker.CfnClusterPropsMixin.AutoPatchConfigProperty = {
//     deploymentConfig: {
//       autoRollbackConfiguration: [{
//         alarmName: 'alarmName',
//       }],
//       rollingUpdatePolicy: {
//         maximumBatchSize: {
//           type: 'type',
//           value: 123,
//         },
//         rollbackMaximumBatchSize: {
//           type: 'type',
//           value: 123,
//         },
//       },
//       waitIntervalInSeconds: 123,
//     },
//     drainPolicy: {
//       drainTimeoutInSeconds: 123,
//       onDrainTimeout: 'onDrainTimeout',
//     },
//     idleWaitWindowInSeconds: 123,
//     patchingStrategy: 'patchingStrategy',
//     patchSchedule: {
//       nextPatchDate: 'nextPatchDate',
//     },
//   };
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-sagemaker-cluster-autopatchconfig.html
//
type CfnClusterPropsMixin_AutoPatchConfigProperty struct {
	// The configuration to use when updating the AMI versions.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-sagemaker-cluster-autopatchconfig.html#cfn-sagemaker-cluster-autopatchconfig-deploymentconfig
	//
	DeploymentConfig interface{} `field:"optional" json:"deploymentConfig" yaml:"deploymentConfig"`
	// Specifies how pods are evicted from an instance before it is patched with the DrainFirst strategy.
	//
	// Valid only when PatchingStrategy is DrainFirst.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-sagemaker-cluster-autopatchconfig.html#cfn-sagemaker-cluster-autopatchconfig-drainpolicy
	//
	DrainPolicy interface{} `field:"optional" json:"drainPolicy" yaml:"drainPolicy"`
	// The maximum time, in seconds, that automatic patching waits for instances to become idle after a scheduled patch starts.
	//
	// Applies only to the WhenIdle and WhenAllIdle strategies. The default is 86400 (24 hours).
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-sagemaker-cluster-autopatchconfig.html#cfn-sagemaker-cluster-autopatchconfig-idlewaitwindowinseconds
	//
	IdleWaitWindowInSeconds *float64 `field:"optional" json:"idleWaitWindowInSeconds" yaml:"idleWaitWindowInSeconds"`
	// The patching strategy that determines when and how instances are patched.
	//
	// WhenIdle patches instances as they become idle. WhenAllIdle patches all instances when they are all idle. DrainFirst evicts the running pods and then patches instances in batches; it requires MaximumBatchSize in DeploymentConfig and is available only for clusters that use Amazon EKS as the orchestrator.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-sagemaker-cluster-autopatchconfig.html#cfn-sagemaker-cluster-autopatchconfig-patchingstrategy
	//
	PatchingStrategy *string `field:"optional" json:"patchingStrategy" yaml:"patchingStrategy"`
	// The schedule configuration for automatic patching.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-sagemaker-cluster-autopatchconfig.html#cfn-sagemaker-cluster-autopatchconfig-patchschedule
	//
	PatchSchedule interface{} `field:"optional" json:"patchSchedule" yaml:"patchSchedule"`
}

