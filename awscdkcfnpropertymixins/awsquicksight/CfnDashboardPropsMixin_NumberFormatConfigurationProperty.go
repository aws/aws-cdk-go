package awsquicksight


// Formatting configuration for number fields.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { aws_quicksight as quicksight } from '@aws-cdk/cfn-property-mixins';
//   const numberFormatConfigurationProperty: quicksight.CfnDashboardPropsMixin.NumberFormatConfigurationProperty = {
//     formatConfiguration: {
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
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-dashboard-numberformatconfiguration.html
//
type CfnDashboardPropsMixin_NumberFormatConfigurationProperty struct {
	// The options that determine the numeric format configuration.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-dashboard-numberformatconfiguration.html#cfn-quicksight-dashboard-numberformatconfiguration-formatconfiguration
	//
	FormatConfiguration interface{} `field:"optional" json:"formatConfiguration" yaml:"formatConfiguration"`
}

