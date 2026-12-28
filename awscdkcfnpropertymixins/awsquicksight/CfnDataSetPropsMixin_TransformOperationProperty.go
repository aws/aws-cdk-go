package awsquicksight


// A data transformation on a logical table.
//
// This is a variant type structure. For this structure to be valid, only one of the attributes can be non-null.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { aws_quicksight as quicksight } from '@aws-cdk/cfn-property-mixins';
//   const transformOperationProperty: quicksight.CfnDataSetPropsMixin.TransformOperationProperty = {
//     castColumnTypeOperation: {
//       columnName: 'columnName',
//       format: 'format',
//       newColumnType: 'newColumnType',
//       subType: 'subType',
//     },
//     createColumnsOperation: {
//       alias: 'alias',
//       columns: [{
//         columnId: 'columnId',
//         columnName: 'columnName',
//         expression: 'expression',
//       }],
//       source: {
//         columnIdMappings: [{
//           sourceColumnId: 'sourceColumnId',
//           targetColumnId: 'targetColumnId',
//         }],
//         transformOperationId: 'transformOperationId',
//       },
//     },
//     filterOperation: {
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
//     },
//     overrideDatasetParameterOperation: {
//       newDefaultValues: {
//         dateTimeStaticValues: ['dateTimeStaticValues'],
//         decimalStaticValues: [123],
//         integerStaticValues: [123],
//         stringStaticValues: ['stringStaticValues'],
//       },
//       newParameterName: 'newParameterName',
//       parameterName: 'parameterName',
//     },
//     projectOperation: {
//       alias: 'alias',
//       projectedColumns: ['projectedColumns'],
//       source: {
//         columnIdMappings: [{
//           sourceColumnId: 'sourceColumnId',
//           targetColumnId: 'targetColumnId',
//         }],
//         transformOperationId: 'transformOperationId',
//       },
//     },
//     renameColumnOperation: {
//       columnName: 'columnName',
//       newColumnName: 'newColumnName',
//     },
//     tagColumnOperation: {
//       columnName: 'columnName',
//       tags: [{
//         columnDescription: {
//           text: 'text',
//         },
//         columnGeographicRole: 'columnGeographicRole',
//       }],
//     },
//     untagColumnOperation: {
//       columnName: 'columnName',
//       tagNames: ['tagNames'],
//     },
//   };
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-dataset-transformoperation.html
//
type CfnDataSetPropsMixin_TransformOperationProperty struct {
	// A transform operation that casts a column to a different type.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-dataset-transformoperation.html#cfn-quicksight-dataset-transformoperation-castcolumntypeoperation
	//
	CastColumnTypeOperation interface{} `field:"optional" json:"castColumnTypeOperation" yaml:"castColumnTypeOperation"`
	// An operation that creates calculated columns.
	//
	// Columns created in one such operation form a lexical closure.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-dataset-transformoperation.html#cfn-quicksight-dataset-transformoperation-createcolumnsoperation
	//
	CreateColumnsOperation interface{} `field:"optional" json:"createColumnsOperation" yaml:"createColumnsOperation"`
	// An operation that filters rows based on some condition.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-dataset-transformoperation.html#cfn-quicksight-dataset-transformoperation-filteroperation
	//
	FilterOperation interface{} `field:"optional" json:"filterOperation" yaml:"filterOperation"`
	// A transform operation that overrides the dataset parameter values that are defined in another dataset.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-dataset-transformoperation.html#cfn-quicksight-dataset-transformoperation-overridedatasetparameteroperation
	//
	OverrideDatasetParameterOperation interface{} `field:"optional" json:"overrideDatasetParameterOperation" yaml:"overrideDatasetParameterOperation"`
	// An operation that projects columns.
	//
	// Operations that come after a projection can only refer to projected columns.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-dataset-transformoperation.html#cfn-quicksight-dataset-transformoperation-projectoperation
	//
	ProjectOperation interface{} `field:"optional" json:"projectOperation" yaml:"projectOperation"`
	// An operation that renames a column.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-dataset-transformoperation.html#cfn-quicksight-dataset-transformoperation-renamecolumnoperation
	//
	RenameColumnOperation interface{} `field:"optional" json:"renameColumnOperation" yaml:"renameColumnOperation"`
	// An operation that tags a column with additional information.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-dataset-transformoperation.html#cfn-quicksight-dataset-transformoperation-tagcolumnoperation
	//
	TagColumnOperation interface{} `field:"optional" json:"tagColumnOperation" yaml:"tagColumnOperation"`
	// <p>A transform operation that removes tags associated with a column.</p>.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-dataset-transformoperation.html#cfn-quicksight-dataset-transformoperation-untagcolumnoperation
	//
	UntagColumnOperation interface{} `field:"optional" json:"untagColumnOperation" yaml:"untagColumnOperation"`
}

