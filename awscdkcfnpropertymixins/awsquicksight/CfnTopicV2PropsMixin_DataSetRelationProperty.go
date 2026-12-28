package awsquicksight


// A relation between two datasets referenced by a V2 (SEMANTIC_VIEW) topic.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { aws_quicksight as quicksight } from '@aws-cdk/cfn-property-mixins';
//   const dataSetRelationProperty: quicksight.CfnTopicV2PropsMixin.DataSetRelationProperty = {
//     left: {
//       columnNames: ['columnNames'],
//       dataSetArn: 'dataSetArn',
//     },
//     right: {
//       columnNames: ['columnNames'],
//       dataSetArn: 'dataSetArn',
//     },
//   };
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-topicv2-datasetrelation.html
//
type CfnTopicV2PropsMixin_DataSetRelationProperty struct {
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-topicv2-datasetrelation.html#cfn-quicksight-topicv2-datasetrelation-left
	//
	Left interface{} `field:"optional" json:"left" yaml:"left"`
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-topicv2-datasetrelation.html#cfn-quicksight-topicv2-datasetrelation-right
	//
	Right interface{} `field:"optional" json:"right" yaml:"right"`
}

