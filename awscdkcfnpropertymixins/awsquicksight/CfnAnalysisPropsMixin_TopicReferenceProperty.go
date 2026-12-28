package awsquicksight


// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { aws_quicksight as quicksight } from '@aws-cdk/cfn-property-mixins';
//   const topicReferenceProperty: quicksight.CfnAnalysisPropsMixin.TopicReferenceProperty = {
//     topicArn: 'topicArn',
//     topicPlaceholder: 'topicPlaceholder',
//   };
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-analysis-topicreference.html
//
type CfnAnalysisPropsMixin_TopicReferenceProperty struct {
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-analysis-topicreference.html#cfn-quicksight-analysis-topicreference-topicarn
	//
	TopicArn *string `field:"optional" json:"topicArn" yaml:"topicArn"`
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-analysis-topicreference.html#cfn-quicksight-analysis-topicreference-topicplaceholder
	//
	TopicPlaceholder *string `field:"optional" json:"topicPlaceholder" yaml:"topicPlaceholder"`
}

