package awsquicksight


// The dimension type field with date type columns.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { aws_quicksight as quicksight } from '@aws-cdk/cfn-property-mixins';
//   const dateDimensionFieldProperty: quicksight.CfnTemplatePropsMixin.DateDimensionFieldProperty = {
//     column: {
//       columnName: 'columnName',
//       dataSetIdentifier: 'dataSetIdentifier',
//       topicIdentifier: 'topicIdentifier',
//     },
//     dateGranularity: 'dateGranularity',
//     fieldId: 'fieldId',
//     formatConfiguration: {
//       dateTimeFormat: 'dateTimeFormat',
//       nullValueFormatConfiguration: {
//         nullString: 'nullString',
//       },
//       numericFormatConfiguration: {
//         currencyDisplayFormatConfiguration: {
//           decimalPlacesConfiguration: {
//             decimalPlaces: 123,
//           },
//           negativeValueConfiguration: {
//             displayMode: 'displayMode',
//           },
//           nullValueFormatConfiguration: {
//             nullString: 'nullString',
//           },
//           numberScale: 'numberScale',
//           prefix: 'prefix',
//           separatorConfiguration: {
//             decimalSeparator: 'decimalSeparator',
//             thousandsSeparator: {
//               groupingStyle: 'groupingStyle',
//               symbol: 'symbol',
//               visibility: 'visibility',
//             },
//           },
//           suffix: 'suffix',
//           symbol: 'symbol',
//         },
//         numberDisplayFormatConfiguration: {
//           decimalPlacesConfiguration: {
//             decimalPlaces: 123,
//           },
//           negativeValueConfiguration: {
//             displayMode: 'displayMode',
//           },
//           nullValueFormatConfiguration: {
//             nullString: 'nullString',
//           },
//           numberScale: 'numberScale',
//           prefix: 'prefix',
//           separatorConfiguration: {
//             decimalSeparator: 'decimalSeparator',
//             thousandsSeparator: {
//               groupingStyle: 'groupingStyle',
//               symbol: 'symbol',
//               visibility: 'visibility',
//             },
//           },
//           suffix: 'suffix',
//         },
//         percentageDisplayFormatConfiguration: {
//           decimalPlacesConfiguration: {
//             decimalPlaces: 123,
//           },
//           negativeValueConfiguration: {
//             displayMode: 'displayMode',
//           },
//           nullValueFormatConfiguration: {
//             nullString: 'nullString',
//           },
//           prefix: 'prefix',
//           separatorConfiguration: {
//             decimalSeparator: 'decimalSeparator',
//             thousandsSeparator: {
//               groupingStyle: 'groupingStyle',
//               symbol: 'symbol',
//               visibility: 'visibility',
//             },
//           },
//           suffix: 'suffix',
//         },
//       },
//     },
//     hierarchyId: 'hierarchyId',
//   };
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-template-datedimensionfield.html
//
type CfnTemplatePropsMixin_DateDimensionFieldProperty struct {
	// The column that is used in the `DateDimensionField` .
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-template-datedimensionfield.html#cfn-quicksight-template-datedimensionfield-column
	//
	Column interface{} `field:"optional" json:"column" yaml:"column"`
	// The date granularity of the `DateDimensionField` . Choose one of the following options:.
	//
	// - `YEAR`
	// - `QUARTER`
	// - `MONTH`
	// - `WEEK`
	// - `DAY`
	// - `HOUR`
	// - `MINUTE`
	// - `SECOND`
	// - `MILLISECOND`.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-template-datedimensionfield.html#cfn-quicksight-template-datedimensionfield-dategranularity
	//
	DateGranularity *string `field:"optional" json:"dateGranularity" yaml:"dateGranularity"`
	// The custom field ID.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-template-datedimensionfield.html#cfn-quicksight-template-datedimensionfield-fieldid
	//
	FieldId *string `field:"optional" json:"fieldId" yaml:"fieldId"`
	// The format configuration of the field.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-template-datedimensionfield.html#cfn-quicksight-template-datedimensionfield-formatconfiguration
	//
	FormatConfiguration interface{} `field:"optional" json:"formatConfiguration" yaml:"formatConfiguration"`
	// The custom hierarchy ID.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-template-datedimensionfield.html#cfn-quicksight-template-datedimensionfield-hierarchyid
	//
	HierarchyId *string `field:"optional" json:"hierarchyId" yaml:"hierarchyId"`
}

