package awss3tables


// A replication rule for the table bucket.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { aws_s3tables as s3tables } from '@aws-cdk/cfn-property-mixins';
//   const replicationRuleProperty: s3tables.CfnTableBucketPropsMixin.ReplicationRuleProperty = {
//     destinations: [{
//       destinationTableBucketArn: 'destinationTableBucketArn',
//       metrics: {
//         status: 'status',
//       },
//     }],
//   };
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-s3tables-tablebucket-replicationrule.html
//
type CfnTableBucketPropsMixin_ReplicationRuleProperty struct {
	// List of replication destinations.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-s3tables-tablebucket-replicationrule.html#cfn-s3tables-tablebucket-replicationrule-destinations
	//
	Destinations interface{} `field:"optional" json:"destinations" yaml:"destinations"`
}

