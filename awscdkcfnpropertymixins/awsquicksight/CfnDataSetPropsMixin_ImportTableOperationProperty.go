package awsquicksight


// A transform operation that imports data from a source table.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { aws_quicksight as quicksight } from '@aws-cdk/cfn-property-mixins';
//   const importTableOperationProperty: quicksight.CfnDataSetPropsMixin.ImportTableOperationProperty = {
//     alias: 'alias',
//     source: {
//       columnIdMappings: [{
//         sourceColumnId: 'sourceColumnId',
//         targetColumnId: 'targetColumnId',
//       }],
//       sourceTableId: 'sourceTableId',
//     },
//   };
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-dataset-importtableoperation.html
//
type CfnDataSetPropsMixin_ImportTableOperationProperty struct {
	// Alias for this operation.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-dataset-importtableoperation.html#cfn-quicksight-dataset-importtableoperation-alias
	//
	Alias *string `field:"optional" json:"alias" yaml:"alias"`
	// The source configuration that specifies which source table to import and any column mappings.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-dataset-importtableoperation.html#cfn-quicksight-dataset-importtableoperation-source
	//
	Source interface{} `field:"optional" json:"source" yaml:"source"`
}

