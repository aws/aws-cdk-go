package awssam


// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { aws_sam as sam } from '@aws-cdk/cfn-property-mixins';
//   const alexaSkillEventProperty: sam.CfnFunctionPropsMixin.AlexaSkillEventProperty = {
//     skillId: 'skillId',
//   };
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-serverless-function-alexaskillevent.html
//
type CfnFunctionPropsMixin_AlexaSkillEventProperty struct {
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-serverless-function-alexaskillevent.html#cfn-serverless-function-alexaskillevent-skillid
	//
	SkillId *string `field:"optional" json:"skillId" yaml:"skillId"`
}

