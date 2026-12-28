package awsquicksight


// The unique values computation configuration.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { aws_quicksight as quicksight } from '@aws-cdk/cfn-property-mixins';
//   const uniqueValuesComputationProperty: quicksight.CfnDashboardPropsMixin.UniqueValuesComputationProperty = {
//     category: {
//       categoricalDimensionField: {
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
//         hierarchyId: 'hierarchyId',
//       },
//       dateDimensionField: {
//         column: {
//           columnName: 'columnName',
//           dataSetIdentifier: 'dataSetIdentifier',
//           topicIdentifier: 'topicIdentifier',
//         },
//         dateGranularity: 'dateGranularity',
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
//         hierarchyId: 'hierarchyId',
//       },
//       numericalDimensionField: {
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
//         hierarchyId: 'hierarchyId',
//       },
//     },
//     computationId: 'computationId',
//     name: 'name',
//   };
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-dashboard-uniquevaluescomputation.html
//
type CfnDashboardPropsMixin_UniqueValuesComputationProperty struct {
	// The category field that is used in a computation.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-dashboard-uniquevaluescomputation.html#cfn-quicksight-dashboard-uniquevaluescomputation-category
	//
	Category interface{} `field:"optional" json:"category" yaml:"category"`
	// The ID for a computation.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-dashboard-uniquevaluescomputation.html#cfn-quicksight-dashboard-uniquevaluescomputation-computationid
	//
	ComputationId *string `field:"optional" json:"computationId" yaml:"computationId"`
	// The name of a computation.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-dashboard-uniquevaluescomputation.html#cfn-quicksight-dashboard-uniquevaluescomputation-name
	//
	Name *string `field:"optional" json:"name" yaml:"name"`
}

