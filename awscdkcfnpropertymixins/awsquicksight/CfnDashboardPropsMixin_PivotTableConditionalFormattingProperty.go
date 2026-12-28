package awsquicksight


// The conditional formatting for a `PivotTableVisual` .
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { aws_quicksight as quicksight } from '@aws-cdk/cfn-property-mixins';
//   const pivotTableConditionalFormattingProperty: quicksight.CfnDashboardPropsMixin.PivotTableConditionalFormattingProperty = {
//     conditionalFormattingOptions: [{
//       cell: {
//         fieldId: 'fieldId',
//         scope: {
//           role: 'role',
//         },
//         scopes: [{
//           role: 'role',
//         }],
//         textFormat: {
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
//           icon: {
//             customCondition: {
//               color: 'color',
//               displayConfiguration: {
//                 iconDisplayOption: 'iconDisplayOption',
//               },
//               expression: 'expression',
//               iconOptions: {
//                 icon: 'icon',
//                 unicodeIcon: 'unicodeIcon',
//               },
//             },
//             iconSet: {
//               expression: 'expression',
//               iconSetType: 'iconSetType',
//             },
//           },
//           textColor: {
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
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-dashboard-pivottableconditionalformatting.html
//
type CfnDashboardPropsMixin_PivotTableConditionalFormattingProperty struct {
	// Conditional formatting options for a `PivotTableVisual` .
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-dashboard-pivottableconditionalformatting.html#cfn-quicksight-dashboard-pivottableconditionalformatting-conditionalformattingoptions
	//
	ConditionalFormattingOptions interface{} `field:"optional" json:"conditionalFormattingOptions" yaml:"conditionalFormattingOptions"`
}

