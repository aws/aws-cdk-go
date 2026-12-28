package awsquicksight


// The formatting configuration for the icon.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { aws_quicksight as quicksight } from '@aws-cdk/cfn-property-mixins';
//   const conditionalFormattingIconProperty: quicksight.CfnTemplatePropsMixin.ConditionalFormattingIconProperty = {
//     customCondition: {
//       color: 'color',
//       displayConfiguration: {
//         iconDisplayOption: 'iconDisplayOption',
//       },
//       expression: 'expression',
//       iconOptions: {
//         icon: 'icon',
//         unicodeIcon: 'unicodeIcon',
//       },
//     },
//     iconSet: {
//       expression: 'expression',
//       iconSetType: 'iconSetType',
//     },
//   };
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-template-conditionalformattingicon.html
//
type CfnTemplatePropsMixin_ConditionalFormattingIconProperty struct {
	// Determines the custom condition for an icon set.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-template-conditionalformattingicon.html#cfn-quicksight-template-conditionalformattingicon-customcondition
	//
	CustomCondition interface{} `field:"optional" json:"customCondition" yaml:"customCondition"`
	// Formatting configuration for icon set.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-template-conditionalformattingicon.html#cfn-quicksight-template-conditionalformattingicon-iconset
	//
	IconSet interface{} `field:"optional" json:"iconSet" yaml:"iconSet"`
}

