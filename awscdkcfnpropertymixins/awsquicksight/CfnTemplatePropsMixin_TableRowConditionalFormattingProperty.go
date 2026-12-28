package awsquicksight


// The conditional formatting of a table row.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { aws_quicksight as quicksight } from '@aws-cdk/cfn-property-mixins';
//   const tableRowConditionalFormattingProperty: quicksight.CfnTemplatePropsMixin.TableRowConditionalFormattingProperty = {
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
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-template-tablerowconditionalformatting.html
//
type CfnTemplatePropsMixin_TableRowConditionalFormattingProperty struct {
	// The conditional formatting color (solid, gradient) of the background for a table row.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-template-tablerowconditionalformatting.html#cfn-quicksight-template-tablerowconditionalformatting-backgroundcolor
	//
	BackgroundColor interface{} `field:"optional" json:"backgroundColor" yaml:"backgroundColor"`
	// The conditional formatting color (solid, gradient) of the text for a table row.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-template-tablerowconditionalformatting.html#cfn-quicksight-template-tablerowconditionalformatting-textcolor
	//
	TextColor interface{} `field:"optional" json:"textColor" yaml:"textColor"`
}

