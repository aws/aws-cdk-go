package awsquicksight


// The options that determine the negative value configuration.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { aws_quicksight as quicksight } from '@aws-cdk/cfn-property-mixins';
//   const negativeValueConfigurationProperty: quicksight.CfnTemplatePropsMixin.NegativeValueConfigurationProperty = {
//     displayMode: 'displayMode',
//   };
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-template-negativevalueconfiguration.html
//
type CfnTemplatePropsMixin_NegativeValueConfigurationProperty struct {
	// Determines the display mode of the negative value configuration.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-template-negativevalueconfiguration.html#cfn-quicksight-template-negativevalueconfiguration-displaymode
	//
	DisplayMode *string `field:"optional" json:"displayMode" yaml:"displayMode"`
}

