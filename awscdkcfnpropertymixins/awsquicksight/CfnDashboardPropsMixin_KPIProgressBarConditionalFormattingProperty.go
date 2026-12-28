package awsquicksight


// The conditional formatting for the progress bar of a KPI visual.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { aws_quicksight as quicksight } from '@aws-cdk/cfn-property-mixins';
//   const kPIProgressBarConditionalFormattingProperty: quicksight.CfnDashboardPropsMixin.KPIProgressBarConditionalFormattingProperty = {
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
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-dashboard-kpiprogressbarconditionalformatting.html
//
type CfnDashboardPropsMixin_KPIProgressBarConditionalFormattingProperty struct {
	// The conditional formatting of the progress bar's foreground color.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-dashboard-kpiprogressbarconditionalformatting.html#cfn-quicksight-dashboard-kpiprogressbarconditionalformatting-foregroundcolor
	//
	ForegroundColor interface{} `field:"optional" json:"foregroundColor" yaml:"foregroundColor"`
}

