package awssam


// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { aws_sam as sam } from '@aws-cdk/cfn-property-mixins';
//
//   declare const statement: any;
//   const iAMPolicyDocumentProperty: sam.CfnStateMachinePropsMixin.IAMPolicyDocumentProperty = {
//     statement: statement,
//     version: 'version',
//   };
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-serverless-statemachine-iampolicydocument.html
//
type CfnStateMachinePropsMixin_IAMPolicyDocumentProperty struct {
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-serverless-statemachine-iampolicydocument.html#cfn-serverless-statemachine-iampolicydocument-statement
	//
	Statement interface{} `field:"optional" json:"statement" yaml:"statement"`
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-serverless-statemachine-iampolicydocument.html#cfn-serverless-statemachine-iampolicydocument-version
	//
	Version *string `field:"optional" json:"version" yaml:"version"`
}

