package awsrds


// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import "github.com/aws/aws-cdk-go/awscdkcfnpropertymixins"
//
//   integrationStatisticsProperty := &IntegrationStatisticsProperty{
//   	ReplicationLagMilliseconds: jsii.Number(123),
//   	TablesDropped: jsii.Number(123),
//   	TablesErrored: jsii.Number(123),
//   	TablesReplicating: jsii.Number(123),
//   }
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-rds-integration-integrationstatistics.html
//
type CfnIntegrationPropsMixin_IntegrationStatisticsProperty struct {
	// The replication lag of the integration, in milliseconds.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-rds-integration-integrationstatistics.html#cfn-rds-integration-integrationstatistics-replicationlagmilliseconds
	//
	ReplicationLagMilliseconds *float64 `field:"optional" json:"replicationLagMilliseconds" yaml:"replicationLagMilliseconds"`
	// The number of tables that have been dropped from replication.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-rds-integration-integrationstatistics.html#cfn-rds-integration-integrationstatistics-tablesdropped
	//
	TablesDropped *float64 `field:"optional" json:"tablesDropped" yaml:"tablesDropped"`
	// The number of tables that are in an error state.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-rds-integration-integrationstatistics.html#cfn-rds-integration-integrationstatistics-tableserrored
	//
	TablesErrored *float64 `field:"optional" json:"tablesErrored" yaml:"tablesErrored"`
	// The number of tables that are replicating.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-rds-integration-integrationstatistics.html#cfn-rds-integration-integrationstatistics-tablesreplicating
	//
	TablesReplicating *float64 `field:"optional" json:"tablesReplicating" yaml:"tablesReplicating"`
}

