package awssam


// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { aws_sam as sam } from '@aws-cdk/cfn-property-mixins';
//   const topicSAMPTProperty: sam.CfnFunctionPropsMixin.TopicSAMPTProperty = {
//     topicName: 'topicName',
//   };
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-serverless-function-topicsampt.html
//
type CfnFunctionPropsMixin_TopicSAMPTProperty struct {
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-serverless-function-topicsampt.html#cfn-serverless-function-topicsampt-topicname
	//
	TopicName *string `field:"optional" json:"topicName" yaml:"topicName"`
}

