package awsquicksight


// The series item configuration of a line chart.
//
// This is a union type structure. For this structure to be valid, only one of the attributes can be defined.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { aws_quicksight as quicksight } from '@aws-cdk/cfn-property-mixins';
//   const seriesItemProperty: quicksight.CfnDashboardPropsMixin.SeriesItemProperty = {
//     dataFieldSeriesItem: {
//       axisBinding: 'axisBinding',
//       fieldId: 'fieldId',
//       fieldValue: 'fieldValue',
//       settings: {
//         decalSettings: {
//           decalColor: 'decalColor',
//           decalPatternType: 'decalPatternType',
//           decalStyleType: 'decalStyleType',
//           decalVisibility: 'decalVisibility',
//           elementValue: 'elementValue',
//         },
//         lineStyleSettings: {
//           lineInterpolation: 'lineInterpolation',
//           lineStyle: 'lineStyle',
//           lineVisibility: 'lineVisibility',
//           lineWidth: 'lineWidth',
//         },
//         markerStyleSettings: {
//           markerColor: 'markerColor',
//           markerShape: 'markerShape',
//           markerSize: 'markerSize',
//           markerVisibility: 'markerVisibility',
//         },
//       },
//     },
//     fieldSeriesItem: {
//       axisBinding: 'axisBinding',
//       fieldId: 'fieldId',
//       settings: {
//         decalSettings: {
//           decalColor: 'decalColor',
//           decalPatternType: 'decalPatternType',
//           decalStyleType: 'decalStyleType',
//           decalVisibility: 'decalVisibility',
//           elementValue: 'elementValue',
//         },
//         lineStyleSettings: {
//           lineInterpolation: 'lineInterpolation',
//           lineStyle: 'lineStyle',
//           lineVisibility: 'lineVisibility',
//           lineWidth: 'lineWidth',
//         },
//         markerStyleSettings: {
//           markerColor: 'markerColor',
//           markerShape: 'markerShape',
//           markerSize: 'markerSize',
//           markerVisibility: 'markerVisibility',
//         },
//       },
//     },
//   };
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-dashboard-seriesitem.html
//
type CfnDashboardPropsMixin_SeriesItemProperty struct {
	// The data field series item configuration of a line chart.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-dashboard-seriesitem.html#cfn-quicksight-dashboard-seriesitem-datafieldseriesitem
	//
	DataFieldSeriesItem interface{} `field:"optional" json:"dataFieldSeriesItem" yaml:"dataFieldSeriesItem"`
	// The field series item configuration of a line chart.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-dashboard-seriesitem.html#cfn-quicksight-dashboard-seriesitem-fieldseriesitem
	//
	FieldSeriesItem interface{} `field:"optional" json:"fieldSeriesItem" yaml:"fieldSeriesItem"`
}

