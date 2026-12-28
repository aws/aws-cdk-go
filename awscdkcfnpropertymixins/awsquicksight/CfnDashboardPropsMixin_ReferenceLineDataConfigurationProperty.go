package awsquicksight


// The data configuration of the reference line.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { aws_quicksight as quicksight } from '@aws-cdk/cfn-property-mixins';
//   const referenceLineDataConfigurationProperty: quicksight.CfnDashboardPropsMixin.ReferenceLineDataConfigurationProperty = {
//     axisBinding: 'axisBinding',
//     dynamicConfiguration: {
//       calculation: {
//         percentileAggregation: {
//           percentileValue: 123,
//         },
//         simpleNumericalAggregation: 'simpleNumericalAggregation',
//       },
//       column: {
//         columnName: 'columnName',
//         dataSetIdentifier: 'dataSetIdentifier',
//         topicIdentifier: 'topicIdentifier',
//       },
//       measureAggregationFunction: {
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
//     },
//     seriesType: 'seriesType',
//     staticConfiguration: {
//       value: 123,
//     },
//   };
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-dashboard-referencelinedataconfiguration.html
//
type CfnDashboardPropsMixin_ReferenceLineDataConfigurationProperty struct {
	// The axis binding type of the reference line. Choose one of the following options:.
	//
	// - `PrimaryY`
	// - `SecondaryY`.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-dashboard-referencelinedataconfiguration.html#cfn-quicksight-dashboard-referencelinedataconfiguration-axisbinding
	//
	AxisBinding *string `field:"optional" json:"axisBinding" yaml:"axisBinding"`
	// The dynamic configuration of the reference line data configuration.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-dashboard-referencelinedataconfiguration.html#cfn-quicksight-dashboard-referencelinedataconfiguration-dynamicconfiguration
	//
	DynamicConfiguration interface{} `field:"optional" json:"dynamicConfiguration" yaml:"dynamicConfiguration"`
	// The series type of the reference line data configuration. Choose one of the following options:.
	//
	// - `BAR`
	// - `LINE`.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-dashboard-referencelinedataconfiguration.html#cfn-quicksight-dashboard-referencelinedataconfiguration-seriestype
	//
	SeriesType *string `field:"optional" json:"seriesType" yaml:"seriesType"`
	// The static data configuration of the reference line data configuration.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-dashboard-referencelinedataconfiguration.html#cfn-quicksight-dashboard-referencelinedataconfiguration-staticconfiguration
	//
	StaticConfiguration interface{} `field:"optional" json:"staticConfiguration" yaml:"staticConfiguration"`
}

