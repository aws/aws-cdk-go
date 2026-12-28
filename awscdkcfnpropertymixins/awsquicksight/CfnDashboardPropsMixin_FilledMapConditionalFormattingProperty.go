package awsquicksight


// The conditional formatting of a `FilledMapVisual` .
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { aws_quicksight as quicksight } from '@aws-cdk/cfn-property-mixins';
//   const filledMapConditionalFormattingProperty: quicksight.CfnDashboardPropsMixin.FilledMapConditionalFormattingProperty = {
//     conditionalFormattingOptions: [{
//       shape: {
//         fieldId: 'fieldId',
//         format: {
//           backgroundColor: {
//             gradient: {
//               color: {
//                 stops: [{
//                   color: 'color',
//                   dataValue: 123,
//                   gradientOffset: 123,
//                 }],
//               },
//               expression: 'expression',
//             },
//             solid: {
//               color: 'color',
//               expression: 'expression',
//             },
//           },
//         },
//       },
//     }],
//   };
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-dashboard-filledmapconditionalformatting.html
//
type CfnDashboardPropsMixin_FilledMapConditionalFormattingProperty struct {
	// Conditional formatting options of a `FilledMapVisual` .
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-dashboard-filledmapconditionalformatting.html#cfn-quicksight-dashboard-filledmapconditionalformatting-conditionalformattingoptions
	//
	ConditionalFormattingOptions interface{} `field:"optional" json:"conditionalFormattingOptions" yaml:"conditionalFormattingOptions"`
}

