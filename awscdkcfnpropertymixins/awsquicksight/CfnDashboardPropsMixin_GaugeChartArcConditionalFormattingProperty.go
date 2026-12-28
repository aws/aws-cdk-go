package awsquicksight


// The options that determine the presentation of the arc of a `GaugeChartVisual` .
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { aws_quicksight as quicksight } from '@aws-cdk/cfn-property-mixins';
//   const gaugeChartArcConditionalFormattingProperty: quicksight.CfnDashboardPropsMixin.GaugeChartArcConditionalFormattingProperty = {
//     foregroundColor: {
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
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-dashboard-gaugechartarcconditionalformatting.html
//
type CfnDashboardPropsMixin_GaugeChartArcConditionalFormattingProperty struct {
	// The conditional formatting of the arc foreground color.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-dashboard-gaugechartarcconditionalformatting.html#cfn-quicksight-dashboard-gaugechartarcconditionalformatting-foregroundcolor
	//
	ForegroundColor interface{} `field:"optional" json:"foregroundColor" yaml:"foregroundColor"`
}

