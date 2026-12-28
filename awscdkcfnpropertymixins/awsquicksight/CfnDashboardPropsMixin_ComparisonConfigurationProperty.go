package awsquicksight


// The comparison display configuration of a KPI or gauge chart.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { aws_quicksight as quicksight } from '@aws-cdk/cfn-property-mixins';
//   const comparisonConfigurationProperty: quicksight.CfnDashboardPropsMixin.ComparisonConfigurationProperty = {
//     comparisonFormat: {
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
//     comparisonMethod: 'comparisonMethod',
//   };
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-dashboard-comparisonconfiguration.html
//
type CfnDashboardPropsMixin_ComparisonConfigurationProperty struct {
	// The format of the comparison.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-dashboard-comparisonconfiguration.html#cfn-quicksight-dashboard-comparisonconfiguration-comparisonformat
	//
	ComparisonFormat interface{} `field:"optional" json:"comparisonFormat" yaml:"comparisonFormat"`
	// The method of the comparison. Choose from the following options:.
	//
	// - `DIFFERENCE`
	// - `PERCENT_DIFFERENCE`
	// - `PERCENT`.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-dashboard-comparisonconfiguration.html#cfn-quicksight-dashboard-comparisonconfiguration-comparisonmethod
	//
	ComparisonMethod *string `field:"optional" json:"comparisonMethod" yaml:"comparisonMethod"`
}

