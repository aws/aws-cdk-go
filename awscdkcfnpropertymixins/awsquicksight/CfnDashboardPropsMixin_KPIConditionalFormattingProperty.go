package awsquicksight


// The conditional formatting of a KPI visual.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { aws_quicksight as quicksight } from '@aws-cdk/cfn-property-mixins';
//   const kPIConditionalFormattingProperty: quicksight.CfnDashboardPropsMixin.KPIConditionalFormattingProperty = {
//     conditionalFormattingOptions: [{
//       actualValue: {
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
//       comparisonValue: {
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
//       progressBar: {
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
//     }],
//   };
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-dashboard-kpiconditionalformatting.html
//
type CfnDashboardPropsMixin_KPIConditionalFormattingProperty struct {
	// The conditional formatting options of a KPI visual.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-dashboard-kpiconditionalformatting.html#cfn-quicksight-dashboard-kpiconditionalformatting-conditionalformattingoptions
	//
	ConditionalFormattingOptions interface{} `field:"optional" json:"conditionalFormattingOptions" yaml:"conditionalFormattingOptions"`
}

