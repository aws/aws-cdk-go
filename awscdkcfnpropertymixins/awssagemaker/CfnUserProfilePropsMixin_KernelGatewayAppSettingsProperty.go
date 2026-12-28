package awssagemaker


// The KernelGateway app settings.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { aws_sagemaker as sagemaker } from '@aws-cdk/cfn-property-mixins';
//   const kernelGatewayAppSettingsProperty: sagemaker.CfnUserProfilePropsMixin.KernelGatewayAppSettingsProperty = {
//     customImages: [{
//       appImageConfigName: 'appImageConfigName',
//       imageName: 'imageName',
//       imageVersionNumber: 123,
//     }],
//     defaultResourceSpec: {
//       instanceType: 'instanceType',
//       lifecycleConfigArn: 'lifecycleConfigArn',
//       sageMakerImageArn: 'sageMakerImageArn',
//       sageMakerImageVersionArn: 'sageMakerImageVersionArn',
//       trainingPlanArn: 'trainingPlanArn',
//     },
//     lifecycleConfigArns: ['lifecycleConfigArns'],
//   };
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-sagemaker-userprofile-kernelgatewayappsettings.html
//
type CfnUserProfilePropsMixin_KernelGatewayAppSettingsProperty struct {
	// A list of custom SageMaker AI images that are configured to run as a KernelGateway app.
	//
	// The maximum number of custom images are as follows.
	//
	// - On a domain level: 200
	// - On a space level: 5
	// - On a user profile level: 5.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-sagemaker-userprofile-kernelgatewayappsettings.html#cfn-sagemaker-userprofile-kernelgatewayappsettings-customimages
	//
	CustomImages interface{} `field:"optional" json:"customImages" yaml:"customImages"`
	// The default instance type and the Amazon Resource Name (ARN) of the default SageMaker AI image used by the KernelGateway app.
	//
	// > The Amazon SageMaker AI Studio UI does not use the default instance type value set here. The default instance type set here is used when Apps are created using the AWS CLI or CloudFormation and the instance type parameter value is not passed.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-sagemaker-userprofile-kernelgatewayappsettings.html#cfn-sagemaker-userprofile-kernelgatewayappsettings-defaultresourcespec
	//
	DefaultResourceSpec interface{} `field:"optional" json:"defaultResourceSpec" yaml:"defaultResourceSpec"`
	// The Amazon Resource Name (ARN) of the Lifecycle Configurations attached to the the user profile or domain.
	//
	// > To remove a Lifecycle Config, you must set `LifecycleConfigArns` to an empty list.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-sagemaker-userprofile-kernelgatewayappsettings.html#cfn-sagemaker-userprofile-kernelgatewayappsettings-lifecycleconfigarns
	//
	LifecycleConfigArns *[]*string `field:"optional" json:"lifecycleConfigArns" yaml:"lifecycleConfigArns"`
}

