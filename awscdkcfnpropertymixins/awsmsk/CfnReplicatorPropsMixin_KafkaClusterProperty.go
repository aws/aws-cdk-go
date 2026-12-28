package awsmsk


// Information about Kafka Cluster to be used as source / target for replication.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { aws_msk as msk } from '@aws-cdk/cfn-property-mixins';
//   const kafkaClusterProperty: msk.CfnReplicatorPropsMixin.KafkaClusterProperty = {
//     amazonMskCluster: {
//       mskClusterArn: 'mskClusterArn',
//     },
//     apacheKafkaCluster: {
//       apacheKafkaClusterId: 'apacheKafkaClusterId',
//       bootstrapBrokerString: 'bootstrapBrokerString',
//     },
//     clientAuthentication: {
//       mtls: {
//         secretArn: 'secretArn',
//       },
//       saslOAuthBearer: {
//         clientCredentials: {
//           tokenRequestSecretArn: 'tokenRequestSecretArn',
//         },
//         clientCredentialsAssertion: {
//           audience: 'audience',
//           signingAlgorithm: 'signingAlgorithm',
//           tokenRequestSecretArn: 'tokenRequestSecretArn',
//         },
//         iamJwtBearer: {
//           audience: 'audience',
//           signingAlgorithm: 'signingAlgorithm',
//           tokenRequestSecretArn: 'tokenRequestSecretArn',
//         },
//         scope: 'scope',
//         tokenEndpointAuthenticationMethod: 'tokenEndpointAuthenticationMethod',
//         tokenEndpointTlsCertificateArn: 'tokenEndpointTlsCertificateArn',
//         tokenEndpointUrl: 'tokenEndpointUrl',
//       },
//       saslScram: {
//         mechanism: 'mechanism',
//         secretArn: 'secretArn',
//       },
//     },
//     encryptionInTransit: {
//       encryptionType: 'encryptionType',
//       rootCaCertificate: 'rootCaCertificate',
//     },
//     vpcConfig: {
//       securityGroupIds: ['securityGroupIds'],
//       subnetIds: ['subnetIds'],
//     },
//   };
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-msk-replicator-kafkacluster.html
//
type CfnReplicatorPropsMixin_KafkaClusterProperty struct {
	// Details of an Amazon MSK Cluster.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-msk-replicator-kafkacluster.html#cfn-msk-replicator-kafkacluster-amazonmskcluster
	//
	AmazonMskCluster interface{} `field:"optional" json:"amazonMskCluster" yaml:"amazonMskCluster"`
	// Details of an Apache Kafka cluster.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-msk-replicator-kafkacluster.html#cfn-msk-replicator-kafkacluster-apachekafkacluster
	//
	ApacheKafkaCluster interface{} `field:"optional" json:"apacheKafkaCluster" yaml:"apacheKafkaCluster"`
	// Details of the client authentication used by the Apache Kafka cluster.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-msk-replicator-kafkacluster.html#cfn-msk-replicator-kafkacluster-clientauthentication
	//
	ClientAuthentication interface{} `field:"optional" json:"clientAuthentication" yaml:"clientAuthentication"`
	// Details of encryption in transit to the Apache Kafka cluster.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-msk-replicator-kafkacluster.html#cfn-msk-replicator-kafkacluster-encryptionintransit
	//
	EncryptionInTransit interface{} `field:"optional" json:"encryptionInTransit" yaml:"encryptionInTransit"`
	// Details of an Amazon VPC which has network connectivity to the Apache Kafka cluster.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-msk-replicator-kafkacluster.html#cfn-msk-replicator-kafkacluster-vpcconfig
	//
	VpcConfig interface{} `field:"optional" json:"vpcConfig" yaml:"vpcConfig"`
}

