package awsquicksight


// A transform operation that renames one or more columns in the dataset.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { aws_quicksight as quicksight } from '@aws-cdk/cfn-property-mixins';
//   const renameColumnsOperationProperty: quicksight.CfnDataSetPropsMixin.RenameColumnsOperationProperty = {
//     alias: 'alias',
//     renameColumnOperations: [{
//       columnName: 'columnName',
//       newColumnName: 'newColumnName',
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
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-dataset-renamecolumnsoperation.html
//
type CfnDataSetPropsMixin_RenameColumnsOperationProperty struct {
	// Alias for this operation.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-dataset-renamecolumnsoperation.html#cfn-quicksight-dataset-renamecolumnsoperation-alias
	//
	Alias *string `field:"optional" json:"alias" yaml:"alias"`
	// The list of column rename operations to perform, specifying old and new column names.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-dataset-renamecolumnsoperation.html#cfn-quicksight-dataset-renamecolumnsoperation-renamecolumnoperations
	//
	RenameColumnOperations interface{} `field:"optional" json:"renameColumnOperations" yaml:"renameColumnOperations"`
	// The source transform operation that provides input data for column renaming.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-dataset-renamecolumnsoperation.html#cfn-quicksight-dataset-renamecolumnsoperation-source
	//
	Source interface{} `field:"optional" json:"source" yaml:"source"`
}

