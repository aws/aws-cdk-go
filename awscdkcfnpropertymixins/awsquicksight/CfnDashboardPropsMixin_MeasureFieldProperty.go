package awsquicksight


// The measure (metric) type field.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { aws_quicksight as quicksight } from '@aws-cdk/cfn-property-mixins';
//   const measureFieldProperty: quicksight.CfnDashboardPropsMixin.MeasureFieldProperty = {
//     calculatedMeasureField: {
//       expression: 'expression',
//       fieldId: 'fieldId',
//     },
//     categoricalMeasureField: {
//       aggregationFunction: 'aggregationFunction',
//       column: {
//         columnName: 'columnName',
//         dataSetIdentifier: 'dataSetIdentifier',
//         topicIdentifier: 'topicIdentifier',
//       },
//       fieldId: 'fieldId',
//       formatConfiguration: {
//         nullValueFormatConfiguration: {
//           nullString: 'nullString',
//         },
//         numericFormatConfiguration: {
//           currencyDisplayFormatConfiguration: {
//             decimalPlacesConfiguration: {
//               decimalPlaces: 123,
//             },
//             negativeValueConfiguration: {
//               displayMode: 'displayMode',
//             },
//             nullValueFormatConfiguration: {
//               nullString: 'nullString',
//             },
//             numberScale: 'numberScale',
//             prefix: 'prefix',
//             separatorConfiguration: {
//               decimalSeparator: 'decimalSeparator',
//               thousandsSeparator: {
//                 groupingStyle: 'groupingStyle',
//                 symbol: 'symbol',
//                 visibility: 'visibility',
//               },
//             },
//             suffix: 'suffix',
//             symbol: 'symbol',
//           },
//           numberDisplayFormatConfiguration: {
//             decimalPlacesConfiguration: {
//               decimalPlaces: 123,
//             },
//             negativeValueConfiguration: {
//               displayMode: 'displayMode',
//             },
//             nullValueFormatConfiguration: {
//               nullString: 'nullString',
//             },
//             numberScale: 'numberScale',
//             prefix: 'prefix',
//             separatorConfiguration: {
//               decimalSeparator: 'decimalSeparator',
//               thousandsSeparator: {
//                 groupingStyle: 'groupingStyle',
//                 symbol: 'symbol',
//                 visibility: 'visibility',
//               },
//             },
//             suffix: 'suffix',
//           },
//           percentageDisplayFormatConfiguration: {
//             decimalPlacesConfiguration: {
//               decimalPlaces: 123,
//             },
//             negativeValueConfiguration: {
//               displayMode: 'displayMode',
//             },
//             nullValueFormatConfiguration: {
//               nullString: 'nullString',
//             },
//             prefix: 'prefix',
//             separatorConfiguration: {
//               decimalSeparator: 'decimalSeparator',
//               thousandsSeparator: {
//                 groupingStyle: 'groupingStyle',
//                 symbol: 'symbol',
//                 visibility: 'visibility',
//               },
//             },
//             suffix: 'suffix',
//           },
//         },
//       },
//     },
//     dateMeasureField: {
//       aggregationFunction: 'aggregationFunction',
//       column: {
//         columnName: 'columnName',
//         dataSetIdentifier: 'dataSetIdentifier',
//         topicIdentifier: 'topicIdentifier',
//       },
//       fieldId: 'fieldId',
//       formatConfiguration: {
//         dateTimeFormat: 'dateTimeFormat',
//         nullValueFormatConfiguration: {
//           nullString: 'nullString',
//         },
//         numericFormatConfiguration: {
//           currencyDisplayFormatConfiguration: {
//             decimalPlacesConfiguration: {
//               decimalPlaces: 123,
//             },
//             negativeValueConfiguration: {
//               displayMode: 'displayMode',
//             },
//             nullValueFormatConfiguration: {
//               nullString: 'nullString',
//             },
//             numberScale: 'numberScale',
//             prefix: 'prefix',
//             separatorConfiguration: {
//               decimalSeparator: 'decimalSeparator',
//               thousandsSeparator: {
//                 groupingStyle: 'groupingStyle',
//                 symbol: 'symbol',
//                 visibility: 'visibility',
//               },
//             },
//             suffix: 'suffix',
//             symbol: 'symbol',
//           },
//           numberDisplayFormatConfiguration: {
//             decimalPlacesConfiguration: {
//               decimalPlaces: 123,
//             },
//             negativeValueConfiguration: {
//               displayMode: 'displayMode',
//             },
//             nullValueFormatConfiguration: {
//               nullString: 'nullString',
//             },
//             numberScale: 'numberScale',
//             prefix: 'prefix',
//             separatorConfiguration: {
//               decimalSeparator: 'decimalSeparator',
//               thousandsSeparator: {
//                 groupingStyle: 'groupingStyle',
//                 symbol: 'symbol',
//                 visibility: 'visibility',
//               },
//             },
//             suffix: 'suffix',
//           },
//           percentageDisplayFormatConfiguration: {
//             decimalPlacesConfiguration: {
//               decimalPlaces: 123,
//             },
//             negativeValueConfiguration: {
//               displayMode: 'displayMode',
//             },
//             nullValueFormatConfiguration: {
//               nullString: 'nullString',
//             },
//             prefix: 'prefix',
//             separatorConfiguration: {
//               decimalSeparator: 'decimalSeparator',
//               thousandsSeparator: {
//                 groupingStyle: 'groupingStyle',
//                 symbol: 'symbol',
//                 visibility: 'visibility',
//               },
//             },
//             suffix: 'suffix',
//           },
//         },
//       },
//     },
//     numericalMeasureField: {
//       aggregationFunction: {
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
//       fieldId: 'fieldId',
//       formatConfiguration: {
//         formatConfiguration: {
//           currencyDisplayFormatConfiguration: {
//             decimalPlacesConfiguration: {
//               decimalPlaces: 123,
//             },
//             negativeValueConfiguration: {
//               displayMode: 'displayMode',
//             },
//             nullValueFormatConfiguration: {
//               nullString: 'nullString',
//             },
//             numberScale: 'numberScale',
//             prefix: 'prefix',
//             separatorConfiguration: {
//               decimalSeparator: 'decimalSeparator',
//               thousandsSeparator: {
//                 groupingStyle: 'groupingStyle',
//                 symbol: 'symbol',
//                 visibility: 'visibility',
//               },
//             },
//             suffix: 'suffix',
//             symbol: 'symbol',
//           },
//           numberDisplayFormatConfiguration: {
//             decimalPlacesConfiguration: {
//               decimalPlaces: 123,
//             },
//             negativeValueConfiguration: {
//               displayMode: 'displayMode',
//             },
//             nullValueFormatConfiguration: {
//               nullString: 'nullString',
//             },
//             numberScale: 'numberScale',
//             prefix: 'prefix',
//             separatorConfiguration: {
//               decimalSeparator: 'decimalSeparator',
//               thousandsSeparator: {
//                 groupingStyle: 'groupingStyle',
//                 symbol: 'symbol',
//                 visibility: 'visibility',
//               },
//             },
//             suffix: 'suffix',
//           },
//           percentageDisplayFormatConfiguration: {
//             decimalPlacesConfiguration: {
//               decimalPlaces: 123,
//             },
//             negativeValueConfiguration: {
//               displayMode: 'displayMode',
//             },
//             nullValueFormatConfiguration: {
//               nullString: 'nullString',
//             },
//             prefix: 'prefix',
//             separatorConfiguration: {
//               decimalSeparator: 'decimalSeparator',
//               thousandsSeparator: {
//                 groupingStyle: 'groupingStyle',
//                 symbol: 'symbol',
//                 visibility: 'visibility',
//               },
//             },
//             suffix: 'suffix',
//           },
//         },
//       },
//     },
//   };
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-dashboard-measurefield.html
//
type CfnDashboardPropsMixin_MeasureFieldProperty struct {
	// The calculated measure field only used in pivot tables.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-dashboard-measurefield.html#cfn-quicksight-dashboard-measurefield-calculatedmeasurefield
	//
	CalculatedMeasureField interface{} `field:"optional" json:"calculatedMeasureField" yaml:"calculatedMeasureField"`
	// The measure type field with categorical type columns.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-dashboard-measurefield.html#cfn-quicksight-dashboard-measurefield-categoricalmeasurefield
	//
	CategoricalMeasureField interface{} `field:"optional" json:"categoricalMeasureField" yaml:"categoricalMeasureField"`
	// The measure type field with date type columns.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-dashboard-measurefield.html#cfn-quicksight-dashboard-measurefield-datemeasurefield
	//
	DateMeasureField interface{} `field:"optional" json:"dateMeasureField" yaml:"dateMeasureField"`
	// The measure type field with numerical type columns.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-dashboard-measurefield.html#cfn-quicksight-dashboard-measurefield-numericalmeasurefield
	//
	NumericalMeasureField interface{} `field:"optional" json:"numericalMeasureField" yaml:"numericalMeasureField"`
}

