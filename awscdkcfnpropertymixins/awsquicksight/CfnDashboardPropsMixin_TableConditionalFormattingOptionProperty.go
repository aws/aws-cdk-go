package awsquicksight


// Conditional formatting options for a `PivotTableVisual` .
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { aws_quicksight as quicksight } from '@aws-cdk/cfn-property-mixins';
//   const tableConditionalFormattingOptionProperty: quicksight.CfnDashboardPropsMixin.TableConditionalFormattingOptionProperty = {
//     cell: {
//       fieldId: 'fieldId',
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
//     row: {
//       backgroundColor: {
//         gradient: {
//           color: {
//             stops: [{
//               color: 'color',
//               dataValue: 123,
//               gradientOffset: 123,
//             }],
//           },
//           expression: 'expression',
//         },
//         solid: {
//           color: 'color',
//           expression: 'expression',
//         },
//       },
//       textColor: {
//         gradient: {
//           color: {
//             stops: [{
//               color: 'color',
//               dataValue: 123,
//               gradientOffset: 123,
//             }],
//           },
//           expression: 'expression',
//         },
//         solid: {
//           color: 'color',
//           expression: 'expression',
//         },
//       },
//     },
//   };
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-dashboard-tableconditionalformattingoption.html
//
type CfnDashboardPropsMixin_TableConditionalFormattingOptionProperty struct {
	// The cell conditional formatting option for a table.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-dashboard-tableconditionalformattingoption.html#cfn-quicksight-dashboard-tableconditionalformattingoption-cell
	//
	Cell interface{} `field:"optional" json:"cell" yaml:"cell"`
	// The row conditional formatting option for a table.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-dashboard-tableconditionalformattingoption.html#cfn-quicksight-dashboard-tableconditionalformattingoption-row
	//
	Row interface{} `field:"optional" json:"row" yaml:"row"`
}

