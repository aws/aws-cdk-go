package awsquicksight


// The sort configuration for a column that is not used in a field well.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { aws_quicksight as quicksight } from '@aws-cdk/cfn-property-mixins';
//   const columnSortProperty: quicksight.CfnDashboardPropsMixin.ColumnSortProperty = {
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
//     direction: 'direction',
//     sortBy: {
//       columnName: 'columnName',
//       dataSetIdentifier: 'dataSetIdentifier',
//       topicIdentifier: 'topicIdentifier',
//     },
//   };
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-dashboard-columnsort.html
//
type CfnDashboardPropsMixin_ColumnSortProperty struct {
	// The aggregation function that is defined in the column sort.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-dashboard-columnsort.html#cfn-quicksight-dashboard-columnsort-aggregationfunction
	//
	AggregationFunction interface{} `field:"optional" json:"aggregationFunction" yaml:"aggregationFunction"`
	// The sort direction.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-dashboard-columnsort.html#cfn-quicksight-dashboard-columnsort-direction
	//
	Direction *string `field:"optional" json:"direction" yaml:"direction"`
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-dashboard-columnsort.html#cfn-quicksight-dashboard-columnsort-sortby
	//
	SortBy interface{} `field:"optional" json:"sortBy" yaml:"sortBy"`
}

