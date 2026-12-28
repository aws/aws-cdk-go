package awssagemaker


// Settings that are used to configure and manage the lifecycle of Amazon SageMaker Studio applications.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { aws_sagemaker as sagemaker } from '@aws-cdk/cfn-property-mixins';
//   const appLifecycleManagementProperty: sagemaker.CfnUserProfilePropsMixin.AppLifecycleManagementProperty = {
//     idleSettings: {
//       idleTimeoutInMinutes: 123,
//       lifecycleManagement: 'lifecycleManagement',
//       maxIdleTimeoutInMinutes: 123,
//       minIdleTimeoutInMinutes: 123,
//     },
//   };
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-sagemaker-userprofile-applifecyclemanagement.html
//
type CfnUserProfilePropsMixin_AppLifecycleManagementProperty struct {
	// Settings related to idle shutdown of Studio applications.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-sagemaker-userprofile-applifecyclemanagement.html#cfn-sagemaker-userprofile-applifecyclemanagement-idlesettings
	//
	IdleSettings interface{} `field:"optional" json:"idleSettings" yaml:"idleSettings"`
}

