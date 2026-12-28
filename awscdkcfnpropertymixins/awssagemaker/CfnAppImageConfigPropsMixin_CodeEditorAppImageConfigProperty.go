package awssagemaker


// The configuration for the file system and kernels in a SageMaker image running as a Code Editor app.
//
// The `FileSystemConfig` object is not supported.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { aws_sagemaker as sagemaker } from '@aws-cdk/cfn-property-mixins';
//   const codeEditorAppImageConfigProperty: sagemaker.CfnAppImageConfigPropsMixin.CodeEditorAppImageConfigProperty = {
//     containerConfig: {
//       containerArguments: ['containerArguments'],
//       containerEntrypoint: ['containerEntrypoint'],
//       containerEnvironmentVariables: [{
//         key: 'key',
//         value: 'value',
//       }],
//     },
//   };
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-sagemaker-appimageconfig-codeeditorappimageconfig.html
//
type CfnAppImageConfigPropsMixin_CodeEditorAppImageConfigProperty struct {
	// The container configuration for a SageMaker image.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-sagemaker-appimageconfig-codeeditorappimageconfig.html#cfn-sagemaker-appimageconfig-codeeditorappimageconfig-containerconfig
	//
	ContainerConfig interface{} `field:"optional" json:"containerConfig" yaml:"containerConfig"`
}

