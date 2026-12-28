package awsdsql


// The point in the source cluster's history to restore.
//
// Specify exactly one of Timestamp or Timespec.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import "github.com/aws/aws-cdk-go/awscdkcfnpropertymixins"
//
//   pointInTimeTargetProperty := &PointInTimeTargetProperty{
//   	Timespec: &TimespecProperty{
//   		Nanoseconds: jsii.Number(123),
//   		Seconds: jsii.Number(123),
//   	},
//   	Timestamp: jsii.String("timestamp"),
//   }
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-dsql-cluster-pointintimetarget.html
//
type CfnClusterPropsMixin_PointInTimeTargetProperty struct {
	// An instant as seconds and nanoseconds since 1970-01-01T00:00:00Z.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-dsql-cluster-pointintimetarget.html#cfn-dsql-cluster-pointintimetarget-timespec
	//
	Timespec interface{} `field:"optional" json:"timespec" yaml:"timespec"`
	// An instant in RFC 3339 format, for example 2026-06-13T18:30:00Z.
	//
	// Fractional seconds are kept to the millisecond.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-dsql-cluster-pointintimetarget.html#cfn-dsql-cluster-pointintimetarget-timestamp
	//
	Timestamp *string `field:"optional" json:"timestamp" yaml:"timestamp"`
}

