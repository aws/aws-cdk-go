package awsquicksight


// Conditional formatting options of a `FilledMapVisual` .
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { aws_quicksight as quicksight } from '@aws-cdk/cfn-property-mixins';
//   const filledMapConditionalFormattingOptionProperty: quicksight.CfnDashboardPropsMixin.FilledMapConditionalFormattingOptionProperty = {
//     shape: {
//       fieldId: 'fieldId',
//       format: {
//         backgroundColor: {
//           gradient: {
//             color: {
//               stops: [{
//                 color: 'color',
//                 dataValue: 123,
//                 gradientOffset: 123,
//               }],
//             },
//             expression: 'expression',
//           },
//           solid: {
//             color: 'color',
//             expression: 'expression',
//           },
//         },
//       },
//     },
//   };
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-dashboard-filledmapconditionalformattingoption.html
//
type CfnDashboardPropsMixin_FilledMapConditionalFormattingOptionProperty struct {
	// The conditional formatting that determines the shape of the filled map.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-dashboard-filledmapconditionalformattingoption.html#cfn-quicksight-dashboard-filledmapconditionalformattingoption-shape
	//
	Shape interface{} `field:"optional" json:"shape" yaml:"shape"`
}

