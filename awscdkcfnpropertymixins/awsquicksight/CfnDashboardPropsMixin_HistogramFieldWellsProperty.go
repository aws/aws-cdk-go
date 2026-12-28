package awsquicksight


// The field well configuration of a histogram.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { aws_quicksight as quicksight } from '@aws-cdk/cfn-property-mixins';
//   const histogramFieldWellsProperty: quicksight.CfnDashboardPropsMixin.HistogramFieldWellsProperty = {
//     histogramAggregatedFieldWells: {
//       values: [{
//         calculatedMeasureField: {
//           expression: 'expression',
//           fieldId: 'fieldId',
//         },
//         categoricalMeasureField: {
//           aggregationFunction: 'aggregationFunction',
//           column: {
//             columnName: 'columnName',
//             dataSetIdentifier: 'dataSetIdentifier',
//             topicIdentifier: 'topicIdentifier',
//           },
//           fieldId: 'fieldId',
//           formatConfiguration: {
//             nullValueFormatConfiguration: {
//               nullString: 'nullString',
//             },
//             numericFormatConfiguration: {
//               currencyDisplayFormatConfiguration: {
//                 decimalPlacesConfiguration: {
//                   decimalPlaces: 123,
//                 },
//                 negativeValueConfiguration: {
//                   displayMode: 'displayMode',
//                 },
//                 nullValueFormatConfiguration: {
//                   nullString: 'nullString',
//                 },
//                 numberScale: 'numberScale',
//                 prefix: 'prefix',
//                 separatorConfiguration: {
//                   decimalSeparator: 'decimalSeparator',
//                   thousandsSeparator: {
//                     groupingStyle: 'groupingStyle',
//                     symbol: 'symbol',
//                     visibility: 'visibility',
//                   },
//                 },
//                 suffix: 'suffix',
//                 symbol: 'symbol',
//               },
//               numberDisplayFormatConfiguration: {
//                 decimalPlacesConfiguration: {
//                   decimalPlaces: 123,
//                 },
//                 negativeValueConfiguration: {
//                   displayMode: 'displayMode',
//                 },
//                 nullValueFormatConfiguration: {
//                   nullString: 'nullString',
//                 },
//                 numberScale: 'numberScale',
//                 prefix: 'prefix',
//                 separatorConfiguration: {
//                   decimalSeparator: 'decimalSeparator',
//                   thousandsSeparator: {
//                     groupingStyle: 'groupingStyle',
//                     symbol: 'symbol',
//                     visibility: 'visibility',
//                   },
//                 },
//                 suffix: 'suffix',
//               },
//               percentageDisplayFormatConfiguration: {
//                 decimalPlacesConfiguration: {
//                   decimalPlaces: 123,
//                 },
//                 negativeValueConfiguration: {
//                   displayMode: 'displayMode',
//                 },
//                 nullValueFormatConfiguration: {
//                   nullString: 'nullString',
//                 },
//                 prefix: 'prefix',
//                 separatorConfiguration: {
//                   decimalSeparator: 'decimalSeparator',
//                   thousandsSeparator: {
//                     groupingStyle: 'groupingStyle',
//                     symbol: 'symbol',
//                     visibility: 'visibility',
//                   },
//                 },
//                 suffix: 'suffix',
//               },
//             },
//           },
//         },
//         dateMeasureField: {
//           aggregationFunction: 'aggregationFunction',
//           column: {
//             columnName: 'columnName',
//             dataSetIdentifier: 'dataSetIdentifier',
//             topicIdentifier: 'topicIdentifier',
//           },
//           fieldId: 'fieldId',
//           formatConfiguration: {
//             dateTimeFormat: 'dateTimeFormat',
//             nullValueFormatConfiguration: {
//               nullString: 'nullString',
//             },
//             numericFormatConfiguration: {
//               currencyDisplayFormatConfiguration: {
//                 decimalPlacesConfiguration: {
//                   decimalPlaces: 123,
//                 },
//                 negativeValueConfiguration: {
//                   displayMode: 'displayMode',
//                 },
//                 nullValueFormatConfiguration: {
//                   nullString: 'nullString',
//                 },
//                 numberScale: 'numberScale',
//                 prefix: 'prefix',
//                 separatorConfiguration: {
//                   decimalSeparator: 'decimalSeparator',
//                   thousandsSeparator: {
//                     groupingStyle: 'groupingStyle',
//                     symbol: 'symbol',
//                     visibility: 'visibility',
//                   },
//                 },
//                 suffix: 'suffix',
//                 symbol: 'symbol',
//               },
//               numberDisplayFormatConfiguration: {
//                 decimalPlacesConfiguration: {
//                   decimalPlaces: 123,
//                 },
//                 negativeValueConfiguration: {
//                   displayMode: 'displayMode',
//                 },
//                 nullValueFormatConfiguration: {
//                   nullString: 'nullString',
//                 },
//                 numberScale: 'numberScale',
//                 prefix: 'prefix',
//                 separatorConfiguration: {
//                   decimalSeparator: 'decimalSeparator',
//                   thousandsSeparator: {
//                     groupingStyle: 'groupingStyle',
//                     symbol: 'symbol',
//                     visibility: 'visibility',
//                   },
//                 },
//                 suffix: 'suffix',
//               },
//               percentageDisplayFormatConfiguration: {
//                 decimalPlacesConfiguration: {
//                   decimalPlaces: 123,
//                 },
//                 negativeValueConfiguration: {
//                   displayMode: 'displayMode',
//                 },
//                 nullValueFormatConfiguration: {
//                   nullString: 'nullString',
//                 },
//                 prefix: 'prefix',
//                 separatorConfiguration: {
//                   decimalSeparator: 'decimalSeparator',
//                   thousandsSeparator: {
//                     groupingStyle: 'groupingStyle',
//                     symbol: 'symbol',
//                     visibility: 'visibility',
//                   },
//                 },
//                 suffix: 'suffix',
//               },
//             },
//           },
//         },
//         numericalMeasureField: {
//           aggregationFunction: {
//             percentileAggregation: {
//               percentileValue: 123,
//             },
//             simpleNumericalAggregation: 'simpleNumericalAggregation',
//           },
//           column: {
//             columnName: 'columnName',
//             dataSetIdentifier: 'dataSetIdentifier',
//             topicIdentifier: 'topicIdentifier',
//           },
//           fieldId: 'fieldId',
//           formatConfiguration: {
//             formatConfiguration: {
//               currencyDisplayFormatConfiguration: {
//                 decimalPlacesConfiguration: {
//                   decimalPlaces: 123,
//                 },
//                 negativeValueConfiguration: {
//                   displayMode: 'displayMode',
//                 },
//                 nullValueFormatConfiguration: {
//                   nullString: 'nullString',
//                 },
//                 numberScale: 'numberScale',
//                 prefix: 'prefix',
//                 separatorConfiguration: {
//                   decimalSeparator: 'decimalSeparator',
//                   thousandsSeparator: {
//                     groupingStyle: 'groupingStyle',
//                     symbol: 'symbol',
//                     visibility: 'visibility',
//                   },
//                 },
//                 suffix: 'suffix',
//                 symbol: 'symbol',
//               },
//               numberDisplayFormatConfiguration: {
//                 decimalPlacesConfiguration: {
//                   decimalPlaces: 123,
//                 },
//                 negativeValueConfiguration: {
//                   displayMode: 'displayMode',
//                 },
//                 nullValueFormatConfiguration: {
//                   nullString: 'nullString',
//                 },
//                 numberScale: 'numberScale',
//                 prefix: 'prefix',
//                 separatorConfiguration: {
//                   decimalSeparator: 'decimalSeparator',
//                   thousandsSeparator: {
//                     groupingStyle: 'groupingStyle',
//                     symbol: 'symbol',
//                     visibility: 'visibility',
//                   },
//                 },
//                 suffix: 'suffix',
//               },
//               percentageDisplayFormatConfiguration: {
//                 decimalPlacesConfiguration: {
//                   decimalPlaces: 123,
//                 },
//                 negativeValueConfiguration: {
//                   displayMode: 'displayMode',
//                 },
//                 nullValueFormatConfiguration: {
//                   nullString: 'nullString',
//                 },
//                 prefix: 'prefix',
//                 separatorConfiguration: {
//                   decimalSeparator: 'decimalSeparator',
//                   thousandsSeparator: {
//                     groupingStyle: 'groupingStyle',
//                     symbol: 'symbol',
//                     visibility: 'visibility',
//                   },
//                 },
//                 suffix: 'suffix',
//               },
//             },
//           },
//         },
//       }],
//     },
//   };
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-dashboard-histogramfieldwells.html
//
type CfnDashboardPropsMixin_HistogramFieldWellsProperty struct {
	// The field well configuration of a histogram.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-dashboard-histogramfieldwells.html#cfn-quicksight-dashboard-histogramfieldwells-histogramaggregatedfieldwells
	//
	HistogramAggregatedFieldWells interface{} `field:"optional" json:"histogramAggregatedFieldWells" yaml:"histogramAggregatedFieldWells"`
}

