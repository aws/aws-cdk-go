package awsquicksight


// Configuration for data preparation operations, defining the complete pipeline from source tables through transformations to destination tables.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import "github.com/aws/aws-cdk-go/awscdk"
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
//   						Name: jsii.String("name"),
//   						Type: jsii.String("type"),
//
//   						// the properties below are optional
//   						Id: jsii.String("id"),
//   						SubType: jsii.String("subType"),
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
//   								Separator: jsii.String("separator"),
//
//   								// the properties below are optional
//   								InputColumnName: jsii.String("inputColumnName"),
//   							},
//   							PercentileAggregation: &DataPrepPercentileAggregationFunctionProperty{
//   								PercentileValue: jsii.Number(123),
//
//   								// the properties below are optional
//   								InputColumnName: jsii.String("inputColumnName"),
//   							},
//   							SimpleAggregation: &DataPrepSimpleAggregationFunctionProperty{
//   								FunctionType: jsii.String("functionType"),
//
//   								// the properties below are optional
//   								InputColumnName: jsii.String("inputColumnName"),
//   							},
//   						},
//   						NewColumnId: jsii.String("newColumnId"),
//   						NewColumnName: jsii.String("newColumnName"),
//   					},
//   				},
//   				Alias: jsii.String("alias"),
//   				Source: &TransformOperationSourceProperty{
//   					TransformOperationId: jsii.String("transformOperationId"),
//
//   					// the properties below are optional
//   					ColumnIdMappings: &[]interface{}{
//   						&DataSetColumnIdMappingProperty{
//   							SourceColumnId: jsii.String("sourceColumnId"),
//   							TargetColumnId: jsii.String("targetColumnId"),
//   						},
//   					},
//   				},
//
//   				// the properties below are optional
//   				GroupByColumnNames: &[]*string{
//   					jsii.String("groupByColumnNames"),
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
//
//   				// the properties below are optional
//   				FirstSource: &TransformOperationSourceProperty{
//   					TransformOperationId: jsii.String("transformOperationId"),
//
//   					// the properties below are optional
//   					ColumnIdMappings: &[]interface{}{
//   						&DataSetColumnIdMappingProperty{
//   							SourceColumnId: jsii.String("sourceColumnId"),
//   							TargetColumnId: jsii.String("targetColumnId"),
//   						},
//   					},
//   				},
//   				SecondSource: &TransformOperationSourceProperty{
//   					TransformOperationId: jsii.String("transformOperationId"),
//
//   					// the properties below are optional
//   					ColumnIdMappings: &[]interface{}{
//   						&DataSetColumnIdMappingProperty{
//   							SourceColumnId: jsii.String("sourceColumnId"),
//   							TargetColumnId: jsii.String("targetColumnId"),
//   						},
//   					},
//   				},
//   			},
//   			CastColumnTypesStep: &CastColumnTypesOperationProperty{
//   				Alias: jsii.String("alias"),
//   				CastColumnTypeOperations: &[]interface{}{
//   					&CastColumnTypeOperationProperty{
//   						ColumnName: jsii.String("columnName"),
//   						NewColumnType: jsii.String("newColumnType"),
//
//   						// the properties below are optional
//   						Format: jsii.String("format"),
//   						SubType: jsii.String("subType"),
//   					},
//   				},
//   				Source: &TransformOperationSourceProperty{
//   					TransformOperationId: jsii.String("transformOperationId"),
//
//   					// the properties below are optional
//   					ColumnIdMappings: &[]interface{}{
//   						&DataSetColumnIdMappingProperty{
//   							SourceColumnId: jsii.String("sourceColumnId"),
//   							TargetColumnId: jsii.String("targetColumnId"),
//   						},
//   					},
//   				},
//   			},
//   			CreateColumnsStep: &CreateColumnsOperationProperty{
//   				Columns: &[]interface{}{
//   					&CalculatedColumnProperty{
//   						ColumnId: jsii.String("columnId"),
//   						ColumnName: jsii.String("columnName"),
//   						Expression: jsii.String("expression"),
//   					},
//   				},
//
//   				// the properties below are optional
//   				Alias: jsii.String("alias"),
//   				Source: &TransformOperationSourceProperty{
//   					TransformOperationId: jsii.String("transformOperationId"),
//
//   					// the properties below are optional
//   					ColumnIdMappings: &[]interface{}{
//   						&DataSetColumnIdMappingProperty{
//   							SourceColumnId: jsii.String("sourceColumnId"),
//   							TargetColumnId: jsii.String("targetColumnId"),
//   						},
//   					},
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
//
//   								// the properties below are optional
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
//
//   								// the properties below are optional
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
//
//   								// the properties below are optional
//   								Value: &DataSetStringFilterValueProperty{
//   									StaticValue: jsii.String("staticValue"),
//   								},
//   							},
//   							ListFilterCondition: &DataSetStringListFilterConditionProperty{
//   								Operator: jsii.String("operator"),
//
//   								// the properties below are optional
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
//   					TransformOperationId: jsii.String("transformOperationId"),
//
//   					// the properties below are optional
//   					ColumnIdMappings: &[]interface{}{
//   						&DataSetColumnIdMappingProperty{
//   							SourceColumnId: jsii.String("sourceColumnId"),
//   							TargetColumnId: jsii.String("targetColumnId"),
//   						},
//   					},
//   				},
//   			},
//   			ImportTableStep: &ImportTableOperationProperty{
//   				Alias: jsii.String("alias"),
//   				Source: &ImportTableOperationSourceProperty{
//   					SourceTableId: jsii.String("sourceTableId"),
//
//   					// the properties below are optional
//   					ColumnIdMappings: &[]interface{}{
//   						&DataSetColumnIdMappingProperty{
//   							SourceColumnId: jsii.String("sourceColumnId"),
//   							TargetColumnId: jsii.String("targetColumnId"),
//   						},
//   					},
//   				},
//   			},
//   			JoinStep: &JoinOperationProperty{
//   				Alias: jsii.String("alias"),
//   				LeftOperand: &TransformOperationSourceProperty{
//   					TransformOperationId: jsii.String("transformOperationId"),
//
//   					// the properties below are optional
//   					ColumnIdMappings: &[]interface{}{
//   						&DataSetColumnIdMappingProperty{
//   							SourceColumnId: jsii.String("sourceColumnId"),
//   							TargetColumnId: jsii.String("targetColumnId"),
//   						},
//   					},
//   				},
//   				OnClause: jsii.String("onClause"),
//   				RightOperand: &TransformOperationSourceProperty{
//   					TransformOperationId: jsii.String("transformOperationId"),
//
//   					// the properties below are optional
//   					ColumnIdMappings: &[]interface{}{
//   						&DataSetColumnIdMappingProperty{
//   							SourceColumnId: jsii.String("sourceColumnId"),
//   							TargetColumnId: jsii.String("targetColumnId"),
//   						},
//   					},
//   				},
//   				Type: jsii.String("type"),
//
//   				// the properties below are optional
//   				LeftOperandProperties: &JoinOperandPropertiesProperty{
//   					OutputColumnNameOverrides: &[]interface{}{
//   						&OutputColumnNameOverrideProperty{
//   							OutputColumnName: jsii.String("outputColumnName"),
//
//   							// the properties below are optional
//   							SourceColumnName: jsii.String("sourceColumnName"),
//   						},
//   					},
//   				},
//   				RightOperandProperties: &JoinOperandPropertiesProperty{
//   					OutputColumnNameOverrides: &[]interface{}{
//   						&OutputColumnNameOverrideProperty{
//   							OutputColumnName: jsii.String("outputColumnName"),
//
//   							// the properties below are optional
//   							SourceColumnName: jsii.String("sourceColumnName"),
//   						},
//   					},
//   				},
//   			},
//   			PivotStep: &PivotOperationProperty{
//   				Alias: jsii.String("alias"),
//   				PivotConfiguration: &PivotConfigurationProperty{
//   					PivotedLabels: &[]interface{}{
//   						&PivotedLabelProperty{
//   							LabelName: jsii.String("labelName"),
//   							NewColumnId: jsii.String("newColumnId"),
//   							NewColumnName: jsii.String("newColumnName"),
//   						},
//   					},
//
//   					// the properties below are optional
//   					LabelColumnName: jsii.String("labelColumnName"),
//   				},
//   				Source: &TransformOperationSourceProperty{
//   					TransformOperationId: jsii.String("transformOperationId"),
//
//   					// the properties below are optional
//   					ColumnIdMappings: &[]interface{}{
//   						&DataSetColumnIdMappingProperty{
//   							SourceColumnId: jsii.String("sourceColumnId"),
//   							TargetColumnId: jsii.String("targetColumnId"),
//   						},
//   					},
//   				},
//   				ValueColumnConfiguration: &ValueColumnConfigurationProperty{
//   					AggregationFunction: &DataPrepAggregationFunctionProperty{
//   						ListAggregation: &DataPrepListAggregationFunctionProperty{
//   							Distinct: jsii.Boolean(false),
//   							Separator: jsii.String("separator"),
//
//   							// the properties below are optional
//   							InputColumnName: jsii.String("inputColumnName"),
//   						},
//   						PercentileAggregation: &DataPrepPercentileAggregationFunctionProperty{
//   							PercentileValue: jsii.Number(123),
//
//   							// the properties below are optional
//   							InputColumnName: jsii.String("inputColumnName"),
//   						},
//   						SimpleAggregation: &DataPrepSimpleAggregationFunctionProperty{
//   							FunctionType: jsii.String("functionType"),
//
//   							// the properties below are optional
//   							InputColumnName: jsii.String("inputColumnName"),
//   						},
//   					},
//   				},
//
//   				// the properties below are optional
//   				GroupByColumnNames: &[]*string{
//   					jsii.String("groupByColumnNames"),
//   				},
//   			},
//   			ProjectStep: &ProjectOperationProperty{
//   				Alias: jsii.String("alias"),
//   				ProjectedColumns: &[]*string{
//   					jsii.String("projectedColumns"),
//   				},
//   				Source: &TransformOperationSourceProperty{
//   					TransformOperationId: jsii.String("transformOperationId"),
//
//   					// the properties below are optional
//   					ColumnIdMappings: &[]interface{}{
//   						&DataSetColumnIdMappingProperty{
//   							SourceColumnId: jsii.String("sourceColumnId"),
//   							TargetColumnId: jsii.String("targetColumnId"),
//   						},
//   					},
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
//   					TransformOperationId: jsii.String("transformOperationId"),
//
//   					// the properties below are optional
//   					ColumnIdMappings: &[]interface{}{
//   						&DataSetColumnIdMappingProperty{
//   							SourceColumnId: jsii.String("sourceColumnId"),
//   							TargetColumnId: jsii.String("targetColumnId"),
//   						},
//   					},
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
//   					TransformOperationId: jsii.String("transformOperationId"),
//
//   					// the properties below are optional
//   					ColumnIdMappings: &[]interface{}{
//   						&DataSetColumnIdMappingProperty{
//   							SourceColumnId: jsii.String("sourceColumnId"),
//   							TargetColumnId: jsii.String("targetColumnId"),
//   						},
//   					},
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
type CfnDataSet_DataPrepConfigurationProperty struct {
	// A map of destination tables that receive the final prepared data.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-dataset-dataprepconfiguration.html#cfn-quicksight-dataset-dataprepconfiguration-destinationtablemap
	//
	DestinationTableMap interface{} `field:"required" json:"destinationTableMap" yaml:"destinationTableMap"`
	// A map of source tables that provide information about underlying sources.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-dataset-dataprepconfiguration.html#cfn-quicksight-dataset-dataprepconfiguration-sourcetablemap
	//
	SourceTableMap interface{} `field:"required" json:"sourceTableMap" yaml:"sourceTableMap"`
	// A map of transformation steps that process the data.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-dataset-dataprepconfiguration.html#cfn-quicksight-dataset-dataprepconfiguration-transformstepmap
	//
	TransformStepMap interface{} `field:"required" json:"transformStepMap" yaml:"transformStepMap"`
}

