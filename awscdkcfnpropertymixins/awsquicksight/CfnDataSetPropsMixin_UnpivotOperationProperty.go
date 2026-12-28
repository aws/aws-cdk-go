package awsquicksight


// A transform operation that converts columns into rows, normalizing the data structure.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { aws_quicksight as quicksight } from '@aws-cdk/cfn-property-mixins';
//   const unpivotOperationProperty: quicksight.CfnDataSetPropsMixin.UnpivotOperationProperty = {
//     alias: 'alias',
//     columnsToUnpivot: [{
//       columnName: 'columnName',
//       newValue: 'newValue',
//     }],
//     source: {
//       columnIdMappings: [{
//         sourceColumnId: 'sourceColumnId',
//         targetColumnId: 'targetColumnId',
//       }],
//       transformOperationId: 'transformOperationId',
//     },
//     unpivotedLabelColumnId: 'unpivotedLabelColumnId',
//     unpivotedLabelColumnName: 'unpivotedLabelColumnName',
//     unpivotedValueColumnId: 'unpivotedValueColumnId',
//     unpivotedValueColumnName: 'unpivotedValueColumnName',
//   };
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-dataset-unpivotoperation.html
//
type CfnDataSetPropsMixin_UnpivotOperationProperty struct {
	// Alias for this operation.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-dataset-unpivotoperation.html#cfn-quicksight-dataset-unpivotoperation-alias
	//
	Alias *string `field:"optional" json:"alias" yaml:"alias"`
	// The list of columns to unpivot from the source data.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-dataset-unpivotoperation.html#cfn-quicksight-dataset-unpivotoperation-columnstounpivot
	//
	ColumnsToUnpivot interface{} `field:"optional" json:"columnsToUnpivot" yaml:"columnsToUnpivot"`
	// The source transform operation that provides input data for unpivoting.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-dataset-unpivotoperation.html#cfn-quicksight-dataset-unpivotoperation-source
	//
	Source interface{} `field:"optional" json:"source" yaml:"source"`
	// A unique identifier for the new column that will contain the unpivoted column names.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-dataset-unpivotoperation.html#cfn-quicksight-dataset-unpivotoperation-unpivotedlabelcolumnid
	//
	UnpivotedLabelColumnId *string `field:"optional" json:"unpivotedLabelColumnId" yaml:"unpivotedLabelColumnId"`
	// The name for the new column that will contain the unpivoted column names.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-dataset-unpivotoperation.html#cfn-quicksight-dataset-unpivotoperation-unpivotedlabelcolumnname
	//
	UnpivotedLabelColumnName *string `field:"optional" json:"unpivotedLabelColumnName" yaml:"unpivotedLabelColumnName"`
	// A unique identifier for the new column that will contain the unpivoted values.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-dataset-unpivotoperation.html#cfn-quicksight-dataset-unpivotoperation-unpivotedvaluecolumnid
	//
	UnpivotedValueColumnId *string `field:"optional" json:"unpivotedValueColumnId" yaml:"unpivotedValueColumnId"`
	// The name for the new column that will contain the unpivoted values.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-dataset-unpivotoperation.html#cfn-quicksight-dataset-unpivotoperation-unpivotedvaluecolumnname
	//
	UnpivotedValueColumnName *string `field:"optional" json:"unpivotedValueColumnName" yaml:"unpivotedValueColumnName"`
}

