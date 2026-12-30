package awss3tables


// Specifies the replication metrics configuration for a destination.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import "github.com/aws/aws-cdk-go/awscdkcfnpropertymixins"
//
//   replicationMetricsProperty := &ReplicationMetricsProperty{
//   	Status: jsii.String("status"),
//   }
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-s3tables-tablebucket-replicationmetrics.html
//
type CfnTableBucketPropsMixin_ReplicationMetricsProperty struct {
	// The status of the replication metrics configuration.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-s3tables-tablebucket-replicationmetrics.html#cfn-s3tables-tablebucket-replicationmetrics-status
	//
	Status *string `field:"optional" json:"status" yaml:"status"`
}

