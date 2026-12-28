package awsquicksight


// The value label configuration of the label in a reference line.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { aws_quicksight as quicksight } from '@aws-cdk/cfn-property-mixins';
//   const referenceLineValueLabelConfigurationProperty: quicksight.CfnDashboardPropsMixin.ReferenceLineValueLabelConfigurationProperty = {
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
//     relativePosition: 'relativePosition',
//   };
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-dashboard-referencelinevaluelabelconfiguration.html
//
type CfnDashboardPropsMixin_ReferenceLineValueLabelConfigurationProperty struct {
	// The format configuration of the value label.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-dashboard-referencelinevaluelabelconfiguration.html#cfn-quicksight-dashboard-referencelinevaluelabelconfiguration-formatconfiguration
	//
	FormatConfiguration interface{} `field:"optional" json:"formatConfiguration" yaml:"formatConfiguration"`
	// The relative position of the value label. Choose one of the following options:.
	//
	// - `BEFORE_CUSTOM_LABEL`
	// - `AFTER_CUSTOM_LABEL`.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-dashboard-referencelinevaluelabelconfiguration.html#cfn-quicksight-dashboard-referencelinevaluelabelconfiguration-relativeposition
	//
	RelativePosition *string `field:"optional" json:"relativePosition" yaml:"relativePosition"`
}

