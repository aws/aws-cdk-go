package awsdsql


// Restores the cluster from a source cluster's data at a point in time.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import "github.com/aws/aws-cdk-go/awscdk"
//
//   pointInTimeSourceProperty := &PointInTimeSourceProperty{
//   	SourceClusterIdentifier: jsii.String("sourceClusterIdentifier"),
//   	Target: &PointInTimeTargetProperty{
//   		Timespec: &TimespecProperty{
//   			Seconds: jsii.Number(123),
//
//   			// the properties below are optional
//   			Nanoseconds: jsii.Number(123),
//   		},
//   		Timestamp: jsii.String("timestamp"),
//   	},
//   }
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-dsql-cluster-pointintimesource.html
//
type CfnCluster_PointInTimeSourceProperty struct {
	// The ID or ARN of the source cluster, in the same account and Region.
	//
	// A deleted cluster that is still inside its recovery window can be a source.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-dsql-cluster-pointintimesource.html#cfn-dsql-cluster-pointintimesource-sourceclusteridentifier
	//
	SourceClusterIdentifier *string `field:"required" json:"sourceClusterIdentifier" yaml:"sourceClusterIdentifier"`
	// The point in the source cluster's history to restore.
	//
	// Specify exactly one of Timestamp or Timespec.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-dsql-cluster-pointintimesource.html#cfn-dsql-cluster-pointintimesource-target
	//
	Target interface{} `field:"required" json:"target" yaml:"target"`
}

