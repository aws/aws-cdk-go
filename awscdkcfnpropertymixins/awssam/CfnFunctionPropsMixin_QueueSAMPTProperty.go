package awssam


// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { aws_sam as sam } from '@aws-cdk/cfn-property-mixins';
//   const queueSAMPTProperty: sam.CfnFunctionPropsMixin.QueueSAMPTProperty = {
//     queueName: 'queueName',
//   };
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-serverless-function-queuesampt.html
//
type CfnFunctionPropsMixin_QueueSAMPTProperty struct {
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-serverless-function-queuesampt.html#cfn-serverless-function-queuesampt-queuename
	//
	QueueName *string `field:"optional" json:"queueName" yaml:"queueName"`
}

