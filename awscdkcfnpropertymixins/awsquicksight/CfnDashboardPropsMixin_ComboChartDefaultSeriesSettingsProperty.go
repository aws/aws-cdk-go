package awsquicksight


// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { aws_quicksight as quicksight } from '@aws-cdk/cfn-property-mixins';
//   const comboChartDefaultSeriesSettingsProperty: quicksight.CfnDashboardPropsMixin.ComboChartDefaultSeriesSettingsProperty = {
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
//     lineStyleSettings: {
//       lineInterpolation: 'lineInterpolation',
//       lineStyle: 'lineStyle',
//       lineVisibility: 'lineVisibility',
//       lineWidth: 'lineWidth',
//     },
//     markerStyleSettings: {
//       markerColor: 'markerColor',
//       markerShape: 'markerShape',
//       markerSize: 'markerSize',
//       markerVisibility: 'markerVisibility',
//     },
//   };
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-dashboard-combochartdefaultseriessettings.html
//
type CfnDashboardPropsMixin_ComboChartDefaultSeriesSettingsProperty struct {
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-dashboard-combochartdefaultseriessettings.html#cfn-quicksight-dashboard-combochartdefaultseriessettings-bordersettings
	//
	BorderSettings interface{} `field:"optional" json:"borderSettings" yaml:"borderSettings"`
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-dashboard-combochartdefaultseriessettings.html#cfn-quicksight-dashboard-combochartdefaultseriessettings-decalsettings
	//
	DecalSettings interface{} `field:"optional" json:"decalSettings" yaml:"decalSettings"`
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-dashboard-combochartdefaultseriessettings.html#cfn-quicksight-dashboard-combochartdefaultseriessettings-linestylesettings
	//
	LineStyleSettings interface{} `field:"optional" json:"lineStyleSettings" yaml:"lineStyleSettings"`
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-dashboard-combochartdefaultseriessettings.html#cfn-quicksight-dashboard-combochartdefaultseriessettings-markerstylesettings
	//
	MarkerStyleSettings interface{} `field:"optional" json:"markerStyleSettings" yaml:"markerStyleSettings"`
}

