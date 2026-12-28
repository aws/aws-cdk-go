package awsquicksight


// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { aws_quicksight as quicksight } from '@aws-cdk/cfn-property-mixins';
//   const sparklinesOptionsProperty: quicksight.CfnAnalysisPropsMixin.SparklinesOptionsProperty = {
//     allPointsMarker: {
//       markerColor: 'markerColor',
//       markerShape: 'markerShape',
//       markerSize: 'markerSize',
//       markerVisibility: 'markerVisibility',
//     },
//     fieldId: 'fieldId',
//     lineColor: 'lineColor',
//     lineInterpolation: 'lineInterpolation',
//     maxValueMarker: {
//       markerColor: 'markerColor',
//       markerShape: 'markerShape',
//       markerSize: 'markerSize',
//       markerVisibility: 'markerVisibility',
//     },
//     minValueMarker: {
//       markerColor: 'markerColor',
//       markerShape: 'markerShape',
//       markerSize: 'markerSize',
//       markerVisibility: 'markerVisibility',
//     },
//     visualType: 'visualType',
//     xAxisField: {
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
//     yAxisBehavior: 'yAxisBehavior',
//   };
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-analysis-sparklinesoptions.html
//
type CfnAnalysisPropsMixin_SparklinesOptionsProperty struct {
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-analysis-sparklinesoptions.html#cfn-quicksight-analysis-sparklinesoptions-allpointsmarker
	//
	AllPointsMarker interface{} `field:"optional" json:"allPointsMarker" yaml:"allPointsMarker"`
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-analysis-sparklinesoptions.html#cfn-quicksight-analysis-sparklinesoptions-fieldid
	//
	FieldId *string `field:"optional" json:"fieldId" yaml:"fieldId"`
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-analysis-sparklinesoptions.html#cfn-quicksight-analysis-sparklinesoptions-linecolor
	//
	LineColor *string `field:"optional" json:"lineColor" yaml:"lineColor"`
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-analysis-sparklinesoptions.html#cfn-quicksight-analysis-sparklinesoptions-lineinterpolation
	//
	LineInterpolation *string `field:"optional" json:"lineInterpolation" yaml:"lineInterpolation"`
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-analysis-sparklinesoptions.html#cfn-quicksight-analysis-sparklinesoptions-maxvaluemarker
	//
	MaxValueMarker interface{} `field:"optional" json:"maxValueMarker" yaml:"maxValueMarker"`
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-analysis-sparklinesoptions.html#cfn-quicksight-analysis-sparklinesoptions-minvaluemarker
	//
	MinValueMarker interface{} `field:"optional" json:"minValueMarker" yaml:"minValueMarker"`
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-analysis-sparklinesoptions.html#cfn-quicksight-analysis-sparklinesoptions-visualtype
	//
	VisualType *string `field:"optional" json:"visualType" yaml:"visualType"`
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-analysis-sparklinesoptions.html#cfn-quicksight-analysis-sparklinesoptions-xaxisfield
	//
	XAxisField interface{} `field:"optional" json:"xAxisField" yaml:"xAxisField"`
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-analysis-sparklinesoptions.html#cfn-quicksight-analysis-sparklinesoptions-yaxisbehavior
	//
	YAxisBehavior *string `field:"optional" json:"yAxisBehavior" yaml:"yAxisBehavior"`
}

