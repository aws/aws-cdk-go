package awsquicksight


// Formatting configuration for `DateTime` fields.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { aws_quicksight as quicksight } from '@aws-cdk/cfn-property-mixins';
//   const dateTimeFormatConfigurationProperty: quicksight.CfnDashboardPropsMixin.DateTimeFormatConfigurationProperty = {
//     dateTimeFormat: 'dateTimeFormat',
//     nullValueFormatConfiguration: {
//       nullString: 'nullString',
//     },
//     numericFormatConfiguration: {
//       currencyDisplayFormatConfiguration: {
//         decimalPlacesConfiguration: {
//           decimalPlaces: 123,
//         },
//         negativeValueConfiguration: {
//           displayMode: 'displayMode',
//         },
//         nullValueFormatConfiguration: {
//           nullString: 'nullString',
//         },
//         numberScale: 'numberScale',
//         prefix: 'prefix',
//         separatorConfiguration: {
//           decimalSeparator: 'decimalSeparator',
//           thousandsSeparator: {
//             groupingStyle: 'groupingStyle',
//             symbol: 'symbol',
//             visibility: 'visibility',
//           },
//         },
//         suffix: 'suffix',
//         symbol: 'symbol',
//       },
//       numberDisplayFormatConfiguration: {
//         decimalPlacesConfiguration: {
//           decimalPlaces: 123,
//         },
//         negativeValueConfiguration: {
//           displayMode: 'displayMode',
//         },
//         nullValueFormatConfiguration: {
//           nullString: 'nullString',
//         },
//         numberScale: 'numberScale',
//         prefix: 'prefix',
//         separatorConfiguration: {
//           decimalSeparator: 'decimalSeparator',
//           thousandsSeparator: {
//             groupingStyle: 'groupingStyle',
//             symbol: 'symbol',
//             visibility: 'visibility',
//           },
//         },
//         suffix: 'suffix',
//       },
//       percentageDisplayFormatConfiguration: {
//         decimalPlacesConfiguration: {
//           decimalPlaces: 123,
//         },
//         negativeValueConfiguration: {
//           displayMode: 'displayMode',
//         },
//         nullValueFormatConfiguration: {
//           nullString: 'nullString',
//         },
//         prefix: 'prefix',
//         separatorConfiguration: {
//           decimalSeparator: 'decimalSeparator',
//           thousandsSeparator: {
//             groupingStyle: 'groupingStyle',
//             symbol: 'symbol',
//             visibility: 'visibility',
//           },
//         },
//         suffix: 'suffix',
//       },
//     },
//   };
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-dashboard-datetimeformatconfiguration.html
//
type CfnDashboardPropsMixin_DateTimeFormatConfigurationProperty struct {
	// Determines the `DateTime` format.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-dashboard-datetimeformatconfiguration.html#cfn-quicksight-dashboard-datetimeformatconfiguration-datetimeformat
	//
	DateTimeFormat *string `field:"optional" json:"dateTimeFormat" yaml:"dateTimeFormat"`
	// The options that determine the null value format configuration.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-dashboard-datetimeformatconfiguration.html#cfn-quicksight-dashboard-datetimeformatconfiguration-nullvalueformatconfiguration
	//
	NullValueFormatConfiguration interface{} `field:"optional" json:"nullValueFormatConfiguration" yaml:"nullValueFormatConfiguration"`
	// The formatting configuration for numeric `DateTime` fields.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-dashboard-datetimeformatconfiguration.html#cfn-quicksight-dashboard-datetimeformatconfiguration-numericformatconfiguration
	//
	NumericFormatConfiguration interface{} `field:"optional" json:"numericFormatConfiguration" yaml:"numericFormatConfiguration"`
}

