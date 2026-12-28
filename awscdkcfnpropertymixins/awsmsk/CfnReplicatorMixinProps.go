package awsmsk

import (
	"github.com/aws/aws-cdk-go/awscdk/v2"
)

// Properties for CfnReplicatorPropsMixin.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { aws_msk as msk } from '@aws-cdk/cfn-property-mixins';
//   const cfnReplicatorMixinProps: msk.CfnReplicatorMixinProps = {
//     description: 'description',
//     kafkaClusters: [{
//       amazonMskCluster: {
//         mskClusterArn: 'mskClusterArn',
//       },
//       apacheKafkaCluster: {
//         apacheKafkaClusterId: 'apacheKafkaClusterId',
//         bootstrapBrokerString: 'bootstrapBrokerString',
//       },
//       clientAuthentication: {
//         mtls: {
//           secretArn: 'secretArn',
//         },
//         saslOAuthBearer: {
//           clientCredentials: {
//             tokenRequestSecretArn: 'tokenRequestSecretArn',
//           },
//           clientCredentialsAssertion: {
//             audience: 'audience',
//             signingAlgorithm: 'signingAlgorithm',
//             tokenRequestSecretArn: 'tokenRequestSecretArn',
//           },
//           iamJwtBearer: {
//             audience: 'audience',
//             signingAlgorithm: 'signingAlgorithm',
//             tokenRequestSecretArn: 'tokenRequestSecretArn',
//           },
//           scope: 'scope',
//           tokenEndpointAuthenticationMethod: 'tokenEndpointAuthenticationMethod',
//           tokenEndpointTlsCertificateArn: 'tokenEndpointTlsCertificateArn',
//           tokenEndpointUrl: 'tokenEndpointUrl',
//         },
//         saslScram: {
//           mechanism: 'mechanism',
//           secretArn: 'secretArn',
//         },
//       },
//       encryptionInTransit: {
//         encryptionType: 'encryptionType',
//         rootCaCertificate: 'rootCaCertificate',
//       },
//       vpcConfig: {
//         securityGroupIds: ['securityGroupIds'],
//         subnetIds: ['subnetIds'],
//       },
//     }],
//     logDelivery: {
//       replicatorLogDelivery: {
//         cloudWatchLogs: {
//           enabled: false,
//           logGroup: 'logGroup',
//         },
//         firehose: {
//           deliveryStream: 'deliveryStream',
//           enabled: false,
//         },
//         s3: {
//           bucket: 'bucket',
//           enabled: false,
//           prefix: 'prefix',
//         },
//       },
//     },
//     replicationInfoList: [{
//       consumerGroupReplication: {
//         consumerGroupOffsetSyncMode: 'consumerGroupOffsetSyncMode',
//         consumerGroupsToExclude: ['consumerGroupsToExclude'],
//         consumerGroupsToReplicate: ['consumerGroupsToReplicate'],
//         detectAndCopyNewConsumerGroups: false,
//         synchroniseConsumerGroupOffsets: false,
//       },
//       sourceKafkaClusterArn: 'sourceKafkaClusterArn',
//       sourceKafkaClusterId: 'sourceKafkaClusterId',
//       targetCompressionType: 'targetCompressionType',
//       targetKafkaClusterArn: 'targetKafkaClusterArn',
//       targetKafkaClusterId: 'targetKafkaClusterId',
//       topicReplication: {
//         copyAccessControlListsForTopics: false,
//         copyTopicConfigurations: false,
//         detectAndCopyNewTopics: false,
//         startingPosition: {
//           type: 'type',
//         },
//         topicNameConfiguration: {
//           type: 'type',
//         },
//         topicsToExclude: ['topicsToExclude'],
//         topicsToReplicate: ['topicsToReplicate'],
//       },
//     }],
//     replicatorName: 'replicatorName',
//     serviceExecutionRoleArn: 'serviceExecutionRoleArn',
//     tags: [{
//       key: 'key',
//       value: 'value',
//     }],
//   };
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-msk-replicator.html
//
type CfnReplicatorMixinProps struct {
	// A summary description of the replicator.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-msk-replicator.html#cfn-msk-replicator-description
	//
	Description *string `field:"optional" json:"description" yaml:"description"`
	// Kafka Clusters to use in setting up sources / targets for replication.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-msk-replicator.html#cfn-msk-replicator-kafkaclusters
	//
	KafkaClusters interface{} `field:"optional" json:"kafkaClusters" yaml:"kafkaClusters"`
	// Configuration for log delivery for the replicator.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-msk-replicator.html#cfn-msk-replicator-logdelivery
	//
	LogDelivery interface{} `field:"optional" json:"logDelivery" yaml:"logDelivery"`
	// A list of replication configurations, where each configuration targets a given source cluster to target cluster replication flow.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-msk-replicator.html#cfn-msk-replicator-replicationinfolist
	//
	ReplicationInfoList interface{} `field:"optional" json:"replicationInfoList" yaml:"replicationInfoList"`
	// The name of the replicator.
	//
	// Alpha-numeric characters with '-' are allowed.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-msk-replicator.html#cfn-msk-replicator-replicatorname
	//
	ReplicatorName *string `field:"optional" json:"replicatorName" yaml:"replicatorName"`
	// The ARN of the IAM role used by the replicator to access resources in the customer's account (e.g source and target clusters).
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-msk-replicator.html#cfn-msk-replicator-serviceexecutionrolearn
	//
	ServiceExecutionRoleArn *string `field:"optional" json:"serviceExecutionRoleArn" yaml:"serviceExecutionRoleArn"`
	// List of tags to attach to created Replicator.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-msk-replicator.html#cfn-msk-replicator-tags
	//
	Tags *[]*awscdk.CfnTag `field:"optional" json:"tags" yaml:"tags"`
}

