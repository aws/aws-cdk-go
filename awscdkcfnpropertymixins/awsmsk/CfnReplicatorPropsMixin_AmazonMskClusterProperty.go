package awsmsk


// Details of an Amazon MSK Cluster.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { aws_msk as msk } from '@aws-cdk/cfn-property-mixins';
//   const amazonMskClusterProperty: msk.CfnReplicatorPropsMixin.AmazonMskClusterProperty = {
//     mskClusterArn: 'mskClusterArn',
//   };
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-msk-replicator-amazonmskcluster.html
//
type CfnReplicatorPropsMixin_AmazonMskClusterProperty struct {
	// The Amazon Resource Name (ARN) of an Amazon MSK cluster.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-msk-replicator-amazonmskcluster.html#cfn-msk-replicator-amazonmskcluster-mskclusterarn
	//
	MskClusterArn *string `field:"optional" json:"mskClusterArn" yaml:"mskClusterArn"`
}

