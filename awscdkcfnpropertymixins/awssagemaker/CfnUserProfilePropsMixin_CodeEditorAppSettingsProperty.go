package awssagemaker


// The Code Editor application settings.
//
// For more information about Code Editor, see [Get started with Code Editor in Amazon SageMaker](https://docs.aws.amazon.com/sagemaker/latest/dg/code-editor.html) .
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { aws_sagemaker as sagemaker } from '@aws-cdk/cfn-property-mixins';
//   const codeEditorAppSettingsProperty: sagemaker.CfnUserProfilePropsMixin.CodeEditorAppSettingsProperty = {
//     appLifecycleManagement: {
//       idleSettings: {
//         idleTimeoutInMinutes: 123,
//         lifecycleManagement: 'lifecycleManagement',
//         maxIdleTimeoutInMinutes: 123,
//         minIdleTimeoutInMinutes: 123,
//       },
//     },
//     builtInLifecycleConfigArn: 'builtInLifecycleConfigArn',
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
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-sagemaker-userprofile-codeeditorappsettings.html
//
type CfnUserProfilePropsMixin_CodeEditorAppSettingsProperty struct {
	// Settings that are used to configure and manage the lifecycle of CodeEditor applications.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-sagemaker-userprofile-codeeditorappsettings.html#cfn-sagemaker-userprofile-codeeditorappsettings-applifecyclemanagement
	//
	AppLifecycleManagement interface{} `field:"optional" json:"appLifecycleManagement" yaml:"appLifecycleManagement"`
	// The lifecycle configuration that runs before the default lifecycle configuration.
	//
	// It can override changes made in the default lifecycle configuration.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-sagemaker-userprofile-codeeditorappsettings.html#cfn-sagemaker-userprofile-codeeditorappsettings-builtinlifecycleconfigarn
	//
	BuiltInLifecycleConfigArn *string `field:"optional" json:"builtInLifecycleConfigArn" yaml:"builtInLifecycleConfigArn"`
	// A list of custom SageMaker images that are configured to run as a Code Editor app.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-sagemaker-userprofile-codeeditorappsettings.html#cfn-sagemaker-userprofile-codeeditorappsettings-customimages
	//
	CustomImages interface{} `field:"optional" json:"customImages" yaml:"customImages"`
	// The default instance type and the Amazon Resource Name (ARN) of the default SageMaker image used by the Code Editor app.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-sagemaker-userprofile-codeeditorappsettings.html#cfn-sagemaker-userprofile-codeeditorappsettings-defaultresourcespec
	//
	DefaultResourceSpec interface{} `field:"optional" json:"defaultResourceSpec" yaml:"defaultResourceSpec"`
	// The Amazon Resource Name (ARN) of the Code Editor application lifecycle configuration.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-sagemaker-userprofile-codeeditorappsettings.html#cfn-sagemaker-userprofile-codeeditorappsettings-lifecycleconfigarns
	//
	LifecycleConfigArns *[]*string `field:"optional" json:"lifecycleConfigArns" yaml:"lifecycleConfigArns"`
}

