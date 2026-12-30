package awsmsk

import (
	"github.com/aws/aws-cdk-go/awscdk/v2"
)

// Properties for CfnReplicatorPropsMixin.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import "github.com/aws/aws-cdk-go/awscdkcfnpropertymixins"
//
//   cfnReplicatorMixinProps := &CfnReplicatorMixinProps{
//   	Description: jsii.String("description"),
//   	KafkaClusters: &[]interface{}{
//   		&KafkaClusterProperty{
//   			AmazonMskCluster: &AmazonMskClusterProperty{
//   				MskClusterArn: jsii.String("mskClusterArn"),
//   			},
//   			ApacheKafkaCluster: &ApacheKafkaClusterProperty{
//   				ApacheKafkaClusterId: jsii.String("apacheKafkaClusterId"),
//   				BootstrapBrokerString: jsii.String("bootstrapBrokerString"),
//   			},
//   			ClientAuthentication: &KafkaClusterClientAuthenticationProperty{
//   				Mtls: &KafkaClusterMtlsAuthenticationProperty{
//   					SecretArn: jsii.String("secretArn"),
//   				},
//   				SaslOAuthBearer: &KafkaClusterSaslOAuthBearerAuthenticationProperty{
//   					ClientCredentials: &KafkaClusterOAuthClientCredentialsProperty{
//   						TokenRequestSecretArn: jsii.String("tokenRequestSecretArn"),
//   					},
//   					ClientCredentialsAssertion: &KafkaClusterOAuthClientCredentialsAssertionProperty{
//   						Audience: jsii.String("audience"),
//   						SigningAlgorithm: jsii.String("signingAlgorithm"),
//   						TokenRequestSecretArn: jsii.String("tokenRequestSecretArn"),
//   					},
//   					IamJwtBearer: &KafkaClusterOAuthIamJwtBearerProperty{
//   						Audience: jsii.String("audience"),
//   						SigningAlgorithm: jsii.String("signingAlgorithm"),
//   						TokenRequestSecretArn: jsii.String("tokenRequestSecretArn"),
//   					},
//   					Scope: jsii.String("scope"),
//   					TokenEndpointAuthenticationMethod: jsii.String("tokenEndpointAuthenticationMethod"),
//   					TokenEndpointTlsCertificateArn: jsii.String("tokenEndpointTlsCertificateArn"),
//   					TokenEndpointUrl: jsii.String("tokenEndpointUrl"),
//   				},
//   				SaslScram: &KafkaClusterSaslScramAuthenticationProperty{
//   					Mechanism: jsii.String("mechanism"),
//   					SecretArn: jsii.String("secretArn"),
//   				},
//   			},
//   			EncryptionInTransit: &KafkaClusterEncryptionInTransitProperty{
//   				EncryptionType: jsii.String("encryptionType"),
//   				RootCaCertificate: jsii.String("rootCaCertificate"),
//   			},
//   			VpcConfig: &KafkaClusterClientVpcConfigProperty{
//   				SecurityGroupIds: &[]*string{
//   					jsii.String("securityGroupIds"),
//   				},
//   				SubnetIds: &[]*string{
//   					jsii.String("subnetIds"),
//   				},
//   			},
//   		},
//   	},
//   	LogDelivery: &LogDeliveryProperty{
//   		ReplicatorLogDelivery: &ReplicatorLogDeliveryProperty{
//   			CloudWatchLogs: &CloudWatchLogsProperty{
//   				Enabled: jsii.Boolean(false),
//   				LogGroup: jsii.String("logGroup"),
//   			},
//   			Firehose: &FirehoseProperty{
//   				DeliveryStream: jsii.String("deliveryStream"),
//   				Enabled: jsii.Boolean(false),
//   			},
//   			S3: &S3Property{
//   				Bucket: jsii.String("bucket"),
//   				Enabled: jsii.Boolean(false),
//   				Prefix: jsii.String("prefix"),
//   			},
//   		},
//   	},
//   	ReplicationInfoList: &[]interface{}{
//   		&ReplicationInfoProperty{
//   			ConsumerGroupReplication: &ConsumerGroupReplicationProperty{
//   				ConsumerGroupOffsetSyncMode: jsii.String("consumerGroupOffsetSyncMode"),
//   				ConsumerGroupsToExclude: &[]*string{
//   					jsii.String("consumerGroupsToExclude"),
//   				},
//   				ConsumerGroupsToReplicate: &[]*string{
//   					jsii.String("consumerGroupsToReplicate"),
//   				},
//   				DetectAndCopyNewConsumerGroups: jsii.Boolean(false),
//   				SynchroniseConsumerGroupOffsets: jsii.Boolean(false),
//   			},
//   			SourceKafkaClusterArn: jsii.String("sourceKafkaClusterArn"),
//   			SourceKafkaClusterId: jsii.String("sourceKafkaClusterId"),
//   			TargetCompressionType: jsii.String("targetCompressionType"),
//   			TargetKafkaClusterArn: jsii.String("targetKafkaClusterArn"),
//   			TargetKafkaClusterId: jsii.String("targetKafkaClusterId"),
//   			TopicReplication: &TopicReplicationProperty{
//   				CopyAccessControlListsForTopics: jsii.Boolean(false),
//   				CopyTopicConfigurations: jsii.Boolean(false),
//   				DetectAndCopyNewTopics: jsii.Boolean(false),
//   				StartingPosition: &ReplicationStartingPositionProperty{
//   					Type: jsii.String("type"),
//   				},
//   				TopicNameConfiguration: &ReplicationTopicNameConfigurationProperty{
//   					Type: jsii.String("type"),
//   				},
//   				TopicsToExclude: &[]*string{
//   					jsii.String("topicsToExclude"),
//   				},
//   				TopicsToReplicate: &[]*string{
//   					jsii.String("topicsToReplicate"),
//   				},
//   			},
//   		},
//   	},
//   	ReplicatorName: jsii.String("replicatorName"),
//   	ServiceExecutionRoleArn: jsii.String("serviceExecutionRoleArn"),
//   	Tags: &[]CfnTag{
//   		&CfnTag{
//   			Key: jsii.String("key"),
//   			Value: jsii.String("value"),
//   		},
//   	},
//   }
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

