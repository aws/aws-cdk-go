package awss3outposts


// The failure reason, if any, for a create or delete endpoint operation.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { aws_s3outposts as s3outposts } from '@aws-cdk/cfn-property-mixins';
//   const failedReasonProperty: s3outposts.CfnEndpointPropsMixin.FailedReasonProperty = {
//     errorCode: 'errorCode',
//     message: 'message',
//   };
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-s3outposts-endpoint-failedreason.html
//
type CfnEndpointPropsMixin_FailedReasonProperty struct {
	// The failure code, if any, for a create or delete endpoint operation.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-s3outposts-endpoint-failedreason.html#cfn-s3outposts-endpoint-failedreason-errorcode
	//
	ErrorCode *string `field:"optional" json:"errorCode" yaml:"errorCode"`
	// Additional error details describing the endpoint failure and recommended action.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-s3outposts-endpoint-failedreason.html#cfn-s3outposts-endpoint-failedreason-message
	//
	Message *string `field:"optional" json:"message" yaml:"message"`
}

