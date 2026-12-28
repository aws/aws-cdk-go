package awssam


// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { aws_sam as sam } from '@aws-cdk/cfn-property-mixins';
//   const deadLetterQueueProperty: sam.CfnFunctionPropsMixin.DeadLetterQueueProperty = {
//     targetArn: 'targetArn',
//     type: 'type',
//   };
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-serverless-function-deadletterqueue.html
//
type CfnFunctionPropsMixin_DeadLetterQueueProperty struct {
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-serverless-function-deadletterqueue.html#cfn-serverless-function-deadletterqueue-targetarn
	//
	TargetArn *string `field:"optional" json:"targetArn" yaml:"targetArn"`
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-serverless-function-deadletterqueue.html#cfn-serverless-function-deadletterqueue-type
	//
	Type *string `field:"optional" json:"type" yaml:"type"`
}

