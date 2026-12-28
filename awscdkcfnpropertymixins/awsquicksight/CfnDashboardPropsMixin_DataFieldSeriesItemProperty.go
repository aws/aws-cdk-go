package awsquicksight


// The data field series item configuration of a line chart.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { aws_quicksight as quicksight } from '@aws-cdk/cfn-property-mixins';
//   const dataFieldSeriesItemProperty: quicksight.CfnDashboardPropsMixin.DataFieldSeriesItemProperty = {
//     axisBinding: 'axisBinding',
//     fieldId: 'fieldId',
//     fieldValue: 'fieldValue',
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
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-dashboard-datafieldseriesitem.html
//
type CfnDashboardPropsMixin_DataFieldSeriesItemProperty struct {
	// The axis that you are binding the field to.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-dashboard-datafieldseriesitem.html#cfn-quicksight-dashboard-datafieldseriesitem-axisbinding
	//
	AxisBinding *string `field:"optional" json:"axisBinding" yaml:"axisBinding"`
	// The field ID of the field that you are setting the axis binding to.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-dashboard-datafieldseriesitem.html#cfn-quicksight-dashboard-datafieldseriesitem-fieldid
	//
	FieldId *string `field:"optional" json:"fieldId" yaml:"fieldId"`
	// The field value of the field that you are setting the axis binding to.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-dashboard-datafieldseriesitem.html#cfn-quicksight-dashboard-datafieldseriesitem-fieldvalue
	//
	FieldValue *string `field:"optional" json:"fieldValue" yaml:"fieldValue"`
	// The options that determine the presentation of line series associated to the field.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-dashboard-datafieldseriesitem.html#cfn-quicksight-dashboard-datafieldseriesitem-settings
	//
	Settings interface{} `field:"optional" json:"settings" yaml:"settings"`
}

