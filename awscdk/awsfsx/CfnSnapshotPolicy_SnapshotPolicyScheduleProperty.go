package awsfsx


// A schedule within a snapshot policy.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import "github.com/aws/aws-cdk-go/awscdk"
//
//   snapshotPolicyScheduleProperty := &SnapshotPolicyScheduleProperty{
//   	Count: jsii.Number(123),
//   	Name: jsii.String("name"),
//
//   	// the properties below are optional
//   	Prefix: jsii.String("prefix"),
//   	RetentionPeriod: &SnapshotPolicyRetentionPeriodProperty{
//   		Type: jsii.String("type"),
//
//   		// the properties below are optional
//   		Value: jsii.Number(123),
//   	},
//   	SnapmirrorLabel: jsii.String("snapmirrorLabel"),
//   }
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-fsx-snapshotpolicy-snapshotpolicyschedule.html
//
type CfnSnapshotPolicy_SnapshotPolicyScheduleProperty struct {
	// The maximum number of snapshots to retain for this schedule.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-fsx-snapshotpolicy-snapshotpolicyschedule.html#cfn-fsx-snapshotpolicy-snapshotpolicyschedule-count
	//
	Count *float64 `field:"required" json:"count" yaml:"count"`
	// The name of the ONTAP job schedule that triggers snapshot creation, for example hourly, daily, or weekly.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-fsx-snapshotpolicy-snapshotpolicyschedule.html#cfn-fsx-snapshotpolicy-snapshotpolicyschedule-name
	//
	Name *string `field:"required" json:"name" yaml:"name"`
	// The prefix applied to the names of snapshots created by this schedule.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-fsx-snapshotpolicy-snapshotpolicyschedule.html#cfn-fsx-snapshotpolicy-snapshotpolicyschedule-prefix
	//
	Prefix *string `field:"optional" json:"prefix" yaml:"prefix"`
	// How long to retain snapshots created by a schedule.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-fsx-snapshotpolicy-snapshotpolicyschedule.html#cfn-fsx-snapshotpolicy-snapshotpolicyschedule-retentionperiod
	//
	RetentionPeriod interface{} `field:"optional" json:"retentionPeriod" yaml:"retentionPeriod"`
	// The SnapMirror label applied to snapshots created by this schedule.
	//
	// SnapMirror policies use this label to select snapshots to replicate.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-fsx-snapshotpolicy-snapshotpolicyschedule.html#cfn-fsx-snapshotpolicy-snapshotpolicyschedule-snapmirrorlabel
	//
	SnapmirrorLabel *string `field:"optional" json:"snapmirrorLabel" yaml:"snapmirrorLabel"`
}

