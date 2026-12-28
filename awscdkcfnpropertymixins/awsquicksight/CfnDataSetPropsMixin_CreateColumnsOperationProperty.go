package awsquicksight


// A transform operation that creates calculated columns.
//
// Columns created in one such operation form a lexical closure.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { aws_quicksight as quicksight } from '@aws-cdk/cfn-property-mixins';
//   const createColumnsOperationProperty: quicksight.CfnDataSetPropsMixin.CreateColumnsOperationProperty = {
//     alias: 'alias',
//     columns: [{
//       columnId: 'columnId',
//       columnName: 'columnName',
//       expression: 'expression',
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
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-dataset-createcolumnsoperation.html
//
type CfnDataSetPropsMixin_CreateColumnsOperationProperty struct {
	// Alias for this operation.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-dataset-createcolumnsoperation.html#cfn-quicksight-dataset-createcolumnsoperation-alias
	//
	Alias *string `field:"optional" json:"alias" yaml:"alias"`
	// Calculated columns to create.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-dataset-createcolumnsoperation.html#cfn-quicksight-dataset-createcolumnsoperation-columns
	//
	Columns interface{} `field:"optional" json:"columns" yaml:"columns"`
	// The source transform operation that provides input data for creating new calculated columns.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-dataset-createcolumnsoperation.html#cfn-quicksight-dataset-createcolumnsoperation-source
	//
	Source interface{} `field:"optional" json:"source" yaml:"source"`
}

