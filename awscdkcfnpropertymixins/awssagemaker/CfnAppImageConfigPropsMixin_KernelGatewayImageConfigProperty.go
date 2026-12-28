package awssagemaker


// The configuration for the file system and kernels in a SageMaker AI image running as a KernelGateway app.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { aws_sagemaker as sagemaker } from '@aws-cdk/cfn-property-mixins';
//   const kernelGatewayImageConfigProperty: sagemaker.CfnAppImageConfigPropsMixin.KernelGatewayImageConfigProperty = {
//     fileSystemConfig: {
//       defaultGid: 123,
//       defaultUid: 123,
//       mountPath: 'mountPath',
//     },
//     kernelSpecs: [{
//       displayName: 'displayName',
//       name: 'name',
//     }],
//   };
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-sagemaker-appimageconfig-kernelgatewayimageconfig.html
//
type CfnAppImageConfigPropsMixin_KernelGatewayImageConfigProperty struct {
	// The Amazon Elastic File System storage configuration for a SageMaker AI image.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-sagemaker-appimageconfig-kernelgatewayimageconfig.html#cfn-sagemaker-appimageconfig-kernelgatewayimageconfig-filesystemconfig
	//
	FileSystemConfig interface{} `field:"optional" json:"fileSystemConfig" yaml:"fileSystemConfig"`
	// The specification of the Jupyter kernels in the image.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-sagemaker-appimageconfig-kernelgatewayimageconfig.html#cfn-sagemaker-appimageconfig-kernelgatewayimageconfig-kernelspecs
	//
	KernelSpecs interface{} `field:"optional" json:"kernelSpecs" yaml:"kernelSpecs"`
}

