package awsquicksight


// The field sort options for a pivot table sort configuration.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { aws_quicksight as quicksight } from '@aws-cdk/cfn-property-mixins';
//   const pivotFieldSortOptionsProperty: quicksight.CfnDashboardPropsMixin.PivotFieldSortOptionsProperty = {
//     fieldId: 'fieldId',
//     sortBy: {
//       column: {
//         aggregationFunction: {
//           attributeAggregationFunction: {
//             simpleAttributeAggregation: 'simpleAttributeAggregation',
//             valueForMultipleValues: 'valueForMultipleValues',
//           },
//           categoricalAggregationFunction: 'categoricalAggregationFunction',
//           dateAggregationFunction: 'dateAggregationFunction',
//           numericalAggregationFunction: {
//             percentileAggregation: {
//               percentileValue: 123,
//             },
//             simpleNumericalAggregation: 'simpleNumericalAggregation',
//           },
//         },
//         direction: 'direction',
//         sortBy: {
//           columnName: 'columnName',
//           dataSetIdentifier: 'dataSetIdentifier',
//           topicIdentifier: 'topicIdentifier',
//         },
//       },
//       dataPath: {
//         direction: 'direction',
//         sortPaths: [{
//           dataPathType: {
//             pivotTableDataPathType: 'pivotTableDataPathType',
//           },
//           fieldId: 'fieldId',
//           fieldValue: 'fieldValue',
//         }],
//       },
//       field: {
//         direction: 'direction',
//         fieldId: 'fieldId',
//       },
//     },
//   };
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-dashboard-pivotfieldsortoptions.html
//
type CfnDashboardPropsMixin_PivotFieldSortOptionsProperty struct {
	// The field ID for the field sort options.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-dashboard-pivotfieldsortoptions.html#cfn-quicksight-dashboard-pivotfieldsortoptions-fieldid
	//
	FieldId *string `field:"optional" json:"fieldId" yaml:"fieldId"`
	// The sort by field for the field sort options.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-dashboard-pivotfieldsortoptions.html#cfn-quicksight-dashboard-pivotfieldsortoptions-sortby
	//
	SortBy interface{} `field:"optional" json:"sortBy" yaml:"sortBy"`
}

