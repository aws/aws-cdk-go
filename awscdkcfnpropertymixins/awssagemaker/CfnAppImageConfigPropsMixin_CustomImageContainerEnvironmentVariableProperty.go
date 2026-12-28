package awssagemaker


// The environment variables to set in the container.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { aws_sagemaker as sagemaker } from '@aws-cdk/cfn-property-mixins';
//   const customImageContainerEnvironmentVariableProperty: sagemaker.CfnAppImageConfigPropsMixin.CustomImageContainerEnvironmentVariableProperty = {
//     key: 'key',
//     value: 'value',
//   };
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-sagemaker-appimageconfig-customimagecontainerenvironmentvariable.html
//
type CfnAppImageConfigPropsMixin_CustomImageContainerEnvironmentVariableProperty struct {
	// The key that identifies a container environment variable.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-sagemaker-appimageconfig-customimagecontainerenvironmentvariable.html#cfn-sagemaker-appimageconfig-customimagecontainerenvironmentvariable-key
	//
	Key *string `field:"optional" json:"key" yaml:"key"`
	// The value of the container environment variable.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-sagemaker-appimageconfig-customimagecontainerenvironmentvariable.html#cfn-sagemaker-appimageconfig-customimagecontainerenvironmentvariable-value
	//
	Value *string `field:"optional" json:"value" yaml:"value"`
}

