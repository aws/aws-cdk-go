package awsquicksight


// A step in data preparation that performs a specific operation on the data.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { aws_quicksight as quicksight } from '@aws-cdk/cfn-property-mixins';
//   const transformStepProperty: quicksight.CfnDataSetPropsMixin.TransformStepProperty = {
//     aggregateStep: {
//       aggregations: [{
//         aggregationFunction: {
//           listAggregation: {
//             distinct: false,
//             inputColumnName: 'inputColumnName',
//             separator: 'separator',
//           },
//           percentileAggregation: {
//             inputColumnName: 'inputColumnName',
//             percentileValue: 123,
//           },
//           simpleAggregation: {
//             functionType: 'functionType',
//             inputColumnName: 'inputColumnName',
//           },
//         },
//         newColumnId: 'newColumnId',
//         newColumnName: 'newColumnName',
//       }],
//       alias: 'alias',
//       groupByColumnNames: ['groupByColumnNames'],
//       source: {
//         columnIdMappings: [{
//           sourceColumnId: 'sourceColumnId',
//           targetColumnId: 'targetColumnId',
//         }],
//         transformOperationId: 'transformOperationId',
//       },
//     },
//     appendStep: {
//       alias: 'alias',
//       appendedColumns: [{
//         columnName: 'columnName',
//         newColumnId: 'newColumnId',
//       }],
//       firstSource: {
//         columnIdMappings: [{
//           sourceColumnId: 'sourceColumnId',
//           targetColumnId: 'targetColumnId',
//         }],
//         transformOperationId: 'transformOperationId',
//       },
//       secondSource: {
//         columnIdMappings: [{
//           sourceColumnId: 'sourceColumnId',
//           targetColumnId: 'targetColumnId',
//         }],
//         transformOperationId: 'transformOperationId',
//       },
//     },
//     castColumnTypesStep: {
//       alias: 'alias',
//       castColumnTypeOperations: [{
//         columnName: 'columnName',
//         format: 'format',
//         newColumnType: 'newColumnType',
//         subType: 'subType',
//       }],
//       source: {
//         columnIdMappings: [{
//           sourceColumnId: 'sourceColumnId',
//           targetColumnId: 'targetColumnId',
//         }],
//         transformOperationId: 'transformOperationId',
//       },
//     },
//     createColumnsStep: {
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
//     filtersStep: {
//       alias: 'alias',
//       filterOperations: [{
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
//       }],
//       source: {
//         columnIdMappings: [{
//           sourceColumnId: 'sourceColumnId',
//           targetColumnId: 'targetColumnId',
//         }],
//         transformOperationId: 'transformOperationId',
//       },
//     },
//     importTableStep: {
//       alias: 'alias',
//       source: {
//         columnIdMappings: [{
//           sourceColumnId: 'sourceColumnId',
//           targetColumnId: 'targetColumnId',
//         }],
//         sourceTableId: 'sourceTableId',
//       },
//     },
//     joinStep: {
//       alias: 'alias',
//       leftOperand: {
//         columnIdMappings: [{
//           sourceColumnId: 'sourceColumnId',
//           targetColumnId: 'targetColumnId',
//         }],
//         transformOperationId: 'transformOperationId',
//       },
//       leftOperandProperties: {
//         outputColumnNameOverrides: [{
//           outputColumnName: 'outputColumnName',
//           sourceColumnName: 'sourceColumnName',
//         }],
//       },
//       onClause: 'onClause',
//       rightOperand: {
//         columnIdMappings: [{
//           sourceColumnId: 'sourceColumnId',
//           targetColumnId: 'targetColumnId',
//         }],
//         transformOperationId: 'transformOperationId',
//       },
//       rightOperandProperties: {
//         outputColumnNameOverrides: [{
//           outputColumnName: 'outputColumnName',
//           sourceColumnName: 'sourceColumnName',
//         }],
//       },
//       type: 'type',
//     },
//     pivotStep: {
//       alias: 'alias',
//       groupByColumnNames: ['groupByColumnNames'],
//       pivotConfiguration: {
//         labelColumnName: 'labelColumnName',
//         pivotedLabels: [{
//           labelName: 'labelName',
//           newColumnId: 'newColumnId',
//           newColumnName: 'newColumnName',
//         }],
//       },
//       source: {
//         columnIdMappings: [{
//           sourceColumnId: 'sourceColumnId',
//           targetColumnId: 'targetColumnId',
//         }],
//         transformOperationId: 'transformOperationId',
//       },
//       valueColumnConfiguration: {
//         aggregationFunction: {
//           listAggregation: {
//             distinct: false,
//             inputColumnName: 'inputColumnName',
//             separator: 'separator',
//           },
//           percentileAggregation: {
//             inputColumnName: 'inputColumnName',
//             percentileValue: 123,
//           },
//           simpleAggregation: {
//             functionType: 'functionType',
//             inputColumnName: 'inputColumnName',
//           },
//         },
//       },
//     },
//     projectStep: {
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
//     renameColumnsStep: {
//       alias: 'alias',
//       renameColumnOperations: [{
//         columnName: 'columnName',
//         newColumnName: 'newColumnName',
//       }],
//       source: {
//         columnIdMappings: [{
//           sourceColumnId: 'sourceColumnId',
//           targetColumnId: 'targetColumnId',
//         }],
//         transformOperationId: 'transformOperationId',
//       },
//     },
//     unpivotStep: {
//       alias: 'alias',
//       columnsToUnpivot: [{
//         columnName: 'columnName',
//         newValue: 'newValue',
//       }],
//       source: {
//         columnIdMappings: [{
//           sourceColumnId: 'sourceColumnId',
//           targetColumnId: 'targetColumnId',
//         }],
//         transformOperationId: 'transformOperationId',
//       },
//       unpivotedLabelColumnId: 'unpivotedLabelColumnId',
//       unpivotedLabelColumnName: 'unpivotedLabelColumnName',
//       unpivotedValueColumnId: 'unpivotedValueColumnId',
//       unpivotedValueColumnName: 'unpivotedValueColumnName',
//     },
//   };
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-dataset-transformstep.html
//
type CfnDataSetPropsMixin_TransformStepProperty struct {
	// A transform step that groups data and applies aggregation functions to calculate summary values.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-dataset-transformstep.html#cfn-quicksight-dataset-transformstep-aggregatestep
	//
	AggregateStep interface{} `field:"optional" json:"aggregateStep" yaml:"aggregateStep"`
	// A transform step that combines rows from multiple sources by stacking them vertically.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-dataset-transformstep.html#cfn-quicksight-dataset-transformstep-appendstep
	//
	AppendStep interface{} `field:"optional" json:"appendStep" yaml:"appendStep"`
	// A transform step that changes the data types of one or more columns.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-dataset-transformstep.html#cfn-quicksight-dataset-transformstep-castcolumntypesstep
	//
	CastColumnTypesStep interface{} `field:"optional" json:"castColumnTypesStep" yaml:"castColumnTypesStep"`
	// <p>A transform operation that creates calculated columns.
	//
	// Columns created in one such
	//             operation form a lexical closure.</p>
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-dataset-transformstep.html#cfn-quicksight-dataset-transformstep-createcolumnsstep
	//
	CreateColumnsStep interface{} `field:"optional" json:"createColumnsStep" yaml:"createColumnsStep"`
	// A transform step that applies filter conditions.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-dataset-transformstep.html#cfn-quicksight-dataset-transformstep-filtersstep
	//
	FiltersStep interface{} `field:"optional" json:"filtersStep" yaml:"filtersStep"`
	// A transform step that brings data from a source table.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-dataset-transformstep.html#cfn-quicksight-dataset-transformstep-importtablestep
	//
	ImportTableStep interface{} `field:"optional" json:"importTableStep" yaml:"importTableStep"`
	// A transform step that combines data from two sources based on specified join conditions.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-dataset-transformstep.html#cfn-quicksight-dataset-transformstep-joinstep
	//
	JoinStep interface{} `field:"optional" json:"joinStep" yaml:"joinStep"`
	// A transform step that converts row values into columns to reshape the data structure.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-dataset-transformstep.html#cfn-quicksight-dataset-transformstep-pivotstep
	//
	PivotStep interface{} `field:"optional" json:"pivotStep" yaml:"pivotStep"`
	// <p>A transform operation that projects columns.
	//
	// Operations that come after a projection
	//             can only refer to projected columns.</p>
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-dataset-transformstep.html#cfn-quicksight-dataset-transformstep-projectstep
	//
	ProjectStep interface{} `field:"optional" json:"projectStep" yaml:"projectStep"`
	// A transform step that changes the names of one or more columns.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-dataset-transformstep.html#cfn-quicksight-dataset-transformstep-renamecolumnsstep
	//
	RenameColumnsStep interface{} `field:"optional" json:"renameColumnsStep" yaml:"renameColumnsStep"`
	// A transform step that converts columns into rows to normalize the data structure.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-dataset-transformstep.html#cfn-quicksight-dataset-transformstep-unpivotstep
	//
	UnpivotStep interface{} `field:"optional" json:"unpivotStep" yaml:"unpivotStep"`
}

