package awss3tables


// A replication destination.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { aws_s3tables as s3tables } from '@aws-cdk/cfn-property-mixins';
//   const replicationDestinationProperty: s3tables.CfnTableBucketPropsMixin.ReplicationDestinationProperty = {
//     destinationTableBucketArn: 'destinationTableBucketArn',
//     metrics: {
//       status: 'status',
//     },
//   };
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-s3tables-tablebucket-replicationdestination.html
//
type CfnTableBucketPropsMixin_ReplicationDestinationProperty struct {
	// The ARN of the destination table bucket.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-s3tables-tablebucket-replicationdestination.html#cfn-s3tables-tablebucket-replicationdestination-destinationtablebucketarn
	//
	DestinationTableBucketArn *string `field:"optional" json:"destinationTableBucketArn" yaml:"destinationTableBucketArn"`
	// Specifies the replication metrics configuration for a destination.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-s3tables-tablebucket-replicationdestination.html#cfn-s3tables-tablebucket-replicationdestination-metrics
	//
	Metrics interface{} `field:"optional" json:"metrics" yaml:"metrics"`
}

