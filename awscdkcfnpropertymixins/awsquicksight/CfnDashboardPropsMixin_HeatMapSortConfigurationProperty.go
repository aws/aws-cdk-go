package awsquicksight


// The sort configuration of a heat map.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { aws_quicksight as quicksight } from '@aws-cdk/cfn-property-mixins';
//   const heatMapSortConfigurationProperty: quicksight.CfnDashboardPropsMixin.HeatMapSortConfigurationProperty = {
//     heatMapColumnItemsLimitConfiguration: {
//       itemsLimit: 123,
//       otherCategories: 'otherCategories',
//     },
//     heatMapColumnSort: [{
//       columnSort: {
//         aggregationFunction: {
//           attributeAggregationFunction: {
//             simpleAttributeAggregation: 'simpleAttributeAggregation',
//             valueForMultipleValues: 'valueForMultipleValues',
//           },
//           categoricalAggregationFunction: 'categoricalAggregationFunction',
//           dateAggregationFunction: 'dateAggregationFunction',
//           numericalAggregationFunction: {
//             percentileAggregation: {
//               percentileValue: 123,
//             },
//             simpleNumericalAggregation: 'simpleNumericalAggregation',
//           },
//         },
//         direction: 'direction',
//         sortBy: {
//           columnName: 'columnName',
//           dataSetIdentifier: 'dataSetIdentifier',
//           topicIdentifier: 'topicIdentifier',
//         },
//       },
//       fieldSort: {
//         direction: 'direction',
//         fieldId: 'fieldId',
//       },
//     }],
//     heatMapRowItemsLimitConfiguration: {
//       itemsLimit: 123,
//       otherCategories: 'otherCategories',
//     },
//     heatMapRowSort: [{
//       columnSort: {
//         aggregationFunction: {
//           attributeAggregationFunction: {
//             simpleAttributeAggregation: 'simpleAttributeAggregation',
//             valueForMultipleValues: 'valueForMultipleValues',
//           },
//           categoricalAggregationFunction: 'categoricalAggregationFunction',
//           dateAggregationFunction: 'dateAggregationFunction',
//           numericalAggregationFunction: {
//             percentileAggregation: {
//               percentileValue: 123,
//             },
//             simpleNumericalAggregation: 'simpleNumericalAggregation',
//           },
//         },
//         direction: 'direction',
//         sortBy: {
//           columnName: 'columnName',
//           dataSetIdentifier: 'dataSetIdentifier',
//           topicIdentifier: 'topicIdentifier',
//         },
//       },
//       fieldSort: {
//         direction: 'direction',
//         fieldId: 'fieldId',
//       },
//     }],
//   };
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-dashboard-heatmapsortconfiguration.html
//
type CfnDashboardPropsMixin_HeatMapSortConfigurationProperty struct {
	// The limit on the number of columns that are displayed in a heat map.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-dashboard-heatmapsortconfiguration.html#cfn-quicksight-dashboard-heatmapsortconfiguration-heatmapcolumnitemslimitconfiguration
	//
	HeatMapColumnItemsLimitConfiguration interface{} `field:"optional" json:"heatMapColumnItemsLimitConfiguration" yaml:"heatMapColumnItemsLimitConfiguration"`
	// The column sort configuration for heat map for columns that aren't a part of a field well.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-dashboard-heatmapsortconfiguration.html#cfn-quicksight-dashboard-heatmapsortconfiguration-heatmapcolumnsort
	//
	HeatMapColumnSort interface{} `field:"optional" json:"heatMapColumnSort" yaml:"heatMapColumnSort"`
	// The limit on the number of rows that are displayed in a heat map.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-dashboard-heatmapsortconfiguration.html#cfn-quicksight-dashboard-heatmapsortconfiguration-heatmaprowitemslimitconfiguration
	//
	HeatMapRowItemsLimitConfiguration interface{} `field:"optional" json:"heatMapRowItemsLimitConfiguration" yaml:"heatMapRowItemsLimitConfiguration"`
	// The field sort configuration of the rows fields.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-dashboard-heatmapsortconfiguration.html#cfn-quicksight-dashboard-heatmapsortconfiguration-heatmaprowsort
	//
	HeatMapRowSort interface{} `field:"optional" json:"heatMapRowSort" yaml:"heatMapRowSort"`
}

