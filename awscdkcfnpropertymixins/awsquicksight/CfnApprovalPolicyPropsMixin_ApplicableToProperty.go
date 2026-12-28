package awsquicksight


// Scoping: who the policy applies to.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { aws_quicksight as quicksight } from '@aws-cdk/cfn-property-mixins';
//   const applicableToProperty: quicksight.CfnApprovalPolicyPropsMixin.ApplicableToProperty = {
//     groupArns: ['groupArns'],
//     type: 'type',
//   };
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-approvalpolicy-applicableto.html
//
type CfnApprovalPolicyPropsMixin_ApplicableToProperty struct {
	// Required when type = GROUP.
	//
	// One or more group ARNs.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-approvalpolicy-applicableto.html#cfn-quicksight-approvalpolicy-applicableto-grouparns
	//
	GroupArns *[]*string `field:"optional" json:"groupArns" yaml:"groupArns"`
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-approvalpolicy-applicableto.html#cfn-quicksight-approvalpolicy-applicableto-type
	//
	Type *string `field:"optional" json:"type" yaml:"type"`
}

