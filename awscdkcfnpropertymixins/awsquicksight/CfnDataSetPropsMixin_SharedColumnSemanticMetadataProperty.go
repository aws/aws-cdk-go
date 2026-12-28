package awsquicksight


// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { aws_quicksight as quicksight } from '@aws-cdk/cfn-property-mixins';
//   const sharedColumnSemanticMetadataProperty: quicksight.CfnDataSetPropsMixin.SharedColumnSemanticMetadataProperty = {
//     columnNames: ['columnNames'],
//     columnProperties: [{
//       additionalNotes: {
//         text: 'text',
//       },
//       description: {
//         text: 'text',
//       },
//       semanticType: {
//         geographicalRole: 'geographicalRole',
//       },
//     }],
//   };
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-dataset-sharedcolumnsemanticmetadata.html
//
type CfnDataSetPropsMixin_SharedColumnSemanticMetadataProperty struct {
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-dataset-sharedcolumnsemanticmetadata.html#cfn-quicksight-dataset-sharedcolumnsemanticmetadata-columnnames
	//
	ColumnNames *[]*string `field:"optional" json:"columnNames" yaml:"columnNames"`
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-dataset-sharedcolumnsemanticmetadata.html#cfn-quicksight-dataset-sharedcolumnsemanticmetadata-columnproperties
	//
	ColumnProperties interface{} `field:"optional" json:"columnProperties" yaml:"columnProperties"`
}

