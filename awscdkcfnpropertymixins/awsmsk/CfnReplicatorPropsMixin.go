package awsmsk

import (
	_init_ "github.com/aws/aws-cdk-go/awscdkcfnpropertymixins/v2/jsii"
	_jsii_ "github.com/aws/jsii-runtime-go/runtime"

	"github.com/aws/aws-cdk-go/awscdk/v2"
	"github.com/aws/aws-cdk-go/awscdkcfnpropertymixins/v2"
	"github.com/aws/aws-cdk-go/awscdkcfnpropertymixins/v2/awsmsk/internal"
	"github.com/aws/constructs-go/constructs/v10"
)

// Creates the replicator.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import "github.com/aws/aws-cdk-go/awscdkcfnpropertymixins"
//   import cdk "github.com/aws/aws-cdk-go/awscdk"
//
//   var mergeStrategy IMergeStrategy
//
//   cfnReplicatorPropsMixin := awscdkcfnpropertymixins.Aws_msk.NewCfnReplicatorPropsMixin(&CfnReplicatorMixinProps{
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
//   }, &CfnPropertyMixinOptions{
//   	Strategy: mergeStrategy,
//   })
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-msk-replicator.html
//
type CfnReplicatorPropsMixin interface {
	awscdk.Mixin
	constructs.IMixin
	Props() *CfnReplicatorMixinProps
	Strategy() awscdk.IMergeStrategy
	// Apply the mixin properties to the construct.
	ApplyTo(construct constructs.IConstruct)
	// Check if this mixin supports the given construct.
	Supports(construct constructs.IConstruct) *bool
}

// The jsii proxy struct for CfnReplicatorPropsMixin
type jsiiProxy_CfnReplicatorPropsMixin struct {
	internal.Type__awscdkMixin
	internal.Type__constructsIMixin
}

func (j *jsiiProxy_CfnReplicatorPropsMixin) Props() *CfnReplicatorMixinProps {
	var returns *CfnReplicatorMixinProps
	_jsii_.Get(
		j,
		"props",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_CfnReplicatorPropsMixin) Strategy() awscdk.IMergeStrategy {
	var returns awscdk.IMergeStrategy
	_jsii_.Get(
		j,
		"strategy",
		&returns,
	)
	return returns
}


// Create a mixin to apply properties to `AWS::MSK::Replicator`.
func NewCfnReplicatorPropsMixin(props *CfnReplicatorMixinProps, options *awscdkcfnpropertymixins.CfnPropertyMixinOptions) CfnReplicatorPropsMixin {
	_init_.Initialize()

	if err := validateNewCfnReplicatorPropsMixinParameters(props, options); err != nil {
		panic(err)
	}
	j := jsiiProxy_CfnReplicatorPropsMixin{}

	_jsii_.Create(
		"@aws-cdk/cfn-property-mixins.aws_msk.CfnReplicatorPropsMixin",
		[]interface{}{props, options},
		&j,
	)

	return &j
}

// Create a mixin to apply properties to `AWS::MSK::Replicator`.
func NewCfnReplicatorPropsMixin_Override(c CfnReplicatorPropsMixin, props *CfnReplicatorMixinProps, options *awscdkcfnpropertymixins.CfnPropertyMixinOptions) {
	_init_.Initialize()

	_jsii_.Create(
		"@aws-cdk/cfn-property-mixins.aws_msk.CfnReplicatorPropsMixin",
		[]interface{}{props, options},
		c,
	)
}

// Checks if `x` is a Mixin.
//
// Returns: true if `x` is an object created from a class which extends `Mixin`.
func CfnReplicatorPropsMixin_IsMixin(x interface{}) *bool {
	_init_.Initialize()

	if err := validateCfnReplicatorPropsMixin_IsMixinParameters(x); err != nil {
		panic(err)
	}
	var returns *bool

	_jsii_.StaticInvoke(
		"@aws-cdk/cfn-property-mixins.aws_msk.CfnReplicatorPropsMixin",
		"isMixin",
		[]interface{}{x},
		&returns,
	)

	return returns
}

func CfnReplicatorPropsMixin_CFN_PROPERTY_KEYS() *[]*string {
	_init_.Initialize()
	var returns *[]*string
	_jsii_.StaticGet(
		"@aws-cdk/cfn-property-mixins.aws_msk.CfnReplicatorPropsMixin",
		"CFN_PROPERTY_KEYS",
		&returns,
	)
	return returns
}

func (c *jsiiProxy_CfnReplicatorPropsMixin) ApplyTo(construct constructs.IConstruct) {
	if err := c.validateApplyToParameters(construct); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		c,
		"applyTo",
		[]interface{}{construct},
	)
}

func (c *jsiiProxy_CfnReplicatorPropsMixin) Supports(construct constructs.IConstruct) *bool {
	if err := c.validateSupportsParameters(construct); err != nil {
		panic(err)
	}
	var returns *bool

	_jsii_.Invoke(
		c,
		"supports",
		[]interface{}{construct},
		&returns,
	)

	return returns
}

