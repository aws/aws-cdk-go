package awssagemaker


// A collection of settings that configure the `RStudioServerPro` Domain-level app.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { aws_sagemaker as sagemaker } from '@aws-cdk/cfn-property-mixins';
//   const rStudioServerProDomainSettingsProperty: sagemaker.CfnDomainPropsMixin.RStudioServerProDomainSettingsProperty = {
//     defaultResourceSpec: {
//       instanceType: 'instanceType',
//       lifecycleConfigArn: 'lifecycleConfigArn',
//       sageMakerImageArn: 'sageMakerImageArn',
//       sageMakerImageVersionArn: 'sageMakerImageVersionArn',
//       trainingPlanArn: 'trainingPlanArn',
//     },
//     domainExecutionRoleArn: 'domainExecutionRoleArn',
//     rStudioConnectUrl: 'rStudioConnectUrl',
//     rStudioPackageManagerUrl: 'rStudioPackageManagerUrl',
//   };
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-sagemaker-domain-rstudioserverprodomainsettings.html
//
type CfnDomainPropsMixin_RStudioServerProDomainSettingsProperty struct {
	// A collection that defines the default `InstanceType` , `SageMakerImageArn` , and `SageMakerImageVersionArn` for the Domain.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-sagemaker-domain-rstudioserverprodomainsettings.html#cfn-sagemaker-domain-rstudioserverprodomainsettings-defaultresourcespec
	//
	DefaultResourceSpec interface{} `field:"optional" json:"defaultResourceSpec" yaml:"defaultResourceSpec"`
	// The ARN of the execution role for the `RStudioServerPro` Domain-level app.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-sagemaker-domain-rstudioserverprodomainsettings.html#cfn-sagemaker-domain-rstudioserverprodomainsettings-domainexecutionrolearn
	//
	DomainExecutionRoleArn *string `field:"optional" json:"domainExecutionRoleArn" yaml:"domainExecutionRoleArn"`
	// A URL pointing to an RStudio Connect server.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-sagemaker-domain-rstudioserverprodomainsettings.html#cfn-sagemaker-domain-rstudioserverprodomainsettings-rstudioconnecturl
	//
	RStudioConnectUrl *string `field:"optional" json:"rStudioConnectUrl" yaml:"rStudioConnectUrl"`
	// A URL pointing to an RStudio Package Manager server.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-sagemaker-domain-rstudioserverprodomainsettings.html#cfn-sagemaker-domain-rstudioserverprodomainsettings-rstudiopackagemanagerurl
	//
	RStudioPackageManagerUrl *string `field:"optional" json:"rStudioPackageManagerUrl" yaml:"rStudioPackageManagerUrl"`
}

