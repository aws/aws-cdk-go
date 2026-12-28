package awsquicksight


// The sort configuration of a KPI visual.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { aws_quicksight as quicksight } from '@aws-cdk/cfn-property-mixins';
//   const kPISortConfigurationProperty: quicksight.CfnDashboardPropsMixin.KPISortConfigurationProperty = {
//     trendGroupSort: [{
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
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-dashboard-kpisortconfiguration.html
//
type CfnDashboardPropsMixin_KPISortConfigurationProperty struct {
	// The sort configuration of the trend group fields.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-dashboard-kpisortconfiguration.html#cfn-quicksight-dashboard-kpisortconfiguration-trendgroupsort
	//
	TrendGroupSort interface{} `field:"optional" json:"trendGroupSort" yaml:"trendGroupSort"`
}

