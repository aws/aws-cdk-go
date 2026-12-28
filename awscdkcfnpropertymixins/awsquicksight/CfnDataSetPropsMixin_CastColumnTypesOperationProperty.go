package awsquicksight


// A transform operation that changes the data types of one or more columns in the dataset.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { aws_quicksight as quicksight } from '@aws-cdk/cfn-property-mixins';
//   const castColumnTypesOperationProperty: quicksight.CfnDataSetPropsMixin.CastColumnTypesOperationProperty = {
//     alias: 'alias',
//     castColumnTypeOperations: [{
//       columnName: 'columnName',
//       format: 'format',
//       newColumnType: 'newColumnType',
//       subType: 'subType',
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
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-dataset-castcolumntypesoperation.html
//
type CfnDataSetPropsMixin_CastColumnTypesOperationProperty struct {
	// Alias for this operation.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-dataset-castcolumntypesoperation.html#cfn-quicksight-dataset-castcolumntypesoperation-alias
	//
	Alias *string `field:"optional" json:"alias" yaml:"alias"`
	// The list of column type casting operations to perform.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-dataset-castcolumntypesoperation.html#cfn-quicksight-dataset-castcolumntypesoperation-castcolumntypeoperations
	//
	CastColumnTypeOperations interface{} `field:"optional" json:"castColumnTypeOperations" yaml:"castColumnTypeOperations"`
	// The source transform operation that provides input data for the type casting.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-dataset-castcolumntypesoperation.html#cfn-quicksight-dataset-castcolumntypesoperation-source
	//
	Source interface{} `field:"optional" json:"source" yaml:"source"`
}

