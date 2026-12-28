package awssam


// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { aws_sam as sam } from '@aws-cdk/cfn-property-mixins';
//   const streamSAMPTProperty: sam.CfnFunctionPropsMixin.StreamSAMPTProperty = {
//     streamName: 'streamName',
//   };
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-serverless-function-streamsampt.html
//
type CfnFunctionPropsMixin_StreamSAMPTProperty struct {
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-serverless-function-streamsampt.html#cfn-serverless-function-streamsampt-streamname
	//
	StreamName *string `field:"optional" json:"streamName" yaml:"streamName"`
}

