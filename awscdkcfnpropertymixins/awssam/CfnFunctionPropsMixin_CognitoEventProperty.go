package awssam


// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { aws_sam as sam } from '@aws-cdk/cfn-property-mixins';
//   const cognitoEventProperty: sam.CfnFunctionPropsMixin.CognitoEventProperty = {
//     trigger: 'trigger',
//     userPool: 'userPool',
//   };
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-serverless-function-cognitoevent.html
//
type CfnFunctionPropsMixin_CognitoEventProperty struct {
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-serverless-function-cognitoevent.html#cfn-serverless-function-cognitoevent-trigger
	//
	Trigger *string `field:"optional" json:"trigger" yaml:"trigger"`
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-serverless-function-cognitoevent.html#cfn-serverless-function-cognitoevent-userpool
	//
	UserPool *string `field:"optional" json:"userPool" yaml:"userPool"`
}

