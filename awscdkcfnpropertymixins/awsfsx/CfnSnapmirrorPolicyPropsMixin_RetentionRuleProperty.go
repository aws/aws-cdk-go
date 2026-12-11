package awsfsx


// A rule that retains snapshots with a SnapMirror label on the destination.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import "github.com/aws/aws-cdk-go/awscdkcfnpropertymixins"
//
//   retentionRuleProperty := &RetentionRuleProperty{
//   	Count: jsii.Number(123),
//   	CreationSchedule: jsii.String("creationSchedule"),
//   	Label: jsii.String("label"),
//   }
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-fsx-snapmirrorpolicy-retentionrule.html
//
type CfnSnapmirrorPolicyPropsMixin_RetentionRuleProperty struct {
	// The number of snapshots with this label to retain on the destination.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-fsx-snapmirrorpolicy-retentionrule.html#cfn-fsx-snapmirrorpolicy-retentionrule-count
	//
	Count *float64 `field:"optional" json:"count" yaml:"count"`
	// The name of an ONTAP job schedule that creates snapshots with this label on the destination.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-fsx-snapmirrorpolicy-retentionrule.html#cfn-fsx-snapmirrorpolicy-retentionrule-creationschedule
	//
	CreationSchedule *string `field:"optional" json:"creationSchedule" yaml:"creationSchedule"`
	// The SnapMirror label of the snapshots this rule retains.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-fsx-snapmirrorpolicy-retentionrule.html#cfn-fsx-snapmirrorpolicy-retentionrule-label
	//
	Label *string `field:"optional" json:"label" yaml:"label"`
}

