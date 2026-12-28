package awsquicksight


// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { aws_quicksight as quicksight } from '@aws-cdk/cfn-property-mixins';
//   const tableSemanticMetadataProperty: quicksight.CfnDataSetPropsMixin.TableSemanticMetadataProperty = {
//     columnMetadata: [{
//       columnNames: ['columnNames'],
//       columnProperties: [{
//         additionalNotes: {
//           text: 'text',
//         },
//         description: {
//           text: 'text',
//         },
//         semanticType: {
//           geographicalRole: 'geographicalRole',
//         },
//       }],
//     }],
//   };
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-dataset-tablesemanticmetadata.html
//
type CfnDataSetPropsMixin_TableSemanticMetadataProperty struct {
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-dataset-tablesemanticmetadata.html#cfn-quicksight-dataset-tablesemanticmetadata-columnmetadata
	//
	ColumnMetadata interface{} `field:"optional" json:"columnMetadata" yaml:"columnMetadata"`
}

