package awssam


// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { aws_sam as sam } from '@aws-cdk/cfn-property-mixins';
//   const s3KeyFilterProperty: sam.CfnFunctionPropsMixin.S3KeyFilterProperty = {
//     rules: [{
//       name: 'name',
//       value: 'value',
//     }],
//   };
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-serverless-function-s3keyfilter.html
//
type CfnFunctionPropsMixin_S3KeyFilterProperty struct {
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-serverless-function-s3keyfilter.html#cfn-serverless-function-s3keyfilter-rules
	//
	Rules interface{} `field:"optional" json:"rules" yaml:"rules"`
}

