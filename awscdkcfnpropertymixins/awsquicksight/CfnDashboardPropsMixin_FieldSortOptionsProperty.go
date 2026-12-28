package awsquicksight


// The field sort options in a chart configuration.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { aws_quicksight as quicksight } from '@aws-cdk/cfn-property-mixins';
//   const fieldSortOptionsProperty: quicksight.CfnDashboardPropsMixin.FieldSortOptionsProperty = {
//     columnSort: {
//       aggregationFunction: {
//         attributeAggregationFunction: {
//           simpleAttributeAggregation: 'simpleAttributeAggregation',
//           valueForMultipleValues: 'valueForMultipleValues',
//         },
//         categoricalAggregationFunction: 'categoricalAggregationFunction',
//         dateAggregationFunction: 'dateAggregationFunction',
//         numericalAggregationFunction: {
//           percentileAggregation: {
//             percentileValue: 123,
//           },
//           simpleNumericalAggregation: 'simpleNumericalAggregation',
//         },
//       },
//       direction: 'direction',
//       sortBy: {
//         columnName: 'columnName',
//         dataSetIdentifier: 'dataSetIdentifier',
//         topicIdentifier: 'topicIdentifier',
//       },
//     },
//     fieldSort: {
//       direction: 'direction',
//       fieldId: 'fieldId',
//     },
//   };
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-dashboard-fieldsortoptions.html
//
type CfnDashboardPropsMixin_FieldSortOptionsProperty struct {
	// The sort configuration for a column that is not used in a field well.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-dashboard-fieldsortoptions.html#cfn-quicksight-dashboard-fieldsortoptions-columnsort
	//
	ColumnSort interface{} `field:"optional" json:"columnSort" yaml:"columnSort"`
	// The sort configuration for a field in a field well.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-dashboard-fieldsortoptions.html#cfn-quicksight-dashboard-fieldsortoptions-fieldsort
	//
	FieldSort interface{} `field:"optional" json:"fieldSort" yaml:"fieldSort"`
}

