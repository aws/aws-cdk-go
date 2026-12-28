package awsquicksight


// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { aws_quicksight as quicksight } from '@aws-cdk/cfn-property-mixins';
//   const barChartDefaultSeriesSettingsProperty: quicksight.CfnDashboardPropsMixin.BarChartDefaultSeriesSettingsProperty = {
//     borderSettings: {
//       borderColor: 'borderColor',
//       borderVisibility: 'borderVisibility',
//       borderWidth: 'borderWidth',
//     },
//     decalSettings: {
//       decalColor: 'decalColor',
//       decalPatternType: 'decalPatternType',
//       decalStyleType: 'decalStyleType',
//       decalVisibility: 'decalVisibility',
//       elementValue: 'elementValue',
//     },
//   };
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-dashboard-barchartdefaultseriessettings.html
//
type CfnDashboardPropsMixin_BarChartDefaultSeriesSettingsProperty struct {
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-dashboard-barchartdefaultseriessettings.html#cfn-quicksight-dashboard-barchartdefaultseriessettings-bordersettings
	//
	BorderSettings interface{} `field:"optional" json:"borderSettings" yaml:"borderSettings"`
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-dashboard-barchartdefaultseriessettings.html#cfn-quicksight-dashboard-barchartdefaultseriessettings-decalsettings
	//
	DecalSettings interface{} `field:"optional" json:"decalSettings" yaml:"decalSettings"`
}

