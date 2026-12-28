package awsquicksight


// The dimension type field with numerical type columns.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { aws_quicksight as quicksight } from '@aws-cdk/cfn-property-mixins';
//   const numericalDimensionFieldProperty: quicksight.CfnDashboardPropsMixin.NumericalDimensionFieldProperty = {
//     column: {
//       columnName: 'columnName',
//       dataSetIdentifier: 'dataSetIdentifier',
//       topicIdentifier: 'topicIdentifier',
//     },
//     fieldId: 'fieldId',
//     formatConfiguration: {
//       formatConfiguration: {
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
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-dashboard-numericaldimensionfield.html
//
type CfnDashboardPropsMixin_NumericalDimensionFieldProperty struct {
	// The column that is used in the `NumericalDimensionField` .
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-dashboard-numericaldimensionfield.html#cfn-quicksight-dashboard-numericaldimensionfield-column
	//
	Column interface{} `field:"optional" json:"column" yaml:"column"`
	// The custom field ID.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-dashboard-numericaldimensionfield.html#cfn-quicksight-dashboard-numericaldimensionfield-fieldid
	//
	FieldId *string `field:"optional" json:"fieldId" yaml:"fieldId"`
	// The format configuration of the field.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-dashboard-numericaldimensionfield.html#cfn-quicksight-dashboard-numericaldimensionfield-formatconfiguration
	//
	FormatConfiguration interface{} `field:"optional" json:"formatConfiguration" yaml:"formatConfiguration"`
	// The custom hierarchy ID.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-dashboard-numericaldimensionfield.html#cfn-quicksight-dashboard-numericaldimensionfield-hierarchyid
	//
	HierarchyId *string `field:"optional" json:"hierarchyId" yaml:"hierarchyId"`
}

