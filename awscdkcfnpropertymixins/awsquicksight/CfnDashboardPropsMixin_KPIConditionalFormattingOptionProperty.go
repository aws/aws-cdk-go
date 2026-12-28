package awsquicksight


// The conditional formatting options of a KPI visual.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { aws_quicksight as quicksight } from '@aws-cdk/cfn-property-mixins';
//   const kPIConditionalFormattingOptionProperty: quicksight.CfnDashboardPropsMixin.KPIConditionalFormattingOptionProperty = {
//     actualValue: {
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
//     comparisonValue: {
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
//     progressBar: {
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
//   };
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-dashboard-kpiconditionalformattingoption.html
//
type CfnDashboardPropsMixin_KPIConditionalFormattingOptionProperty struct {
	// The conditional formatting for the actual value of a KPI visual.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-dashboard-kpiconditionalformattingoption.html#cfn-quicksight-dashboard-kpiconditionalformattingoption-actualvalue
	//
	ActualValue interface{} `field:"optional" json:"actualValue" yaml:"actualValue"`
	// The conditional formatting for the comparison value of a KPI visual.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-dashboard-kpiconditionalformattingoption.html#cfn-quicksight-dashboard-kpiconditionalformattingoption-comparisonvalue
	//
	ComparisonValue interface{} `field:"optional" json:"comparisonValue" yaml:"comparisonValue"`
	// The conditional formatting for the primary value of a KPI visual.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-dashboard-kpiconditionalformattingoption.html#cfn-quicksight-dashboard-kpiconditionalformattingoption-primaryvalue
	//
	PrimaryValue interface{} `field:"optional" json:"primaryValue" yaml:"primaryValue"`
	// The conditional formatting for the progress bar of a KPI visual.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-dashboard-kpiconditionalformattingoption.html#cfn-quicksight-dashboard-kpiconditionalformattingoption-progressbar
	//
	ProgressBar interface{} `field:"optional" json:"progressBar" yaml:"progressBar"`
}

