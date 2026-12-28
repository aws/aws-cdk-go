package awsquicksight


// The field series item configuration of a line chart.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { aws_quicksight as quicksight } from '@aws-cdk/cfn-property-mixins';
//   const fieldSeriesItemProperty: quicksight.CfnDashboardPropsMixin.FieldSeriesItemProperty = {
//     axisBinding: 'axisBinding',
//     fieldId: 'fieldId',
//     settings: {
//       decalSettings: {
//         decalColor: 'decalColor',
//         decalPatternType: 'decalPatternType',
//         decalStyleType: 'decalStyleType',
//         decalVisibility: 'decalVisibility',
//         elementValue: 'elementValue',
//       },
//       lineStyleSettings: {
//         lineInterpolation: 'lineInterpolation',
//         lineStyle: 'lineStyle',
//         lineVisibility: 'lineVisibility',
//         lineWidth: 'lineWidth',
//       },
//       markerStyleSettings: {
//         markerColor: 'markerColor',
//         markerShape: 'markerShape',
//         markerSize: 'markerSize',
//         markerVisibility: 'markerVisibility',
//       },
//     },
//   };
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-dashboard-fieldseriesitem.html
//
type CfnDashboardPropsMixin_FieldSeriesItemProperty struct {
	// The axis that you are binding the field to.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-dashboard-fieldseriesitem.html#cfn-quicksight-dashboard-fieldseriesitem-axisbinding
	//
	AxisBinding *string `field:"optional" json:"axisBinding" yaml:"axisBinding"`
	// The field ID of the field for which you are setting the axis binding.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-dashboard-fieldseriesitem.html#cfn-quicksight-dashboard-fieldseriesitem-fieldid
	//
	FieldId *string `field:"optional" json:"fieldId" yaml:"fieldId"`
	// The options that determine the presentation of line series associated to the field.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-dashboard-fieldseriesitem.html#cfn-quicksight-dashboard-fieldseriesitem-settings
	//
	Settings interface{} `field:"optional" json:"settings" yaml:"settings"`
}

