package awsfsx


// How long to retain snapshots created by a schedule.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import "github.com/aws/aws-cdk-go/awscdk"
//
//   snapshotPolicyRetentionPeriodProperty := &SnapshotPolicyRetentionPeriodProperty{
//   	Type: jsii.String("type"),
//
//   	// the properties below are optional
//   	Value: jsii.Number(123),
//   }
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-fsx-snapshotpolicy-snapshotpolicyretentionperiod.html
//
type CfnSnapshotPolicy_SnapshotPolicyRetentionPeriodProperty struct {
	// The unit of the retention period, or INFINITE to retain snapshots indefinitely.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-fsx-snapshotpolicy-snapshotpolicyretentionperiod.html#cfn-fsx-snapshotpolicy-snapshotpolicyretentionperiod-type
	//
	Type *string `field:"required" json:"type" yaml:"type"`
	// The length of the retention period, in the unit given by Type.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-fsx-snapshotpolicy-snapshotpolicyretentionperiod.html#cfn-fsx-snapshotpolicy-snapshotpolicyretentionperiod-value
	//
	Value *float64 `field:"optional" json:"value" yaml:"value"`
}

