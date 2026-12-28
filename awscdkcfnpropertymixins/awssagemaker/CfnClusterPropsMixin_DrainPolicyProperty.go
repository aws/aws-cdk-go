package awssagemaker


// Specifies how pods are evicted from an instance before it is patched with the DrainFirst strategy.
//
// Valid only when PatchingStrategy is DrainFirst.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { aws_sagemaker as sagemaker } from '@aws-cdk/cfn-property-mixins';
//   const drainPolicyProperty: sagemaker.CfnClusterPropsMixin.DrainPolicyProperty = {
//     drainTimeoutInSeconds: 123,
//     onDrainTimeout: 'onDrainTimeout',
//   };
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-sagemaker-cluster-drainpolicy.html
//
type CfnClusterPropsMixin_DrainPolicyProperty struct {
	// The maximum time, in seconds, to wait for the pods on an instance to drain.
	//
	// The default is 3600 (1 hour).
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-sagemaker-cluster-drainpolicy.html#cfn-sagemaker-cluster-drainpolicy-draintimeoutinseconds
	//
	DrainTimeoutInSeconds *float64 `field:"optional" json:"drainTimeoutInSeconds" yaml:"drainTimeoutInSeconds"`
	// The action to take if the pods on an instance don't drain within DrainTimeoutInSeconds.
	//
	// Skip leaves the instance on the previous AMI version. Force deletes the remaining pods without respecting Pod Disruption Budgets, and then patches the instance. The default is Skip.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-sagemaker-cluster-drainpolicy.html#cfn-sagemaker-cluster-drainpolicy-ondraintimeout
	//
	OnDrainTimeout *string `field:"optional" json:"onDrainTimeout" yaml:"onDrainTimeout"`
}

