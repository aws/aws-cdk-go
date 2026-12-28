package awsquicksight


// A transform operation that applies one or more filter conditions.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { aws_quicksight as quicksight } from '@aws-cdk/cfn-property-mixins';
//   const filtersOperationProperty: quicksight.CfnDataSetPropsMixin.FiltersOperationProperty = {
//     alias: 'alias',
//     filterOperations: [{
//       conditionExpression: 'conditionExpression',
//       dateFilterCondition: {
//         columnName: 'columnName',
//         comparisonFilterCondition: {
//           operator: 'operator',
//           value: {
//             staticValue: 'staticValue',
//           },
//         },
//         rangeFilterCondition: {
//           includeMaximum: false,
//           includeMinimum: false,
//           rangeMaximum: {
//             staticValue: 'staticValue',
//           },
//           rangeMinimum: {
//             staticValue: 'staticValue',
//           },
//         },
//       },
//       numericFilterCondition: {
//         columnName: 'columnName',
//         comparisonFilterCondition: {
//           operator: 'operator',
//           value: {
//             staticValue: 123,
//           },
//         },
//         rangeFilterCondition: {
//           includeMaximum: false,
//           includeMinimum: false,
//           rangeMaximum: {
//             staticValue: 123,
//           },
//           rangeMinimum: {
//             staticValue: 123,
//           },
//         },
//       },
//       stringFilterCondition: {
//         columnName: 'columnName',
//         comparisonFilterCondition: {
//           operator: 'operator',
//           value: {
//             staticValue: 'staticValue',
//           },
//         },
//         listFilterCondition: {
//           operator: 'operator',
//           values: {
//             staticValues: ['staticValues'],
//           },
//         },
//       },
//     }],
//     source: {
//       columnIdMappings: [{
//         sourceColumnId: 'sourceColumnId',
//         targetColumnId: 'targetColumnId',
//       }],
//       transformOperationId: 'transformOperationId',
//     },
//   };
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-dataset-filtersoperation.html
//
type CfnDataSetPropsMixin_FiltersOperationProperty struct {
	// Alias for this operation.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-dataset-filtersoperation.html#cfn-quicksight-dataset-filtersoperation-alias
	//
	Alias *string `field:"optional" json:"alias" yaml:"alias"`
	// The list of filter operations to apply.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-dataset-filtersoperation.html#cfn-quicksight-dataset-filtersoperation-filteroperations
	//
	FilterOperations interface{} `field:"optional" json:"filterOperations" yaml:"filterOperations"`
	// The source transform operation that provides input data for filtering.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-dataset-filtersoperation.html#cfn-quicksight-dataset-filtersoperation-source
	//
	Source interface{} `field:"optional" json:"source" yaml:"source"`
}

