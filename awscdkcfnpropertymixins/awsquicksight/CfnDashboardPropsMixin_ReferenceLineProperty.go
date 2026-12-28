package awsquicksight


// The reference line visual display options.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { aws_quicksight as quicksight } from '@aws-cdk/cfn-property-mixins';
//   const referenceLineProperty: quicksight.CfnDashboardPropsMixin.ReferenceLineProperty = {
//     dataConfiguration: {
//       axisBinding: 'axisBinding',
//       dynamicConfiguration: {
//         calculation: {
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
//         measureAggregationFunction: {
//           attributeAggregationFunction: {
//             simpleAttributeAggregation: 'simpleAttributeAggregation',
//             valueForMultipleValues: 'valueForMultipleValues',
//           },
//           categoricalAggregationFunction: 'categoricalAggregationFunction',
//           dateAggregationFunction: 'dateAggregationFunction',
//           numericalAggregationFunction: {
//             percentileAggregation: {
//               percentileValue: 123,
//             },
//             simpleNumericalAggregation: 'simpleNumericalAggregation',
//           },
//         },
//       },
//       seriesType: 'seriesType',
//       staticConfiguration: {
//         value: 123,
//       },
//     },
//     labelConfiguration: {
//       customLabelConfiguration: {
//         customLabel: 'customLabel',
//       },
//       fontColor: 'fontColor',
//       fontConfiguration: {
//         fontColor: 'fontColor',
//         fontDecoration: 'fontDecoration',
//         fontFamily: 'fontFamily',
//         fontSize: {
//           absolute: 'absolute',
//           relative: 'relative',
//         },
//         fontStyle: 'fontStyle',
//         fontWeight: {
//           name: 'name',
//         },
//       },
//       horizontalPosition: 'horizontalPosition',
//       valueLabelConfiguration: {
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
//         relativePosition: 'relativePosition',
//       },
//       verticalPosition: 'verticalPosition',
//     },
//     status: 'status',
//     styleConfiguration: {
//       color: 'color',
//       pattern: 'pattern',
//     },
//   };
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-dashboard-referenceline.html
//
type CfnDashboardPropsMixin_ReferenceLineProperty struct {
	// The data configuration of the reference line.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-dashboard-referenceline.html#cfn-quicksight-dashboard-referenceline-dataconfiguration
	//
	DataConfiguration interface{} `field:"optional" json:"dataConfiguration" yaml:"dataConfiguration"`
	// The label configuration of the reference line.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-dashboard-referenceline.html#cfn-quicksight-dashboard-referenceline-labelconfiguration
	//
	LabelConfiguration interface{} `field:"optional" json:"labelConfiguration" yaml:"labelConfiguration"`
	// The status of the reference line. Choose one of the following options:.
	//
	// - `ENABLE`
	// - `DISABLE`.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-dashboard-referenceline.html#cfn-quicksight-dashboard-referenceline-status
	//
	Status *string `field:"optional" json:"status" yaml:"status"`
	// The style configuration of the reference line.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-dashboard-referenceline.html#cfn-quicksight-dashboard-referenceline-styleconfiguration
	//
	StyleConfiguration interface{} `field:"optional" json:"styleConfiguration" yaml:"styleConfiguration"`
}

