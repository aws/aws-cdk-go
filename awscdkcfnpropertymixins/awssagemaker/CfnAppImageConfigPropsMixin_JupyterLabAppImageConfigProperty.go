package awssagemaker


// The configuration for the file system and kernels in a SageMaker AI image running as a JupyterLab app.
//
// The `FileSystemConfig` object is not supported.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { aws_sagemaker as sagemaker } from '@aws-cdk/cfn-property-mixins';
//   const jupyterLabAppImageConfigProperty: sagemaker.CfnAppImageConfigPropsMixin.JupyterLabAppImageConfigProperty = {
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
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-sagemaker-appimageconfig-jupyterlabappimageconfig.html
//
type CfnAppImageConfigPropsMixin_JupyterLabAppImageConfigProperty struct {
	// The configuration used to run the application image container.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-sagemaker-appimageconfig-jupyterlabappimageconfig.html#cfn-sagemaker-appimageconfig-jupyterlabappimageconfig-containerconfig
	//
	ContainerConfig interface{} `field:"optional" json:"containerConfig" yaml:"containerConfig"`
}

