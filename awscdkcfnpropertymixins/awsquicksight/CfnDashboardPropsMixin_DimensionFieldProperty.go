package awsquicksight


// The dimension type field.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { aws_quicksight as quicksight } from '@aws-cdk/cfn-property-mixins';
//   const dimensionFieldProperty: quicksight.CfnDashboardPropsMixin.DimensionFieldProperty = {
//     categoricalDimensionField: {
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
//       hierarchyId: 'hierarchyId',
//     },
//     dateDimensionField: {
//       column: {
//         columnName: 'columnName',
//         dataSetIdentifier: 'dataSetIdentifier',
//         topicIdentifier: 'topicIdentifier',
//       },
//       dateGranularity: 'dateGranularity',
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
//       hierarchyId: 'hierarchyId',
//     },
//     numericalDimensionField: {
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
//       hierarchyId: 'hierarchyId',
//     },
//   };
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-dashboard-dimensionfield.html
//
type CfnDashboardPropsMixin_DimensionFieldProperty struct {
	// The dimension type field with categorical type columns.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-dashboard-dimensionfield.html#cfn-quicksight-dashboard-dimensionfield-categoricaldimensionfield
	//
	CategoricalDimensionField interface{} `field:"optional" json:"categoricalDimensionField" yaml:"categoricalDimensionField"`
	// The dimension type field with date type columns.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-dashboard-dimensionfield.html#cfn-quicksight-dashboard-dimensionfield-datedimensionfield
	//
	DateDimensionField interface{} `field:"optional" json:"dateDimensionField" yaml:"dateDimensionField"`
	// The dimension type field with numerical type columns.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-dashboard-dimensionfield.html#cfn-quicksight-dashboard-dimensionfield-numericaldimensionfield
	//
	NumericalDimensionField interface{} `field:"optional" json:"numericalDimensionField" yaml:"numericalDimensionField"`
}

