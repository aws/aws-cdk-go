package awsquicksight


// The conditional formatting of a `GaugeChartVisual` .
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { aws_quicksight as quicksight } from '@aws-cdk/cfn-property-mixins';
//   const gaugeChartConditionalFormattingProperty: quicksight.CfnDashboardPropsMixin.GaugeChartConditionalFormattingProperty = {
//     conditionalFormattingOptions: [{
//       arc: {
//         foregroundColor: {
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
//       primaryValue: {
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
//     }],
//   };
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-dashboard-gaugechartconditionalformatting.html
//
type CfnDashboardPropsMixin_GaugeChartConditionalFormattingProperty struct {
	// Conditional formatting options of a `GaugeChartVisual` .
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-dashboard-gaugechartconditionalformatting.html#cfn-quicksight-dashboard-gaugechartconditionalformatting-conditionalformattingoptions
	//
	ConditionalFormattingOptions interface{} `field:"optional" json:"conditionalFormattingOptions" yaml:"conditionalFormattingOptions"`
}

