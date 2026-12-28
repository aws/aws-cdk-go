package awsquicksight


// A transform operation that renames a column.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { aws_quicksight as quicksight } from '@aws-cdk/cfn-property-mixins';
//   const renameColumnOperationProperty: quicksight.CfnDataSetPropsMixin.RenameColumnOperationProperty = {
//     columnName: 'columnName',
//     newColumnName: 'newColumnName',
//   };
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-dataset-renamecolumnoperation.html
//
type CfnDataSetPropsMixin_RenameColumnOperationProperty struct {
	// The name of the column to be renamed.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-dataset-renamecolumnoperation.html#cfn-quicksight-dataset-renamecolumnoperation-columnname
	//
	ColumnName *string `field:"optional" json:"columnName" yaml:"columnName"`
	// The new name for the column.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-dataset-renamecolumnoperation.html#cfn-quicksight-dataset-renamecolumnoperation-newcolumnname
	//
	NewColumnName *string `field:"optional" json:"newColumnName" yaml:"newColumnName"`
}

