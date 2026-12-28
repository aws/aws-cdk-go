package awsquicksight


// The inline visualization of a specific type to display within a chart.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { aws_quicksight as quicksight } from '@aws-cdk/cfn-property-mixins';
//   const tableInlineVisualizationProperty: quicksight.CfnDashboardPropsMixin.TableInlineVisualizationProperty = {
//     dataBars: {
//       fieldId: 'fieldId',
//       negativeColor: 'negativeColor',
//       positiveColor: 'positiveColor',
//     },
//     sparklines: {
//       allPointsMarker: {
//         markerColor: 'markerColor',
//         markerShape: 'markerShape',
//         markerSize: 'markerSize',
//         markerVisibility: 'markerVisibility',
//       },
//       fieldId: 'fieldId',
//       lineColor: 'lineColor',
//       lineInterpolation: 'lineInterpolation',
//       maxValueMarker: {
//         markerColor: 'markerColor',
//         markerShape: 'markerShape',
//         markerSize: 'markerSize',
//         markerVisibility: 'markerVisibility',
//       },
//       minValueMarker: {
//         markerColor: 'markerColor',
//         markerShape: 'markerShape',
//         markerSize: 'markerSize',
//         markerVisibility: 'markerVisibility',
//       },
//       visualType: 'visualType',
//       xAxisField: {
//         categoricalDimensionField: {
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
//           hierarchyId: 'hierarchyId',
//         },
//         dateDimensionField: {
//           column: {
//             columnName: 'columnName',
//             dataSetIdentifier: 'dataSetIdentifier',
//             topicIdentifier: 'topicIdentifier',
//           },
//           dateGranularity: 'dateGranularity',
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
//           hierarchyId: 'hierarchyId',
//         },
//         numericalDimensionField: {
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
//           hierarchyId: 'hierarchyId',
//         },
//       },
//       yAxisBehavior: 'yAxisBehavior',
//     },
//   };
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-dashboard-tableinlinevisualization.html
//
type CfnDashboardPropsMixin_TableInlineVisualizationProperty struct {
	// The configuration of the inline visualization of the data bars within a chart.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-dashboard-tableinlinevisualization.html#cfn-quicksight-dashboard-tableinlinevisualization-databars
	//
	DataBars interface{} `field:"optional" json:"dataBars" yaml:"dataBars"`
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-dashboard-tableinlinevisualization.html#cfn-quicksight-dashboard-tableinlinevisualization-sparklines
	//
	Sparklines interface{} `field:"optional" json:"sparklines" yaml:"sparklines"`
}

