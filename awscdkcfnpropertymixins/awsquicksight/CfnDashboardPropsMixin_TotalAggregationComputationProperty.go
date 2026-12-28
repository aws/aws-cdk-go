package awsquicksight


// The total aggregation computation configuration.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { aws_quicksight as quicksight } from '@aws-cdk/cfn-property-mixins';
//   const totalAggregationComputationProperty: quicksight.CfnDashboardPropsMixin.TotalAggregationComputationProperty = {
//     computationId: 'computationId',
//     name: 'name',
//     value: {
//       calculatedMeasureField: {
//         expression: 'expression',
//         fieldId: 'fieldId',
//       },
//       categoricalMeasureField: {
//         aggregationFunction: 'aggregationFunction',
//         column: {
//           columnName: 'columnName',
//           dataSetIdentifier: 'dataSetIdentifier',
//           topicIdentifier: 'topicIdentifier',
//         },
//         fieldId: 'fieldId',
//         formatConfiguration: {
//           nullValueFormatConfiguration: {
//             nullString: 'nullString',
//           },
//           numericFormatConfiguration: {
//             currencyDisplayFormatConfiguration: {
//               decimalPlacesConfiguration: {
//                 decimalPlaces: 123,
//               },
//               negativeValueConfiguration: {
//                 displayMode: 'displayMode',
//               },
//               nullValueFormatConfiguration: {
//                 nullString: 'nullString',
//               },
//               numberScale: 'numberScale',
//               prefix: 'prefix',
//               separatorConfiguration: {
//                 decimalSeparator: 'decimalSeparator',
//                 thousandsSeparator: {
//                   groupingStyle: 'groupingStyle',
//                   symbol: 'symbol',
//                   visibility: 'visibility',
//                 },
//               },
//               suffix: 'suffix',
//               symbol: 'symbol',
//             },
//             numberDisplayFormatConfiguration: {
//               decimalPlacesConfiguration: {
//                 decimalPlaces: 123,
//               },
//               negativeValueConfiguration: {
//                 displayMode: 'displayMode',
//               },
//               nullValueFormatConfiguration: {
//                 nullString: 'nullString',
//               },
//               numberScale: 'numberScale',
//               prefix: 'prefix',
//               separatorConfiguration: {
//                 decimalSeparator: 'decimalSeparator',
//                 thousandsSeparator: {
//                   groupingStyle: 'groupingStyle',
//                   symbol: 'symbol',
//                   visibility: 'visibility',
//                 },
//               },
//               suffix: 'suffix',
//             },
//             percentageDisplayFormatConfiguration: {
//               decimalPlacesConfiguration: {
//                 decimalPlaces: 123,
//               },
//               negativeValueConfiguration: {
//                 displayMode: 'displayMode',
//               },
//               nullValueFormatConfiguration: {
//                 nullString: 'nullString',
//               },
//               prefix: 'prefix',
//               separatorConfiguration: {
//                 decimalSeparator: 'decimalSeparator',
//                 thousandsSeparator: {
//                   groupingStyle: 'groupingStyle',
//                   symbol: 'symbol',
//                   visibility: 'visibility',
//                 },
//               },
//               suffix: 'suffix',
//             },
//           },
//         },
//       },
//       dateMeasureField: {
//         aggregationFunction: 'aggregationFunction',
//         column: {
//           columnName: 'columnName',
//           dataSetIdentifier: 'dataSetIdentifier',
//           topicIdentifier: 'topicIdentifier',
//         },
//         fieldId: 'fieldId',
//         formatConfiguration: {
//           dateTimeFormat: 'dateTimeFormat',
//           nullValueFormatConfiguration: {
//             nullString: 'nullString',
//           },
//           numericFormatConfiguration: {
//             currencyDisplayFormatConfiguration: {
//               decimalPlacesConfiguration: {
//                 decimalPlaces: 123,
//               },
//               negativeValueConfiguration: {
//                 displayMode: 'displayMode',
//               },
//               nullValueFormatConfiguration: {
//                 nullString: 'nullString',
//               },
//               numberScale: 'numberScale',
//               prefix: 'prefix',
//               separatorConfiguration: {
//                 decimalSeparator: 'decimalSeparator',
//                 thousandsSeparator: {
//                   groupingStyle: 'groupingStyle',
//                   symbol: 'symbol',
//                   visibility: 'visibility',
//                 },
//               },
//               suffix: 'suffix',
//               symbol: 'symbol',
//             },
//             numberDisplayFormatConfiguration: {
//               decimalPlacesConfiguration: {
//                 decimalPlaces: 123,
//               },
//               negativeValueConfiguration: {
//                 displayMode: 'displayMode',
//               },
//               nullValueFormatConfiguration: {
//                 nullString: 'nullString',
//               },
//               numberScale: 'numberScale',
//               prefix: 'prefix',
//               separatorConfiguration: {
//                 decimalSeparator: 'decimalSeparator',
//                 thousandsSeparator: {
//                   groupingStyle: 'groupingStyle',
//                   symbol: 'symbol',
//                   visibility: 'visibility',
//                 },
//               },
//               suffix: 'suffix',
//             },
//             percentageDisplayFormatConfiguration: {
//               decimalPlacesConfiguration: {
//                 decimalPlaces: 123,
//               },
//               negativeValueConfiguration: {
//                 displayMode: 'displayMode',
//               },
//               nullValueFormatConfiguration: {
//                 nullString: 'nullString',
//               },
//               prefix: 'prefix',
//               separatorConfiguration: {
//                 decimalSeparator: 'decimalSeparator',
//                 thousandsSeparator: {
//                   groupingStyle: 'groupingStyle',
//                   symbol: 'symbol',
//                   visibility: 'visibility',
//                 },
//               },
//               suffix: 'suffix',
//             },
//           },
//         },
//       },
//       numericalMeasureField: {
//         aggregationFunction: {
//           percentileAggregation: {
//             percentileValue: 123,
//           },
//           simpleNumericalAggregation: 'simpleNumericalAggregation',
//         },
//         column: {
//           columnName: 'columnName',
//           dataSetIdentifier: 'dataSetIdentifier',
//           topicIdentifier: 'topicIdentifier',
//         },
//         fieldId: 'fieldId',
//         formatConfiguration: {
//           formatConfiguration: {
//             currencyDisplayFormatConfiguration: {
//               decimalPlacesConfiguration: {
//                 decimalPlaces: 123,
//               },
//               negativeValueConfiguration: {
//                 displayMode: 'displayMode',
//               },
//               nullValueFormatConfiguration: {
//                 nullString: 'nullString',
//               },
//               numberScale: 'numberScale',
//               prefix: 'prefix',
//               separatorConfiguration: {
//                 decimalSeparator: 'decimalSeparator',
//                 thousandsSeparator: {
//                   groupingStyle: 'groupingStyle',
//                   symbol: 'symbol',
//                   visibility: 'visibility',
//                 },
//               },
//               suffix: 'suffix',
//               symbol: 'symbol',
//             },
//             numberDisplayFormatConfiguration: {
//               decimalPlacesConfiguration: {
//                 decimalPlaces: 123,
//               },
//               negativeValueConfiguration: {
//                 displayMode: 'displayMode',
//               },
//               nullValueFormatConfiguration: {
//                 nullString: 'nullString',
//               },
//               numberScale: 'numberScale',
//               prefix: 'prefix',
//               separatorConfiguration: {
//                 decimalSeparator: 'decimalSeparator',
//                 thousandsSeparator: {
//                   groupingStyle: 'groupingStyle',
//                   symbol: 'symbol',
//                   visibility: 'visibility',
//                 },
//               },
//               suffix: 'suffix',
//             },
//             percentageDisplayFormatConfiguration: {
//               decimalPlacesConfiguration: {
//                 decimalPlaces: 123,
//               },
//               negativeValueConfiguration: {
//                 displayMode: 'displayMode',
//               },
//               nullValueFormatConfiguration: {
//                 nullString: 'nullString',
//               },
//               prefix: 'prefix',
//               separatorConfiguration: {
//                 decimalSeparator: 'decimalSeparator',
//                 thousandsSeparator: {
//                   groupingStyle: 'groupingStyle',
//                   symbol: 'symbol',
//                   visibility: 'visibility',
//                 },
//               },
//               suffix: 'suffix',
//             },
//           },
//         },
//       },
//     },
//   };
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-dashboard-totalaggregationcomputation.html
//
type CfnDashboardPropsMixin_TotalAggregationComputationProperty struct {
	// The ID for a computation.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-dashboard-totalaggregationcomputation.html#cfn-quicksight-dashboard-totalaggregationcomputation-computationid
	//
	ComputationId *string `field:"optional" json:"computationId" yaml:"computationId"`
	// The name of a computation.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-dashboard-totalaggregationcomputation.html#cfn-quicksight-dashboard-totalaggregationcomputation-name
	//
	Name *string `field:"optional" json:"name" yaml:"name"`
	// The value field that is used in a computation.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-dashboard-totalaggregationcomputation.html#cfn-quicksight-dashboard-totalaggregationcomputation-value
	//
	Value interface{} `field:"optional" json:"value" yaml:"value"`
}

