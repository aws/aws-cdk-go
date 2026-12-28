package awsquicksight


// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { aws_quicksight as quicksight } from '@aws-cdk/cfn-property-mixins';
//   const customInstructionsProperty: quicksight.CfnTopicV2PropsMixin.CustomInstructionsProperty = {
//     customInstructionsString: 'customInstructionsString',
//   };
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-topicv2-custominstructions.html
//
type CfnTopicV2PropsMixin_CustomInstructionsProperty struct {
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-topicv2-custominstructions.html#cfn-quicksight-topicv2-custominstructions-custominstructionsstring
	//
	CustomInstructionsString *string `field:"optional" json:"customInstructionsString" yaml:"customInstructionsString"`
}

