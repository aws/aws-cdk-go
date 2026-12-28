package awssagemaker


// The benchmark tool configuration for an AI workload.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { aws_sagemaker as sagemaker } from '@aws-cdk/cfn-property-mixins';
//   const aIWorkloadConfigsProperty: sagemaker.CfnAIWorkloadConfigPropsMixin.AIWorkloadConfigsProperty = {
//     workloadSpec: {
//       inline: 'inline',
//     },
//   };
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-sagemaker-aiworkloadconfig-aiworkloadconfigs.html
//
type CfnAIWorkloadConfigPropsMixin_AIWorkloadConfigsProperty struct {
	// The workload specification for benchmark tool configuration.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-sagemaker-aiworkloadconfig-aiworkloadconfigs.html#cfn-sagemaker-aiworkloadconfig-aiworkloadconfigs-workloadspec
	//
	WorkloadSpec interface{} `field:"optional" json:"workloadSpec" yaml:"workloadSpec"`
}

