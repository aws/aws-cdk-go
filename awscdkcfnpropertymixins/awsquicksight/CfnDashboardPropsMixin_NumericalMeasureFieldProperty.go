package awsquicksight


// The measure type field with numerical type columns.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { aws_quicksight as quicksight } from '@aws-cdk/cfn-property-mixins';
//   const numericalMeasureFieldProperty: quicksight.CfnDashboardPropsMixin.NumericalMeasureFieldProperty = {
//     aggregationFunction: {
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
//     fieldId: 'fieldId',
//     formatConfiguration: {
//       formatConfiguration: {
//         currencyDisplayFormatConfiguration: {
//           decimalPlacesConfiguration: {
//             decimalPlaces: 123,
//           },
//           negativeValueConfiguration: {
//             displayMode: 'displayMode',
//           },
//           nullValueFormatConfiguration: {
//             nullString: 'nullString',
//           },
//           numberScale: 'numberScale',
//           prefix: 'prefix',
//           separatorConfiguration: {
//             decimalSeparator: 'decimalSeparator',
//             thousandsSeparator: {
//               groupingStyle: 'groupingStyle',
//               symbol: 'symbol',
//               visibility: 'visibility',
//             },
//           },
//           suffix: 'suffix',
//           symbol: 'symbol',
//         },
//         numberDisplayFormatConfiguration: {
//           decimalPlacesConfiguration: {
//             decimalPlaces: 123,
//           },
//           negativeValueConfiguration: {
//             displayMode: 'displayMode',
//           },
//           nullValueFormatConfiguration: {
//             nullString: 'nullString',
//           },
//           numberScale: 'numberScale',
//           prefix: 'prefix',
//           separatorConfiguration: {
//             decimalSeparator: 'decimalSeparator',
//             thousandsSeparator: {
//               groupingStyle: 'groupingStyle',
//               symbol: 'symbol',
//               visibility: 'visibility',
//             },
//           },
//           suffix: 'suffix',
//         },
//         percentageDisplayFormatConfiguration: {
//           decimalPlacesConfiguration: {
//             decimalPlaces: 123,
//           },
//           negativeValueConfiguration: {
//             displayMode: 'displayMode',
//           },
//           nullValueFormatConfiguration: {
//             nullString: 'nullString',
//           },
//           prefix: 'prefix',
//           separatorConfiguration: {
//             decimalSeparator: 'decimalSeparator',
//             thousandsSeparator: {
//               groupingStyle: 'groupingStyle',
//               symbol: 'symbol',
//               visibility: 'visibility',
//             },
//           },
//           suffix: 'suffix',
//         },
//       },
//     },
//   };
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-dashboard-numericalmeasurefield.html
//
type CfnDashboardPropsMixin_NumericalMeasureFieldProperty struct {
	// The aggregation function of the measure field.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-dashboard-numericalmeasurefield.html#cfn-quicksight-dashboard-numericalmeasurefield-aggregationfunction
	//
	AggregationFunction interface{} `field:"optional" json:"aggregationFunction" yaml:"aggregationFunction"`
	// The column that is used in the `NumericalMeasureField` .
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-dashboard-numericalmeasurefield.html#cfn-quicksight-dashboard-numericalmeasurefield-column
	//
	Column interface{} `field:"optional" json:"column" yaml:"column"`
	// The custom field ID.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-dashboard-numericalmeasurefield.html#cfn-quicksight-dashboard-numericalmeasurefield-fieldid
	//
	FieldId *string `field:"optional" json:"fieldId" yaml:"fieldId"`
	// The format configuration of the field.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-dashboard-numericalmeasurefield.html#cfn-quicksight-dashboard-numericalmeasurefield-formatconfiguration
	//
	FormatConfiguration interface{} `field:"optional" json:"formatConfiguration" yaml:"formatConfiguration"`
}

