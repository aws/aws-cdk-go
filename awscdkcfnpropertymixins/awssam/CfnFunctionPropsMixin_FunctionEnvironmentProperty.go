package awssam


// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { aws_sam as sam } from '@aws-cdk/cfn-property-mixins';
//   const functionEnvironmentProperty: sam.CfnFunctionPropsMixin.FunctionEnvironmentProperty = {
//     variables: {
//       variablesKey: 'variables',
//     },
//   };
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-serverless-function-functionenvironment.html
//
type CfnFunctionPropsMixin_FunctionEnvironmentProperty struct {
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-serverless-function-functionenvironment.html#cfn-serverless-function-functionenvironment-variables
	//
	Variables interface{} `field:"optional" json:"variables" yaml:"variables"`
}

