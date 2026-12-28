package awssagemaker


// A collection of settings that apply to an `RSessionGateway` app.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { aws_sagemaker as sagemaker } from '@aws-cdk/cfn-property-mixins';
//   const rSessionAppSettingsProperty: sagemaker.CfnDomainPropsMixin.RSessionAppSettingsProperty = {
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
//   };
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-sagemaker-domain-rsessionappsettings.html
//
type CfnDomainPropsMixin_RSessionAppSettingsProperty struct {
	// A list of custom SageMaker AI images that are configured to run as a RSession app.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-sagemaker-domain-rsessionappsettings.html#cfn-sagemaker-domain-rsessionappsettings-customimages
	//
	CustomImages interface{} `field:"optional" json:"customImages" yaml:"customImages"`
	// Specifies the ARNs of a SageMaker image and SageMaker image version, and the instance type that the version runs on.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-sagemaker-domain-rsessionappsettings.html#cfn-sagemaker-domain-rsessionappsettings-defaultresourcespec
	//
	DefaultResourceSpec interface{} `field:"optional" json:"defaultResourceSpec" yaml:"defaultResourceSpec"`
}

