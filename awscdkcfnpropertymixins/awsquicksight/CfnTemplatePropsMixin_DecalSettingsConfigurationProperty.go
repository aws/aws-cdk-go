package awsquicksight


// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { aws_quicksight as quicksight } from '@aws-cdk/cfn-property-mixins';
//   const decalSettingsConfigurationProperty: quicksight.CfnTemplatePropsMixin.DecalSettingsConfigurationProperty = {
//     customDecalSettings: [{
//       decalColor: 'decalColor',
//       decalPatternType: 'decalPatternType',
//       decalStyleType: 'decalStyleType',
//       decalVisibility: 'decalVisibility',
//       elementValue: 'elementValue',
//     }],
//   };
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-template-decalsettingsconfiguration.html
//
type CfnTemplatePropsMixin_DecalSettingsConfigurationProperty struct {
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-template-decalsettingsconfiguration.html#cfn-quicksight-template-decalsettingsconfiguration-customdecalsettings
	//
	CustomDecalSettings interface{} `field:"optional" json:"customDecalSettings" yaml:"customDecalSettings"`
}

