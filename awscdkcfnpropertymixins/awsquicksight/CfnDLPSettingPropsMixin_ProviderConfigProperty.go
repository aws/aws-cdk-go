package awsquicksight


// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { aws_quicksight as quicksight } from '@aws-cdk/cfn-property-mixins';
//   const providerConfigProperty: quicksight.CfnDLPSettingPropsMixin.ProviderConfigProperty = {
//     microsoftPurview: {
//       credentials: {
//         secretArn: 'secretArn',
//       },
//       labelActionMappings: [{
//         action: 'action',
//         labelId: 'labelId',
//         labelName: 'labelName',
//       }],
//       unmappedAction: 'unmappedAction',
//     },
//   };
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-dlpsetting-providerconfig.html
//
type CfnDLPSettingPropsMixin_ProviderConfigProperty struct {
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-dlpsetting-providerconfig.html#cfn-quicksight-dlpsetting-providerconfig-microsoftpurview
	//
	MicrosoftPurview interface{} `field:"optional" json:"microsoftPurview" yaml:"microsoftPurview"`
}

