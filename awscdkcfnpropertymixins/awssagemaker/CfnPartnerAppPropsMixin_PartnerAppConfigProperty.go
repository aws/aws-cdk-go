package awssagemaker


// A collection of configuration settings for the PartnerApp.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { aws_sagemaker as sagemaker } from '@aws-cdk/cfn-property-mixins';
//   const partnerAppConfigProperty: sagemaker.CfnPartnerAppPropsMixin.PartnerAppConfigProperty = {
//     adminUsers: ['adminUsers'],
//     arguments: {
//       argumentsKey: 'arguments',
//     },
//   };
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-sagemaker-partnerapp-partnerappconfig.html
//
type CfnPartnerAppPropsMixin_PartnerAppConfigProperty struct {
	// A list of users that will have administrative access to the Partner AI App.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-sagemaker-partnerapp-partnerappconfig.html#cfn-sagemaker-partnerapp-partnerappconfig-adminusers
	//
	AdminUsers *[]*string `field:"optional" json:"adminUsers" yaml:"adminUsers"`
	// Additional arguments passed to the Partner AI App during initialization or runtime.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-sagemaker-partnerapp-partnerappconfig.html#cfn-sagemaker-partnerapp-partnerappconfig-arguments
	//
	Arguments interface{} `field:"optional" json:"arguments" yaml:"arguments"`
}

