package awsquicksight


// The unaggregated field well for the table.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { aws_quicksight as quicksight } from '@aws-cdk/cfn-property-mixins';
//   const tableUnaggregatedFieldWellsProperty: quicksight.CfnDashboardPropsMixin.TableUnaggregatedFieldWellsProperty = {
//     values: [{
//       column: {
//         columnName: 'columnName',
//         dataSetIdentifier: 'dataSetIdentifier',
//         topicIdentifier: 'topicIdentifier',
//       },
//       fieldId: 'fieldId',
//       formatConfiguration: {
//         dateTimeFormatConfiguration: {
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
//         numberFormatConfiguration: {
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
//         stringFormatConfiguration: {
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
//     }],
//   };
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-dashboard-tableunaggregatedfieldwells.html
//
type CfnDashboardPropsMixin_TableUnaggregatedFieldWellsProperty struct {
	// The values field well for a pivot table.
	//
	// Values are unaggregated for an unaggregated table.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-dashboard-tableunaggregatedfieldwells.html#cfn-quicksight-dashboard-tableunaggregatedfieldwells-values
	//
	Values interface{} `field:"optional" json:"values" yaml:"values"`
}

