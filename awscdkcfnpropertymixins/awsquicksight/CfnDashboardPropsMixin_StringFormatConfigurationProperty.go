package awsquicksight


// Formatting configuration for string fields.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { aws_quicksight as quicksight } from '@aws-cdk/cfn-property-mixins';
//   const stringFormatConfigurationProperty: quicksight.CfnDashboardPropsMixin.StringFormatConfigurationProperty = {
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
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-dashboard-stringformatconfiguration.html
//
type CfnDashboardPropsMixin_StringFormatConfigurationProperty struct {
	// The options that determine the null value format configuration.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-dashboard-stringformatconfiguration.html#cfn-quicksight-dashboard-stringformatconfiguration-nullvalueformatconfiguration
	//
	NullValueFormatConfiguration interface{} `field:"optional" json:"nullValueFormatConfiguration" yaml:"nullValueFormatConfiguration"`
	// The formatting configuration for numeric strings.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-dashboard-stringformatconfiguration.html#cfn-quicksight-dashboard-stringformatconfiguration-numericformatconfiguration
	//
	NumericFormatConfiguration interface{} `field:"optional" json:"numericFormatConfiguration" yaml:"numericFormatConfiguration"`
}

