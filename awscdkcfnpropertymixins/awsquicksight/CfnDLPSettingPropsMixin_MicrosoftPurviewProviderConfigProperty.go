package awsquicksight


// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { aws_quicksight as quicksight } from '@aws-cdk/cfn-property-mixins';
//   const microsoftPurviewProviderConfigProperty: quicksight.CfnDLPSettingPropsMixin.MicrosoftPurviewProviderConfigProperty = {
//     credentials: {
//       secretArn: 'secretArn',
//     },
//     labelActionMappings: [{
//       action: 'action',
//       labelId: 'labelId',
//       labelName: 'labelName',
//     }],
//     unmappedAction: 'unmappedAction',
//   };
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-dlpsetting-microsoftpurviewproviderconfig.html
//
type CfnDLPSettingPropsMixin_MicrosoftPurviewProviderConfigProperty struct {
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-dlpsetting-microsoftpurviewproviderconfig.html#cfn-quicksight-dlpsetting-microsoftpurviewproviderconfig-credentials
	//
	Credentials interface{} `field:"optional" json:"credentials" yaml:"credentials"`
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-dlpsetting-microsoftpurviewproviderconfig.html#cfn-quicksight-dlpsetting-microsoftpurviewproviderconfig-labelactionmappings
	//
	LabelActionMappings interface{} `field:"optional" json:"labelActionMappings" yaml:"labelActionMappings"`
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-dlpsetting-microsoftpurviewproviderconfig.html#cfn-quicksight-dlpsetting-microsoftpurviewproviderconfig-unmappedaction
	//
	UnmappedAction *string `field:"optional" json:"unmappedAction" yaml:"unmappedAction"`
}

