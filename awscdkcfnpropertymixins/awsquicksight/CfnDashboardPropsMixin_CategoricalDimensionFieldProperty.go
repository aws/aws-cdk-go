package awsquicksight


// The dimension type field with categorical type columns..
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { aws_quicksight as quicksight } from '@aws-cdk/cfn-property-mixins';
//   const categoricalDimensionFieldProperty: quicksight.CfnDashboardPropsMixin.CategoricalDimensionFieldProperty = {
//     column: {
//       columnName: 'columnName',
//       dataSetIdentifier: 'dataSetIdentifier',
//       topicIdentifier: 'topicIdentifier',
//     },
//     fieldId: 'fieldId',
//     formatConfiguration: {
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
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-dashboard-categoricaldimensionfield.html
//
type CfnDashboardPropsMixin_CategoricalDimensionFieldProperty struct {
	// The column that is used in the `CategoricalDimensionField` .
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-dashboard-categoricaldimensionfield.html#cfn-quicksight-dashboard-categoricaldimensionfield-column
	//
	Column interface{} `field:"optional" json:"column" yaml:"column"`
	// The custom field ID.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-dashboard-categoricaldimensionfield.html#cfn-quicksight-dashboard-categoricaldimensionfield-fieldid
	//
	FieldId *string `field:"optional" json:"fieldId" yaml:"fieldId"`
	// The format configuration of the field.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-dashboard-categoricaldimensionfield.html#cfn-quicksight-dashboard-categoricaldimensionfield-formatconfiguration
	//
	FormatConfiguration interface{} `field:"optional" json:"formatConfiguration" yaml:"formatConfiguration"`
	// The custom hierarchy ID.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-dashboard-categoricaldimensionfield.html#cfn-quicksight-dashboard-categoricaldimensionfield-hierarchyid
	//
	HierarchyId *string `field:"optional" json:"hierarchyId" yaml:"hierarchyId"`
}

