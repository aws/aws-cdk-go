package awsquicksight


// The dynamic configuration of the reference line data configuration.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { aws_quicksight as quicksight } from '@aws-cdk/cfn-property-mixins';
//   const referenceLineDynamicDataConfigurationProperty: quicksight.CfnDashboardPropsMixin.ReferenceLineDynamicDataConfigurationProperty = {
//     calculation: {
//       percentileAggregation: {
//         percentileValue: 123,
//       },
//       simpleNumericalAggregation: 'simpleNumericalAggregation',
//     },
//     column: {
//       columnName: 'columnName',
//       dataSetIdentifier: 'dataSetIdentifier',
//       topicIdentifier: 'topicIdentifier',
//     },
//     measureAggregationFunction: {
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
//   };
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-dashboard-referencelinedynamicdataconfiguration.html
//
type CfnDashboardPropsMixin_ReferenceLineDynamicDataConfigurationProperty struct {
	// The calculation that is used in the dynamic data.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-dashboard-referencelinedynamicdataconfiguration.html#cfn-quicksight-dashboard-referencelinedynamicdataconfiguration-calculation
	//
	Calculation interface{} `field:"optional" json:"calculation" yaml:"calculation"`
	// The column that the dynamic data targets.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-dashboard-referencelinedynamicdataconfiguration.html#cfn-quicksight-dashboard-referencelinedynamicdataconfiguration-column
	//
	Column interface{} `field:"optional" json:"column" yaml:"column"`
	// The aggregation function that is used in the dynamic data.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-dashboard-referencelinedynamicdataconfiguration.html#cfn-quicksight-dashboard-referencelinedynamicdataconfiguration-measureaggregationfunction
	//
	MeasureAggregationFunction interface{} `field:"optional" json:"measureAggregationFunction" yaml:"measureAggregationFunction"`
}

