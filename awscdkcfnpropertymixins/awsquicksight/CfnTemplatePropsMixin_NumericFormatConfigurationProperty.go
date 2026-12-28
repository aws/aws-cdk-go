package awsquicksight


// The options that determine the numeric format configuration.
//
// This is a union type structure. For this structure to be valid, only one of the attributes can be defined.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { aws_quicksight as quicksight } from '@aws-cdk/cfn-property-mixins';
//   const numericFormatConfigurationProperty: quicksight.CfnTemplatePropsMixin.NumericFormatConfigurationProperty = {
//     currencyDisplayFormatConfiguration: {
//       decimalPlacesConfiguration: {
//         decimalPlaces: 123,
//       },
//       negativeValueConfiguration: {
//         displayMode: 'displayMode',
//       },
//       nullValueFormatConfiguration: {
//         nullString: 'nullString',
//       },
//       numberScale: 'numberScale',
//       prefix: 'prefix',
//       separatorConfiguration: {
//         decimalSeparator: 'decimalSeparator',
//         thousandsSeparator: {
//           groupingStyle: 'groupingStyle',
//           symbol: 'symbol',
//           visibility: 'visibility',
//         },
//       },
//       suffix: 'suffix',
//       symbol: 'symbol',
//     },
//     numberDisplayFormatConfiguration: {
//       decimalPlacesConfiguration: {
//         decimalPlaces: 123,
//       },
//       negativeValueConfiguration: {
//         displayMode: 'displayMode',
//       },
//       nullValueFormatConfiguration: {
//         nullString: 'nullString',
//       },
//       numberScale: 'numberScale',
//       prefix: 'prefix',
//       separatorConfiguration: {
//         decimalSeparator: 'decimalSeparator',
//         thousandsSeparator: {
//           groupingStyle: 'groupingStyle',
//           symbol: 'symbol',
//           visibility: 'visibility',
//         },
//       },
//       suffix: 'suffix',
//     },
//     percentageDisplayFormatConfiguration: {
//       decimalPlacesConfiguration: {
//         decimalPlaces: 123,
//       },
//       negativeValueConfiguration: {
//         displayMode: 'displayMode',
//       },
//       nullValueFormatConfiguration: {
//         nullString: 'nullString',
//       },
//       prefix: 'prefix',
//       separatorConfiguration: {
//         decimalSeparator: 'decimalSeparator',
//         thousandsSeparator: {
//           groupingStyle: 'groupingStyle',
//           symbol: 'symbol',
//           visibility: 'visibility',
//         },
//       },
//       suffix: 'suffix',
//     },
//   };
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-template-numericformatconfiguration.html
//
type CfnTemplatePropsMixin_NumericFormatConfigurationProperty struct {
	// The options that determine the currency display format configuration.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-template-numericformatconfiguration.html#cfn-quicksight-template-numericformatconfiguration-currencydisplayformatconfiguration
	//
	CurrencyDisplayFormatConfiguration interface{} `field:"optional" json:"currencyDisplayFormatConfiguration" yaml:"currencyDisplayFormatConfiguration"`
	// The options that determine the number display format configuration.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-template-numericformatconfiguration.html#cfn-quicksight-template-numericformatconfiguration-numberdisplayformatconfiguration
	//
	NumberDisplayFormatConfiguration interface{} `field:"optional" json:"numberDisplayFormatConfiguration" yaml:"numberDisplayFormatConfiguration"`
	// The options that determine the percentage display format configuration.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-template-numericformatconfiguration.html#cfn-quicksight-template-numericformatconfiguration-percentagedisplayformatconfiguration
	//
	PercentageDisplayFormatConfiguration interface{} `field:"optional" json:"percentageDisplayFormatConfiguration" yaml:"percentageDisplayFormatConfiguration"`
}

