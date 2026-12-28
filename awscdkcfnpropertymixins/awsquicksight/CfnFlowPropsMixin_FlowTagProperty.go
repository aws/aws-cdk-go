package awsquicksight


// A key-value pair to associate with the flow resource.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { aws_quicksight as quicksight } from '@aws-cdk/cfn-property-mixins';
//   const flowTagProperty: quicksight.CfnFlowPropsMixin.FlowTagProperty = {
//     key: 'key',
//     value: 'value',
//   };
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-flow-flowtag.html
//
type CfnFlowPropsMixin_FlowTagProperty struct {
	// The key name of the tag.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-flow-flowtag.html#cfn-quicksight-flow-flowtag-key
	//
	Key *string `field:"optional" json:"key" yaml:"key"`
	// The value for the tag.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-flow-flowtag.html#cfn-quicksight-flow-flowtag-value
	//
	Value *string `field:"optional" json:"value" yaml:"value"`
}

