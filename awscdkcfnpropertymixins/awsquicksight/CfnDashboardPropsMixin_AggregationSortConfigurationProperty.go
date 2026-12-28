package awsquicksight


// The configuration options to sort aggregated values.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { aws_quicksight as quicksight } from '@aws-cdk/cfn-property-mixins';
//   const aggregationSortConfigurationProperty: quicksight.CfnDashboardPropsMixin.AggregationSortConfigurationProperty = {
//     aggregationFunction: {
//       attributeAggregationFunction: {
//         simpleAttributeAggregation: 'simpleAttributeAggregation',
//         valueForMultipleValues: 'valueForMultipleValues',
//       },
//       categoricalAggregationFunction: 'categoricalAggregationFunction',
//       dateAggregationFunction: 'dateAggregationFunction',
//       numericalAggregationFunction: {
//         percentileAggregation: {
//           percentileValue: 123,
//         },
//         simpleNumericalAggregation: 'simpleNumericalAggregation',
//       },
//     },
//     column: {
//       columnName: 'columnName',
//       dataSetIdentifier: 'dataSetIdentifier',
//       topicIdentifier: 'topicIdentifier',
//     },
//     sortDirection: 'sortDirection',
//   };
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-dashboard-aggregationsortconfiguration.html
//
type CfnDashboardPropsMixin_AggregationSortConfigurationProperty struct {
	// The function that aggregates the values in `Column` .
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-dashboard-aggregationsortconfiguration.html#cfn-quicksight-dashboard-aggregationsortconfiguration-aggregationfunction
	//
	AggregationFunction interface{} `field:"optional" json:"aggregationFunction" yaml:"aggregationFunction"`
	// The column that determines the sort order of aggregated values.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-dashboard-aggregationsortconfiguration.html#cfn-quicksight-dashboard-aggregationsortconfiguration-column
	//
	Column interface{} `field:"optional" json:"column" yaml:"column"`
	// The sort direction of values.
	//
	// - `ASC` : Sort in ascending order.
	// - `DESC` : Sort in descending order.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-dashboard-aggregationsortconfiguration.html#cfn-quicksight-dashboard-aggregationsortconfiguration-sortdirection
	//
	SortDirection *string `field:"optional" json:"sortDirection" yaml:"sortDirection"`
}

