package awssagemaker


// The configuration of `ShadowMode` inference experiment type, which specifies a production variant to take all the inference requests, and a shadow variant to which Amazon SageMaker replicates a percentage of the inference requests.
//
// For the shadow variant it also specifies the percentage of requests that Amazon SageMaker replicates.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { aws_sagemaker as sagemaker } from '@aws-cdk/cfn-property-mixins';
//   const shadowModeConfigProperty: sagemaker.CfnInferenceExperimentPropsMixin.ShadowModeConfigProperty = {
//     shadowModelVariants: [{
//       samplingPercentage: 123,
//       shadowModelVariantName: 'shadowModelVariantName',
//     }],
//     sourceModelVariantName: 'sourceModelVariantName',
//   };
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-sagemaker-inferenceexperiment-shadowmodeconfig.html
//
type CfnInferenceExperimentPropsMixin_ShadowModeConfigProperty struct {
	// List of shadow variant configurations.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-sagemaker-inferenceexperiment-shadowmodeconfig.html#cfn-sagemaker-inferenceexperiment-shadowmodeconfig-shadowmodelvariants
	//
	ShadowModelVariants interface{} `field:"optional" json:"shadowModelVariants" yaml:"shadowModelVariants"`
	// The name of the production variant, which takes all the inference requests.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-sagemaker-inferenceexperiment-shadowmodeconfig.html#cfn-sagemaker-inferenceexperiment-shadowmodeconfig-sourcemodelvariantname
	//
	SourceModelVariantName *string `field:"optional" json:"sourceModelVariantName" yaml:"sourceModelVariantName"`
}

