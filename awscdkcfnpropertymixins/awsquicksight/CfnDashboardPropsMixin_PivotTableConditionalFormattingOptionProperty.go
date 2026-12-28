package awsquicksight


// Conditional formatting options for a `PivotTableVisual` .
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { aws_quicksight as quicksight } from '@aws-cdk/cfn-property-mixins';
//   const pivotTableConditionalFormattingOptionProperty: quicksight.CfnDashboardPropsMixin.PivotTableConditionalFormattingOptionProperty = {
//     cell: {
//       fieldId: 'fieldId',
//       scope: {
//         role: 'role',
//       },
//       scopes: [{
//         role: 'role',
//       }],
//       textFormat: {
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
//         icon: {
//           customCondition: {
//             color: 'color',
//             displayConfiguration: {
//               iconDisplayOption: 'iconDisplayOption',
//             },
//             expression: 'expression',
//             iconOptions: {
//               icon: 'icon',
//               unicodeIcon: 'unicodeIcon',
//             },
//           },
//           iconSet: {
//             expression: 'expression',
//             iconSetType: 'iconSetType',
//           },
//         },
//         textColor: {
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
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-dashboard-pivottableconditionalformattingoption.html
//
type CfnDashboardPropsMixin_PivotTableConditionalFormattingOptionProperty struct {
	// The cell conditional formatting option for a pivot table.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-dashboard-pivottableconditionalformattingoption.html#cfn-quicksight-dashboard-pivottableconditionalformattingoption-cell
	//
	Cell interface{} `field:"optional" json:"cell" yaml:"cell"`
}

