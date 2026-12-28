package awsquicksight


// The conditional formatting for the text.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { aws_quicksight as quicksight } from '@aws-cdk/cfn-property-mixins';
//   const textConditionalFormatProperty: quicksight.CfnTemplatePropsMixin.TextConditionalFormatProperty = {
//     backgroundColor: {
//       gradient: {
//         color: {
//           stops: [{
//             color: 'color',
//             dataValue: 123,
//             gradientOffset: 123,
//           }],
//         },
//         expression: 'expression',
//       },
//       solid: {
//         color: 'color',
//         expression: 'expression',
//       },
//     },
//     icon: {
//       customCondition: {
//         color: 'color',
//         displayConfiguration: {
//           iconDisplayOption: 'iconDisplayOption',
//         },
//         expression: 'expression',
//         iconOptions: {
//           icon: 'icon',
//           unicodeIcon: 'unicodeIcon',
//         },
//       },
//       iconSet: {
//         expression: 'expression',
//         iconSetType: 'iconSetType',
//       },
//     },
//     textColor: {
//       gradient: {
//         color: {
//           stops: [{
//             color: 'color',
//             dataValue: 123,
//             gradientOffset: 123,
//           }],
//         },
//         expression: 'expression',
//       },
//       solid: {
//         color: 'color',
//         expression: 'expression',
//       },
//     },
//   };
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-template-textconditionalformat.html
//
type CfnTemplatePropsMixin_TextConditionalFormatProperty struct {
	// The conditional formatting for the text background color.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-template-textconditionalformat.html#cfn-quicksight-template-textconditionalformat-backgroundcolor
	//
	BackgroundColor interface{} `field:"optional" json:"backgroundColor" yaml:"backgroundColor"`
	// The conditional formatting for the icon.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-template-textconditionalformat.html#cfn-quicksight-template-textconditionalformat-icon
	//
	Icon interface{} `field:"optional" json:"icon" yaml:"icon"`
	// The conditional formatting for the text color.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-template-textconditionalformat.html#cfn-quicksight-template-textconditionalformat-textcolor
	//
	TextColor interface{} `field:"optional" json:"textColor" yaml:"textColor"`
}

