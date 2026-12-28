package awsstepfunctions


// The `TagsEntry` property specifies *tags* to identify a state machine.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { aws_stepfunctions as stepfunctions } from '@aws-cdk/cfn-property-mixins';
//   const tagsEntryProperty: stepfunctions.CfnStateMachinePropsMixin.TagsEntryProperty = {
//     key: 'key',
//     value: 'value',
//   };
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-stepfunctions-statemachine-tagsentry.html
//
type CfnStateMachinePropsMixin_TagsEntryProperty struct {
	// The `key` for a key-value pair in a tag entry.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-stepfunctions-statemachine-tagsentry.html#cfn-stepfunctions-statemachine-tagsentry-key
	//
	Key *string `field:"optional" json:"key" yaml:"key"`
	// The `value` for a key-value pair in a tag entry.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-stepfunctions-statemachine-tagsentry.html#cfn-stepfunctions-statemachine-tagsentry-value
	//
	Value *string `field:"optional" json:"value" yaml:"value"`
}

