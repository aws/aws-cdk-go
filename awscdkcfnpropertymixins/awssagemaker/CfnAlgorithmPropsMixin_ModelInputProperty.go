package awssagemaker


// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { aws_sagemaker as sagemaker } from '@aws-cdk/cfn-property-mixins';
//   const modelInputProperty: sagemaker.CfnAlgorithmPropsMixin.ModelInputProperty = {
//     dataInputConfig: 'dataInputConfig',
//   };
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-sagemaker-algorithm-modelinput.html
//
type CfnAlgorithmPropsMixin_ModelInputProperty struct {
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-sagemaker-algorithm-modelinput.html#cfn-sagemaker-algorithm-modelinput-datainputconfig
	//
	DataInputConfig *string `field:"optional" json:"dataInputConfig" yaml:"dataInputConfig"`
}

