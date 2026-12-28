package awsquicksight


// Describes the *Category* dataset column and constraints for the dynamic values used to repeat the contents of a section.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { aws_quicksight as quicksight } from '@aws-cdk/cfn-property-mixins';
//   const bodySectionDynamicCategoryDimensionConfigurationProperty: quicksight.CfnDashboardPropsMixin.BodySectionDynamicCategoryDimensionConfigurationProperty = {
//     column: {
//       columnName: 'columnName',
//       dataSetIdentifier: 'dataSetIdentifier',
//       topicIdentifier: 'topicIdentifier',
//     },
//     limit: 123,
//     sortByMetrics: [{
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
//     }],
//   };
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-dashboard-bodysectiondynamiccategorydimensionconfiguration.html
//
type CfnDashboardPropsMixin_BodySectionDynamicCategoryDimensionConfigurationProperty struct {
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-dashboard-bodysectiondynamiccategorydimensionconfiguration.html#cfn-quicksight-dashboard-bodysectiondynamiccategorydimensionconfiguration-column
	//
	Column interface{} `field:"optional" json:"column" yaml:"column"`
	// Number of values to use from the column for repetition.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-dashboard-bodysectiondynamiccategorydimensionconfiguration.html#cfn-quicksight-dashboard-bodysectiondynamiccategorydimensionconfiguration-limit
	//
	Limit *float64 `field:"optional" json:"limit" yaml:"limit"`
	// Sort criteria on the column values that you use for repetition.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-dashboard-bodysectiondynamiccategorydimensionconfiguration.html#cfn-quicksight-dashboard-bodysectiondynamiccategorydimensionconfiguration-sortbymetrics
	//
	SortByMetrics interface{} `field:"optional" json:"sortByMetrics" yaml:"sortByMetrics"`
}

