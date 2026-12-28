package awsquicksight


// The conditional formatting for the actual value of a KPI visual.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { aws_quicksight as quicksight } from '@aws-cdk/cfn-property-mixins';
//   const kPIActualValueConditionalFormattingProperty: quicksight.CfnDashboardPropsMixin.KPIActualValueConditionalFormattingProperty = {
//     icon: {
//       customCondition: {
//         color: 'color',
//         displayConfiguration: {
//           iconDisplayOption: 'iconDisplayOption',
//         },
//         expression: 'expression',
//         iconOptions: {
//           icon: 'icon',
//           unicodeIcon: 'unicodeIcon',
//         },
//       },
//       iconSet: {
//         expression: 'expression',
//         iconSetType: 'iconSetType',
//       },
//     },
//     textColor: {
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
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-dashboard-kpiactualvalueconditionalformatting.html
//
type CfnDashboardPropsMixin_KPIActualValueConditionalFormattingProperty struct {
	// The conditional formatting of the actual value's icon.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-dashboard-kpiactualvalueconditionalformatting.html#cfn-quicksight-dashboard-kpiactualvalueconditionalformatting-icon
	//
	Icon interface{} `field:"optional" json:"icon" yaml:"icon"`
	// The conditional formatting of the actual value's text color.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-dashboard-kpiactualvalueconditionalformatting.html#cfn-quicksight-dashboard-kpiactualvalueconditionalformatting-textcolor
	//
	TextColor interface{} `field:"optional" json:"textColor" yaml:"textColor"`
}

