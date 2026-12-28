package awsquicksight


// <p>A <i>logical table</i> is a unit that joins and that data             transformations operate on.
//
// A logical table has a source, which can be either a physical
//             table or result of a join. When a logical table points to a physical table, the logical
//             table acts as a mutable copy of that physical table through transform operations.</p>
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { aws_quicksight as quicksight } from '@aws-cdk/cfn-property-mixins';
//   const logicalTableProperty: quicksight.CfnDataSetPropsMixin.LogicalTableProperty = {
//     alias: 'alias',
//     dataTransforms: [{
//       castColumnTypeOperation: {
//         columnName: 'columnName',
//         format: 'format',
//         newColumnType: 'newColumnType',
//         subType: 'subType',
//       },
//       createColumnsOperation: {
//         alias: 'alias',
//         columns: [{
//           columnId: 'columnId',
//           columnName: 'columnName',
//           expression: 'expression',
//         }],
//         source: {
//           columnIdMappings: [{
//             sourceColumnId: 'sourceColumnId',
//             targetColumnId: 'targetColumnId',
//           }],
//           transformOperationId: 'transformOperationId',
//         },
//       },
//       filterOperation: {
//         conditionExpression: 'conditionExpression',
//         dateFilterCondition: {
//           columnName: 'columnName',
//           comparisonFilterCondition: {
//             operator: 'operator',
//             value: {
//               staticValue: 'staticValue',
//             },
//           },
//           rangeFilterCondition: {
//             includeMaximum: false,
//             includeMinimum: false,
//             rangeMaximum: {
//               staticValue: 'staticValue',
//             },
//             rangeMinimum: {
//               staticValue: 'staticValue',
//             },
//           },
//         },
//         numericFilterCondition: {
//           columnName: 'columnName',
//           comparisonFilterCondition: {
//             operator: 'operator',
//             value: {
//               staticValue: 123,
//             },
//           },
//           rangeFilterCondition: {
//             includeMaximum: false,
//             includeMinimum: false,
//             rangeMaximum: {
//               staticValue: 123,
//             },
//             rangeMinimum: {
//               staticValue: 123,
//             },
//           },
//         },
//         stringFilterCondition: {
//           columnName: 'columnName',
//           comparisonFilterCondition: {
//             operator: 'operator',
//             value: {
//               staticValue: 'staticValue',
//             },
//           },
//           listFilterCondition: {
//             operator: 'operator',
//             values: {
//               staticValues: ['staticValues'],
//             },
//           },
//         },
//       },
//       overrideDatasetParameterOperation: {
//         newDefaultValues: {
//           dateTimeStaticValues: ['dateTimeStaticValues'],
//           decimalStaticValues: [123],
//           integerStaticValues: [123],
//           stringStaticValues: ['stringStaticValues'],
//         },
//         newParameterName: 'newParameterName',
//         parameterName: 'parameterName',
//       },
//       projectOperation: {
//         alias: 'alias',
//         projectedColumns: ['projectedColumns'],
//         source: {
//           columnIdMappings: [{
//             sourceColumnId: 'sourceColumnId',
//             targetColumnId: 'targetColumnId',
//           }],
//           transformOperationId: 'transformOperationId',
//         },
//       },
//       renameColumnOperation: {
//         columnName: 'columnName',
//         newColumnName: 'newColumnName',
//       },
//       tagColumnOperation: {
//         columnName: 'columnName',
//         tags: [{
//           columnDescription: {
//             text: 'text',
//           },
//           columnGeographicRole: 'columnGeographicRole',
//         }],
//       },
//       untagColumnOperation: {
//         columnName: 'columnName',
//         tagNames: ['tagNames'],
//       },
//     }],
//     source: {
//       dataSetArn: 'dataSetArn',
//       joinInstruction: {
//         leftJoinKeyProperties: {
//           uniqueKey: false,
//         },
//         leftOperand: 'leftOperand',
//         onClause: 'onClause',
//         rightJoinKeyProperties: {
//           uniqueKey: false,
//         },
//         rightOperand: 'rightOperand',
//         type: 'type',
//       },
//       physicalTableId: 'physicalTableId',
//     },
//   };
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-dataset-logicaltable.html
//
type CfnDataSetPropsMixin_LogicalTableProperty struct {
	// <p>A display name for the logical table.</p>.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-dataset-logicaltable.html#cfn-quicksight-dataset-logicaltable-alias
	//
	Alias *string `field:"optional" json:"alias" yaml:"alias"`
	// <p>Transform operations that act on this logical table.
	//
	// For this structure to be valid, only one of the attributes can be non-null. </p>
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-dataset-logicaltable.html#cfn-quicksight-dataset-logicaltable-datatransforms
	//
	DataTransforms interface{} `field:"optional" json:"dataTransforms" yaml:"dataTransforms"`
	// <p>Information about the source of a logical table.
	//
	// This is a variant type structure. For
	//             this structure to be valid, only one of the attributes can be non-null.</p>
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-dataset-logicaltable.html#cfn-quicksight-dataset-logicaltable-source
	//
	Source interface{} `field:"optional" json:"source" yaml:"source"`
}

