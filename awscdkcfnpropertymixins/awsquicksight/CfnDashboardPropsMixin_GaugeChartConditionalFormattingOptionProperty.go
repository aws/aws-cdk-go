package awsquicksight


// Conditional formatting options of a `GaugeChartVisual` .
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { aws_quicksight as quicksight } from '@aws-cdk/cfn-property-mixins';
//   const gaugeChartConditionalFormattingOptionProperty: quicksight.CfnDashboardPropsMixin.GaugeChartConditionalFormattingOptionProperty = {
//     arc: {
//       foregroundColor: {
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
//     primaryValue: {
//       icon: {
//         customCondition: {
//           color: 'color',
//           displayConfiguration: {
//             iconDisplayOption: 'iconDisplayOption',
//           },
//           expression: 'expression',
//           iconOptions: {
//             icon: 'icon',
//             unicodeIcon: 'unicodeIcon',
//           },
//         },
//         iconSet: {
//           expression: 'expression',
//           iconSetType: 'iconSetType',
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
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-dashboard-gaugechartconditionalformattingoption.html
//
type CfnDashboardPropsMixin_GaugeChartConditionalFormattingOptionProperty struct {
	// The options that determine the presentation of the arc of a `GaugeChartVisual` .
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-dashboard-gaugechartconditionalformattingoption.html#cfn-quicksight-dashboard-gaugechartconditionalformattingoption-arc
	//
	Arc interface{} `field:"optional" json:"arc" yaml:"arc"`
	// The conditional formatting for the primary value of a `GaugeChartVisual` .
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-dashboard-gaugechartconditionalformattingoption.html#cfn-quicksight-dashboard-gaugechartconditionalformattingoption-primaryvalue
	//
	PrimaryValue interface{} `field:"optional" json:"primaryValue" yaml:"primaryValue"`
}

