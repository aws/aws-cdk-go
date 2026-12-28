package awsdsql


// Creates this cluster from another cluster's data.
//
// Keep this property in the template for the life of the cluster: changing or removing it replaces the cluster with a new one, and CloudFormation deletes this cluster unless UpdateReplacePolicy is Retain.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import "github.com/aws/aws-cdk-go/awscdk"
//
//   sourceProperty := &SourceProperty{
//   	PointInTime: &PointInTimeSourceProperty{
//   		SourceClusterIdentifier: jsii.String("sourceClusterIdentifier"),
//   		Target: &PointInTimeTargetProperty{
//   			Timespec: &TimespecProperty{
//   				Seconds: jsii.Number(123),
//
//   				// the properties below are optional
//   				Nanoseconds: jsii.Number(123),
//   			},
//   			Timestamp: jsii.String("timestamp"),
//   		},
//   	},
//   }
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-dsql-cluster-source.html
//
type CfnCluster_SourceProperty struct {
	// Restores the cluster from a source cluster's data at a point in time.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-dsql-cluster-source.html#cfn-dsql-cluster-source-pointintime
	//
	PointInTime interface{} `field:"required" json:"pointInTime" yaml:"pointInTime"`
}

