package awsquicksight


// The format of the comparison.
//
// This is a union type structure. For this structure to be valid, only one of the attributes can be defined.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { aws_quicksight as quicksight } from '@aws-cdk/cfn-property-mixins';
//   const comparisonFormatConfigurationProperty: quicksight.CfnDashboardPropsMixin.ComparisonFormatConfigurationProperty = {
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
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-dashboard-comparisonformatconfiguration.html
//
type CfnDashboardPropsMixin_ComparisonFormatConfigurationProperty struct {
	// The number display format.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-dashboard-comparisonformatconfiguration.html#cfn-quicksight-dashboard-comparisonformatconfiguration-numberdisplayformatconfiguration
	//
	NumberDisplayFormatConfiguration interface{} `field:"optional" json:"numberDisplayFormatConfiguration" yaml:"numberDisplayFormatConfiguration"`
	// The percentage display format.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-dashboard-comparisonformatconfiguration.html#cfn-quicksight-dashboard-comparisonformatconfiguration-percentagedisplayformatconfiguration
	//
	PercentageDisplayFormatConfiguration interface{} `field:"optional" json:"percentageDisplayFormatConfiguration" yaml:"percentageDisplayFormatConfiguration"`
}

