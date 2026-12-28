package awssagemaker


// The application settings for a Code Editor space.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { aws_sagemaker as sagemaker } from '@aws-cdk/cfn-property-mixins';
//   const spaceCodeEditorAppSettingsProperty: sagemaker.CfnSpacePropsMixin.SpaceCodeEditorAppSettingsProperty = {
//     appLifecycleManagement: {
//       idleSettings: {
//         idleTimeoutInMinutes: 123,
//       },
//     },
//     defaultResourceSpec: {
//       instanceType: 'instanceType',
//       lifecycleConfigArn: 'lifecycleConfigArn',
//       sageMakerImageArn: 'sageMakerImageArn',
//       sageMakerImageVersionArn: 'sageMakerImageVersionArn',
//       trainingPlanArn: 'trainingPlanArn',
//     },
//   };
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-sagemaker-space-spacecodeeditorappsettings.html
//
type CfnSpacePropsMixin_SpaceCodeEditorAppSettingsProperty struct {
	// Settings that are used to configure and manage the lifecycle of CodeEditor applications in a space.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-sagemaker-space-spacecodeeditorappsettings.html#cfn-sagemaker-space-spacecodeeditorappsettings-applifecyclemanagement
	//
	AppLifecycleManagement interface{} `field:"optional" json:"appLifecycleManagement" yaml:"appLifecycleManagement"`
	// Specifies the ARNs of a SageMaker image and SageMaker image version, and the instance type that the version runs on.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-sagemaker-space-spacecodeeditorappsettings.html#cfn-sagemaker-space-spacecodeeditorappsettings-defaultresourcespec
	//
	DefaultResourceSpec interface{} `field:"optional" json:"defaultResourceSpec" yaml:"defaultResourceSpec"`
}

