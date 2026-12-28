package awsecr


// The delete replication configuration for a replication rule.
//
// When delete replication is enabled, the service replicates image deletions and image tag removals in the source registry to the replication destinations.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import "github.com/aws/aws-cdk-go/awscdkcfnpropertymixins"
//
//   deleteReplicationProperty := &DeleteReplicationProperty{
//   	Enabled: jsii.Boolean(false),
//   }
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-ecr-replicationconfiguration-deletereplication.html
//
type CfnReplicationConfigurationPropsMixin_DeleteReplicationProperty struct {
	// Specifies whether delete replication is enabled.
	//
	// If set to ``true``, the service replicates image deletions and image tag removals from the source registry to each replication destination. If set to ``false``, the service does not replicate image deletions or image tag removals.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-ecr-replicationconfiguration-deletereplication.html#cfn-ecr-replicationconfiguration-deletereplication-enabled
	//
	Enabled interface{} `field:"optional" json:"enabled" yaml:"enabled"`
}

