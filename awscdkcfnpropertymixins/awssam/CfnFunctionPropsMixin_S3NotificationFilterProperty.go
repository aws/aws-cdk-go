package awssam


// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { aws_sam as sam } from '@aws-cdk/cfn-property-mixins';
//   const s3NotificationFilterProperty: sam.CfnFunctionPropsMixin.S3NotificationFilterProperty = {
//     s3Key: {
//       rules: [{
//         name: 'name',
//         value: 'value',
//       }],
//     },
//   };
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-serverless-function-s3notificationfilter.html
//
type CfnFunctionPropsMixin_S3NotificationFilterProperty struct {
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-serverless-function-s3notificationfilter.html#cfn-serverless-function-s3notificationfilter-s3key
	//
	S3Key interface{} `field:"optional" json:"s3Key" yaml:"s3Key"`
}

