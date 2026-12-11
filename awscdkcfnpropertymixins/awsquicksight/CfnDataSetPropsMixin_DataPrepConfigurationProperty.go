package awsquicksight


// Configuration for data preparation operations, defining the complete pipeline from source tables through transformations to destination tables.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import "github.com/aws/aws-cdk-go/awscdkcfnpropertymixins"
//
//   dataPrepConfigurationProperty := &DataPrepConfigurationProperty{
//   	DestinationTableMap: map[string]interface{}{
//   		"destinationTableMapKey": &DestinationTableProperty{
//   			Alias: jsii.String("alias"),
//   			Source: &DestinationTableSourceProperty{
//   				TransformOperationId: jsii.String("transformOperationId"),
//   			},
//   		},
//   	},
//   	SourceTableMap: map[string]interface{}{
//   		"sourceTableMapKey": &SourceTableProperty{
//   			DataSet: &ParentDataSetProperty{
//   				DataSetArn: jsii.String("dataSetArn"),
//   				InputColumns: &[]interface{}{
//   					&InputColumnProperty{
//   						Id: jsii.String("id"),
//   						Name: jsii.String("name"),
//   						SubType: jsii.String("subType"),
//   						Type: jsii.String("type"),
//   					},
//   				},
//   			},
//   			PhysicalTableId: jsii.String("physicalTableId"),
//   		},
//   	},
//   	TransformStepMap: map[string]interface{}{
//   		"transformStepMapKey": &TransformStepProperty{
//   			AggregateStep: &AggregateOperationProperty{
//   				Aggregations: &[]interface{}{
//   					&AggregationProperty{
//   						AggregationFunction: &DataPrepAggregationFunctionProperty{
//   							ListAggregation: &DataPrepListAggregationFunctionProperty{
//   								Distinct: jsii.Boolean(false),
//   								InputColumnName: jsii.String("inputColumnName"),
//   								Separator: jsii.String("separator"),
//   							},
//   							PercentileAggregation: &DataPrepPercentileAggregationFunctionProperty{
//   								InputColumnName: jsii.String("inputColumnName"),
//   								PercentileValue: jsii.Number(123),
//   							},
//   							SimpleAggregation: &DataPrepSimpleAggregationFunctionProperty{
//   								FunctionType: jsii.String("functionType"),
//   								InputColumnName: jsii.String("inputColumnName"),
//   							},
//   						},
//   						NewColumnId: jsii.String("newColumnId"),
//   						NewColumnName: jsii.String("newColumnName"),
//   					},
//   				},
//   				Alias: jsii.String("alias"),
//   				GroupByColumnNames: &[]*string{
//   					jsii.String("groupByColumnNames"),
//   				},
//   				Source: &TransformOperationSourceProperty{
//   					ColumnIdMappings: &[]interface{}{
//   						&DataSetColumnIdMappingProperty{
//   							SourceColumnId: jsii.String("sourceColumnId"),
//   							TargetColumnId: jsii.String("targetColumnId"),
//   						},
//   					},
//   					TransformOperationId: jsii.String("transformOperationId"),
//   				},
//   			},
//   			AppendStep: &AppendOperationProperty{
//   				Alias: jsii.String("alias"),
//   				AppendedColumns: &[]interface{}{
//   					&AppendedColumnProperty{
//   						ColumnName: jsii.String("columnName"),
//   						NewColumnId: jsii.String("newColumnId"),
//   					},
//   				},
//   				FirstSource: &TransformOperationSourceProperty{
//   					ColumnIdMappings: &[]interface{}{
//   						&DataSetColumnIdMappingProperty{
//   							SourceColumnId: jsii.String("sourceColumnId"),
//   							TargetColumnId: jsii.String("targetColumnId"),
//   						},
//   					},
//   					TransformOperationId: jsii.String("transformOperationId"),
//   				},
//   				SecondSource: &TransformOperationSourceProperty{
//   					ColumnIdMappings: &[]interface{}{
//   						&DataSetColumnIdMappingProperty{
//   							SourceColumnId: jsii.String("sourceColumnId"),
//   							TargetColumnId: jsii.String("targetColumnId"),
//   						},
//   					},
//   					TransformOperationId: jsii.String("transformOperationId"),
//   				},
//   			},
//   			CastColumnTypesStep: &CastColumnTypesOperationProperty{
//   				Alias: jsii.String("alias"),
//   				CastColumnTypeOperations: &[]interface{}{
//   					&CastColumnTypeOperationProperty{
//   						ColumnName: jsii.String("columnName"),
//   						Format: jsii.String("format"),
//   						NewColumnType: jsii.String("newColumnType"),
//   						SubType: jsii.String("subType"),
//   					},
//   				},
//   				Source: &TransformOperationSourceProperty{
//   					ColumnIdMappings: &[]interface{}{
//   						&DataSetColumnIdMappingProperty{
//   							SourceColumnId: jsii.String("sourceColumnId"),
//   							TargetColumnId: jsii.String("targetColumnId"),
//   						},
//   					},
//   					TransformOperationId: jsii.String("transformOperationId"),
//   				},
//   			},
//   			CreateColumnsStep: &CreateColumnsOperationProperty{
//   				Alias: jsii.String("alias"),
//   				Columns: &[]interface{}{
//   					&CalculatedColumnProperty{
//   						ColumnId: jsii.String("columnId"),
//   						ColumnName: jsii.String("columnName"),
//   						Expression: jsii.String("expression"),
//   					},
//   				},
//   				Source: &TransformOperationSourceProperty{
//   					ColumnIdMappings: &[]interface{}{
//   						&DataSetColumnIdMappingProperty{
//   							SourceColumnId: jsii.String("sourceColumnId"),
//   							TargetColumnId: jsii.String("targetColumnId"),
//   						},
//   					},
//   					TransformOperationId: jsii.String("transformOperationId"),
//   				},
//   			},
//   			FiltersStep: &FiltersOperationProperty{
//   				Alias: jsii.String("alias"),
//   				FilterOperations: &[]interface{}{
//   					&FilterOperationProperty{
//   						ConditionExpression: jsii.String("conditionExpression"),
//   						DateFilterCondition: &DataSetDateFilterConditionProperty{
//   							ColumnName: jsii.String("columnName"),
//   							ComparisonFilterCondition: &DataSetDateComparisonFilterConditionProperty{
//   								Operator: jsii.String("operator"),
//   								Value: &DataSetDateFilterValueProperty{
//   									StaticValue: jsii.String("staticValue"),
//   								},
//   							},
//   							RangeFilterCondition: &DataSetDateRangeFilterConditionProperty{
//   								IncludeMaximum: jsii.Boolean(false),
//   								IncludeMinimum: jsii.Boolean(false),
//   								RangeMaximum: &DataSetDateFilterValueProperty{
//   									StaticValue: jsii.String("staticValue"),
//   								},
//   								RangeMinimum: &DataSetDateFilterValueProperty{
//   									StaticValue: jsii.String("staticValue"),
//   								},
//   							},
//   						},
//   						NumericFilterCondition: &DataSetNumericFilterConditionProperty{
//   							ColumnName: jsii.String("columnName"),
//   							ComparisonFilterCondition: &DataSetNumericComparisonFilterConditionProperty{
//   								Operator: jsii.String("operator"),
//   								Value: &DataSetNumericFilterValueProperty{
//   									StaticValue: jsii.Number(123),
//   								},
//   							},
//   							RangeFilterCondition: &DataSetNumericRangeFilterConditionProperty{
//   								IncludeMaximum: jsii.Boolean(false),
//   								IncludeMinimum: jsii.Boolean(false),
//   								RangeMaximum: &DataSetNumericFilterValueProperty{
//   									StaticValue: jsii.Number(123),
//   								},
//   								RangeMinimum: &DataSetNumericFilterValueProperty{
//   									StaticValue: jsii.Number(123),
//   								},
//   							},
//   						},
//   						StringFilterCondition: &DataSetStringFilterConditionProperty{
//   							ColumnName: jsii.String("columnName"),
//   							ComparisonFilterCondition: &DataSetStringComparisonFilterConditionProperty{
//   								Operator: jsii.String("operator"),
//   								Value: &DataSetStringFilterValueProperty{
//   									StaticValue: jsii.String("staticValue"),
//   								},
//   							},
//   							ListFilterCondition: &DataSetStringListFilterConditionProperty{
//   								Operator: jsii.String("operator"),
//   								Values: &DataSetStringListFilterValueProperty{
//   									StaticValues: &[]*string{
//   										jsii.String("staticValues"),
//   									},
//   								},
//   							},
//   						},
//   					},
//   				},
//   				Source: &TransformOperationSourceProperty{
//   					ColumnIdMappings: &[]interface{}{
//   						&DataSetColumnIdMappingProperty{
//   							SourceColumnId: jsii.String("sourceColumnId"),
//   							TargetColumnId: jsii.String("targetColumnId"),
//   						},
//   					},
//   					TransformOperationId: jsii.String("transformOperationId"),
//   				},
//   			},
//   			ImportTableStep: &ImportTableOperationProperty{
//   				Alias: jsii.String("alias"),
//   				Source: &ImportTableOperationSourceProperty{
//   					ColumnIdMappings: &[]interface{}{
//   						&DataSetColumnIdMappingProperty{
//   							SourceColumnId: jsii.String("sourceColumnId"),
//   							TargetColumnId: jsii.String("targetColumnId"),
//   						},
//   					},
//   					SourceTableId: jsii.String("sourceTableId"),
//   				},
//   			},
//   			JoinStep: &JoinOperationProperty{
//   				Alias: jsii.String("alias"),
//   				LeftOperand: &TransformOperationSourceProperty{
//   					ColumnIdMappings: &[]interface{}{
//   						&DataSetColumnIdMappingProperty{
//   							SourceColumnId: jsii.String("sourceColumnId"),
//   							TargetColumnId: jsii.String("targetColumnId"),
//   						},
//   					},
//   					TransformOperationId: jsii.String("transformOperationId"),
//   				},
//   				LeftOperandProperties: &JoinOperandPropertiesProperty{
//   					OutputColumnNameOverrides: &[]interface{}{
//   						&OutputColumnNameOverrideProperty{
//   							OutputColumnName: jsii.String("outputColumnName"),
//   							SourceColumnName: jsii.String("sourceColumnName"),
//   						},
//   					},
//   				},
//   				OnClause: jsii.String("onClause"),
//   				RightOperand: &TransformOperationSourceProperty{
//   					ColumnIdMappings: &[]interface{}{
//   						&DataSetColumnIdMappingProperty{
//   							SourceColumnId: jsii.String("sourceColumnId"),
//   							TargetColumnId: jsii.String("targetColumnId"),
//   						},
//   					},
//   					TransformOperationId: jsii.String("transformOperationId"),
//   				},
//   				RightOperandProperties: &JoinOperandPropertiesProperty{
//   					OutputColumnNameOverrides: &[]interface{}{
//   						&OutputColumnNameOverrideProperty{
//   							OutputColumnName: jsii.String("outputColumnName"),
//   							SourceColumnName: jsii.String("sourceColumnName"),
//   						},
//   					},
//   				},
//   				Type: jsii.String("type"),
//   			},
//   			PivotStep: &PivotOperationProperty{
//   				Alias: jsii.String("alias"),
//   				GroupByColumnNames: &[]*string{
//   					jsii.String("groupByColumnNames"),
//   				},
//   				PivotConfiguration: &PivotConfigurationProperty{
//   					LabelColumnName: jsii.String("labelColumnName"),
//   					PivotedLabels: &[]interface{}{
//   						&PivotedLabelProperty{
//   							LabelName: jsii.String("labelName"),
//   							NewColumnId: jsii.String("newColumnId"),
//   							NewColumnName: jsii.String("newColumnName"),
//   						},
//   					},
//   				},
//   				Source: &TransformOperationSourceProperty{
//   					ColumnIdMappings: &[]interface{}{
//   						&DataSetColumnIdMappingProperty{
//   							SourceColumnId: jsii.String("sourceColumnId"),
//   							TargetColumnId: jsii.String("targetColumnId"),
//   						},
//   					},
//   					TransformOperationId: jsii.String("transformOperationId"),
//   				},
//   				ValueColumnConfiguration: &ValueColumnConfigurationProperty{
//   					AggregationFunction: &DataPrepAggregationFunctionProperty{
//   						ListAggregation: &DataPrepListAggregationFunctionProperty{
//   							Distinct: jsii.Boolean(false),
//   							InputColumnName: jsii.String("inputColumnName"),
//   							Separator: jsii.String("separator"),
//   						},
//   						PercentileAggregation: &DataPrepPercentileAggregationFunctionProperty{
//   							InputColumnName: jsii.String("inputColumnName"),
//   							PercentileValue: jsii.Number(123),
//   						},
//   						SimpleAggregation: &DataPrepSimpleAggregationFunctionProperty{
//   							FunctionType: jsii.String("functionType"),
//   							InputColumnName: jsii.String("inputColumnName"),
//   						},
//   					},
//   				},
//   			},
//   			ProjectStep: &ProjectOperationProperty{
//   				Alias: jsii.String("alias"),
//   				ProjectedColumns: &[]*string{
//   					jsii.String("projectedColumns"),
//   				},
//   				Source: &TransformOperationSourceProperty{
//   					ColumnIdMappings: &[]interface{}{
//   						&DataSetColumnIdMappingProperty{
//   							SourceColumnId: jsii.String("sourceColumnId"),
//   							TargetColumnId: jsii.String("targetColumnId"),
//   						},
//   					},
//   					TransformOperationId: jsii.String("transformOperationId"),
//   				},
//   			},
//   			RenameColumnsStep: &RenameColumnsOperationProperty{
//   				Alias: jsii.String("alias"),
//   				RenameColumnOperations: &[]interface{}{
//   					&RenameColumnOperationProperty{
//   						ColumnName: jsii.String("columnName"),
//   						NewColumnName: jsii.String("newColumnName"),
//   					},
//   				},
//   				Source: &TransformOperationSourceProperty{
//   					ColumnIdMappings: &[]interface{}{
//   						&DataSetColumnIdMappingProperty{
//   							SourceColumnId: jsii.String("sourceColumnId"),
//   							TargetColumnId: jsii.String("targetColumnId"),
//   						},
//   					},
//   					TransformOperationId: jsii.String("transformOperationId"),
//   				},
//   			},
//   			UnpivotStep: &UnpivotOperationProperty{
//   				Alias: jsii.String("alias"),
//   				ColumnsToUnpivot: &[]interface{}{
//   					&ColumnToUnpivotProperty{
//   						ColumnName: jsii.String("columnName"),
//   						NewValue: jsii.String("newValue"),
//   					},
//   				},
//   				Source: &TransformOperationSourceProperty{
//   					ColumnIdMappings: &[]interface{}{
//   						&DataSetColumnIdMappingProperty{
//   							SourceColumnId: jsii.String("sourceColumnId"),
//   							TargetColumnId: jsii.String("targetColumnId"),
//   						},
//   					},
//   					TransformOperationId: jsii.String("transformOperationId"),
//   				},
//   				UnpivotedLabelColumnId: jsii.String("unpivotedLabelColumnId"),
//   				UnpivotedLabelColumnName: jsii.String("unpivotedLabelColumnName"),
//   				UnpivotedValueColumnId: jsii.String("unpivotedValueColumnId"),
//   				UnpivotedValueColumnName: jsii.String("unpivotedValueColumnName"),
//   			},
//   		},
//   	},
//   }
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-dataset-dataprepconfiguration.html
//
type CfnDataSetPropsMixin_DataPrepConfigurationProperty struct {
	// A map of destination tables that receive the final prepared data.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-dataset-dataprepconfiguration.html#cfn-quicksight-dataset-dataprepconfiguration-destinationtablemap
	//
	DestinationTableMap interface{} `field:"optional" json:"destinationTableMap" yaml:"destinationTableMap"`
	// A map of source tables that provide information about underlying sources.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-dataset-dataprepconfiguration.html#cfn-quicksight-dataset-dataprepconfiguration-sourcetablemap
	//
	SourceTableMap interface{} `field:"optional" json:"sourceTableMap" yaml:"sourceTableMap"`
	// A map of transformation steps that process the data.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-dataset-dataprepconfiguration.html#cfn-quicksight-dataset-dataprepconfiguration-transformstepmap
	//
	TransformStepMap interface{} `field:"optional" json:"transformStepMap" yaml:"transformStepMap"`
}

