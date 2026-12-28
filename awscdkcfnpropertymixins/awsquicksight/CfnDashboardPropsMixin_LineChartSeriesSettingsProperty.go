package awsquicksight


// The options that determine the presentation of a line series in the visual.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { aws_quicksight as quicksight } from '@aws-cdk/cfn-property-mixins';
//   const lineChartSeriesSettingsProperty: quicksight.CfnDashboardPropsMixin.LineChartSeriesSettingsProperty = {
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
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-dashboard-linechartseriessettings.html
//
type CfnDashboardPropsMixin_LineChartSeriesSettingsProperty struct {
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-dashboard-linechartseriessettings.html#cfn-quicksight-dashboard-linechartseriessettings-decalsettings
	//
	DecalSettings interface{} `field:"optional" json:"decalSettings" yaml:"decalSettings"`
	// Line styles options for a line series in `LineChartVisual` .
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-dashboard-linechartseriessettings.html#cfn-quicksight-dashboard-linechartseriessettings-linestylesettings
	//
	LineStyleSettings interface{} `field:"optional" json:"lineStyleSettings" yaml:"lineStyleSettings"`
	// Marker styles options for a line series in `LineChartVisual` .
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-dashboard-linechartseriessettings.html#cfn-quicksight-dashboard-linechartseriessettings-markerstylesettings
	//
	MarkerStyleSettings interface{} `field:"optional" json:"markerStyleSettings" yaml:"markerStyleSettings"`
}

