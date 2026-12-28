package awssagemaker


// Details about a template provider configuration and associated provisioning information.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { aws_sagemaker as sagemaker } from '@aws-cdk/cfn-property-mixins';
//   const templateProviderDetailProperty: sagemaker.CfnProjectPropsMixin.TemplateProviderDetailProperty = {
//     cfnTemplateProviderDetail: {
//       parameters: [{
//         key: 'key',
//         value: 'value',
//       }],
//       roleArn: 'roleArn',
//       templateName: 'templateName',
//       templateUrl: 'templateUrl',
//     },
//   };
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-sagemaker-project-templateproviderdetail.html
//
type CfnProjectPropsMixin_TemplateProviderDetailProperty struct {
	// Details about a CloudFormation template provider configuration and associated provisioning information.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-sagemaker-project-templateproviderdetail.html#cfn-sagemaker-project-templateproviderdetail-cfntemplateproviderdetail
	//
	CfnTemplateProviderDetail interface{} `field:"optional" json:"cfnTemplateProviderDetail" yaml:"cfnTemplateProviderDetail"`
}

