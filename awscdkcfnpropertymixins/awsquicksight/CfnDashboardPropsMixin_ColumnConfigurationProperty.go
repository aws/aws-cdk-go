package awsquicksight


// The general configuration of a column.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { aws_quicksight as quicksight } from '@aws-cdk/cfn-property-mixins';
//   const columnConfigurationProperty: quicksight.CfnDashboardPropsMixin.ColumnConfigurationProperty = {
//     colorsConfiguration: {
//       customColors: [{
//         color: 'color',
//         fieldValue: 'fieldValue',
//         specialValue: 'specialValue',
//       }],
//     },
//     column: {
//       columnName: 'columnName',
//       dataSetIdentifier: 'dataSetIdentifier',
//       topicIdentifier: 'topicIdentifier',
//     },
//     decalSettingsConfiguration: {
//       customDecalSettings: [{
//         decalColor: 'decalColor',
//         decalPatternType: 'decalPatternType',
//         decalStyleType: 'decalStyleType',
//         decalVisibility: 'decalVisibility',
//         elementValue: 'elementValue',
//       }],
//     },
//     formatConfiguration: {
//       dateTimeFormatConfiguration: {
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
//       numberFormatConfiguration: {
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
//       stringFormatConfiguration: {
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
//     role: 'role',
//   };
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-dashboard-columnconfiguration.html
//
type CfnDashboardPropsMixin_ColumnConfigurationProperty struct {
	// The color configurations of the column.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-dashboard-columnconfiguration.html#cfn-quicksight-dashboard-columnconfiguration-colorsconfiguration
	//
	ColorsConfiguration interface{} `field:"optional" json:"colorsConfiguration" yaml:"colorsConfiguration"`
	// The column.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-dashboard-columnconfiguration.html#cfn-quicksight-dashboard-columnconfiguration-column
	//
	Column interface{} `field:"optional" json:"column" yaml:"column"`
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-dashboard-columnconfiguration.html#cfn-quicksight-dashboard-columnconfiguration-decalsettingsconfiguration
	//
	DecalSettingsConfiguration interface{} `field:"optional" json:"decalSettingsConfiguration" yaml:"decalSettingsConfiguration"`
	// The format configuration of a column.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-dashboard-columnconfiguration.html#cfn-quicksight-dashboard-columnconfiguration-formatconfiguration
	//
	FormatConfiguration interface{} `field:"optional" json:"formatConfiguration" yaml:"formatConfiguration"`
	// The role of the column.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-dashboard-columnconfiguration.html#cfn-quicksight-dashboard-columnconfiguration-role
	//
	Role *string `field:"optional" json:"role" yaml:"role"`
}

