package awsquicksight


// Specifies the source of data for a transform operation, including the source operation and column mappings.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { aws_quicksight as quicksight } from '@aws-cdk/cfn-property-mixins';
//   const transformOperationSourceProperty: quicksight.CfnDataSetPropsMixin.TransformOperationSourceProperty = {
//     columnIdMappings: [{
//       sourceColumnId: 'sourceColumnId',
//       targetColumnId: 'targetColumnId',
//     }],
//     transformOperationId: 'transformOperationId',
//   };
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-dataset-transformoperationsource.html
//
type CfnDataSetPropsMixin_TransformOperationSourceProperty struct {
	// The mappings between source column identifiers and target column identifiers for this transformation.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-dataset-transformoperationsource.html#cfn-quicksight-dataset-transformoperationsource-columnidmappings
	//
	ColumnIdMappings interface{} `field:"optional" json:"columnIdMappings" yaml:"columnIdMappings"`
	// The identifier of the transform operation that provides input data.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-dataset-transformoperationsource.html#cfn-quicksight-dataset-transformoperationsource-transformoperationid
	//
	TransformOperationId *string `field:"optional" json:"transformOperationId" yaml:"transformOperationId"`
}

