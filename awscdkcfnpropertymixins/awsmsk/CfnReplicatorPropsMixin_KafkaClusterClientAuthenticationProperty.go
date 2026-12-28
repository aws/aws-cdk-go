package awsmsk


// Details of the client authentication used by the Apache Kafka cluster.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { aws_msk as msk } from '@aws-cdk/cfn-property-mixins';
//   const kafkaClusterClientAuthenticationProperty: msk.CfnReplicatorPropsMixin.KafkaClusterClientAuthenticationProperty = {
//     mtls: {
//       secretArn: 'secretArn',
//     },
//     saslOAuthBearer: {
//       clientCredentials: {
//         tokenRequestSecretArn: 'tokenRequestSecretArn',
//       },
//       clientCredentialsAssertion: {
//         audience: 'audience',
//         signingAlgorithm: 'signingAlgorithm',
//         tokenRequestSecretArn: 'tokenRequestSecretArn',
//       },
//       iamJwtBearer: {
//         audience: 'audience',
//         signingAlgorithm: 'signingAlgorithm',
//         tokenRequestSecretArn: 'tokenRequestSecretArn',
//       },
//       scope: 'scope',
//       tokenEndpointAuthenticationMethod: 'tokenEndpointAuthenticationMethod',
//       tokenEndpointTlsCertificateArn: 'tokenEndpointTlsCertificateArn',
//       tokenEndpointUrl: 'tokenEndpointUrl',
//     },
//     saslScram: {
//       mechanism: 'mechanism',
//       secretArn: 'secretArn',
//     },
//   };
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-msk-replicator-kafkaclusterclientauthentication.html
//
type CfnReplicatorPropsMixin_KafkaClusterClientAuthenticationProperty struct {
	// Details for mTLS client authentication.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-msk-replicator-kafkaclusterclientauthentication.html#cfn-msk-replicator-kafkaclusterclientauthentication-mtls
	//
	Mtls interface{} `field:"optional" json:"mtls" yaml:"mtls"`
	// Details for client authentication using SASL/OAUTHBEARER.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-msk-replicator-kafkaclusterclientauthentication.html#cfn-msk-replicator-kafkaclusterclientauthentication-sasloauthbearer
	//
	SaslOAuthBearer interface{} `field:"optional" json:"saslOAuthBearer" yaml:"saslOAuthBearer"`
	// Details for SASL/SCRAM client authentication.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-msk-replicator-kafkaclusterclientauthentication.html#cfn-msk-replicator-kafkaclusterclientauthentication-saslscram
	//
	SaslScram interface{} `field:"optional" json:"saslScram" yaml:"saslScram"`
}

