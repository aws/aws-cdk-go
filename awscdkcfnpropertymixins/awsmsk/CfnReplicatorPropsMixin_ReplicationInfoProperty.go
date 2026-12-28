package awsmsk


// Specifies configuration for replication between a source and target Kafka cluster.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { aws_msk as msk } from '@aws-cdk/cfn-property-mixins';
//   const replicationInfoProperty: msk.CfnReplicatorPropsMixin.ReplicationInfoProperty = {
//     consumerGroupReplication: {
//       consumerGroupOffsetSyncMode: 'consumerGroupOffsetSyncMode',
//       consumerGroupsToExclude: ['consumerGroupsToExclude'],
//       consumerGroupsToReplicate: ['consumerGroupsToReplicate'],
//       detectAndCopyNewConsumerGroups: false,
//       synchroniseConsumerGroupOffsets: false,
//     },
//     sourceKafkaClusterArn: 'sourceKafkaClusterArn',
//     sourceKafkaClusterId: 'sourceKafkaClusterId',
//     targetCompressionType: 'targetCompressionType',
//     targetKafkaClusterArn: 'targetKafkaClusterArn',
//     targetKafkaClusterId: 'targetKafkaClusterId',
//     topicReplication: {
//       copyAccessControlListsForTopics: false,
//       copyTopicConfigurations: false,
//       detectAndCopyNewTopics: false,
//       startingPosition: {
//         type: 'type',
//       },
//       topicNameConfiguration: {
//         type: 'type',
//       },
//       topicsToExclude: ['topicsToExclude'],
//       topicsToReplicate: ['topicsToReplicate'],
//     },
//   };
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-msk-replicator-replicationinfo.html
//
type CfnReplicatorPropsMixin_ReplicationInfoProperty struct {
	// Configuration relating to consumer group replication.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-msk-replicator-replicationinfo.html#cfn-msk-replicator-replicationinfo-consumergroupreplication
	//
	ConsumerGroupReplication interface{} `field:"optional" json:"consumerGroupReplication" yaml:"consumerGroupReplication"`
	// The ARN of the source Kafka cluster.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-msk-replicator-replicationinfo.html#cfn-msk-replicator-replicationinfo-sourcekafkaclusterarn
	//
	SourceKafkaClusterArn *string `field:"optional" json:"sourceKafkaClusterArn" yaml:"sourceKafkaClusterArn"`
	// The ID of the source Kafka cluster.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-msk-replicator-replicationinfo.html#cfn-msk-replicator-replicationinfo-sourcekafkaclusterid
	//
	SourceKafkaClusterId *string `field:"optional" json:"sourceKafkaClusterId" yaml:"sourceKafkaClusterId"`
	// The compression type to use when producing records to target cluster.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-msk-replicator-replicationinfo.html#cfn-msk-replicator-replicationinfo-targetcompressiontype
	//
	TargetCompressionType *string `field:"optional" json:"targetCompressionType" yaml:"targetCompressionType"`
	// The ARN of the target Kafka cluster.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-msk-replicator-replicationinfo.html#cfn-msk-replicator-replicationinfo-targetkafkaclusterarn
	//
	TargetKafkaClusterArn *string `field:"optional" json:"targetKafkaClusterArn" yaml:"targetKafkaClusterArn"`
	// The ID of the target Kafka cluster.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-msk-replicator-replicationinfo.html#cfn-msk-replicator-replicationinfo-targetkafkaclusterid
	//
	TargetKafkaClusterId *string `field:"optional" json:"targetKafkaClusterId" yaml:"targetKafkaClusterId"`
	// Configuration relating to topic replication.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-msk-replicator-replicationinfo.html#cfn-msk-replicator-replicationinfo-topicreplication
	//
	TopicReplication interface{} `field:"optional" json:"topicReplication" yaml:"topicReplication"`
}

