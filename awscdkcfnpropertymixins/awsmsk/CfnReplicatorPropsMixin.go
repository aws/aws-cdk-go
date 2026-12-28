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
//   import { aws_msk as msk } from '@aws-cdk/cfn-property-mixins';
//   import * as cdk from 'aws-cdk-lib';
//
//   declare const mergeStrategy: cdk.IMergeStrategy;
//   const cfnReplicatorPropsMixin = new msk.CfnReplicatorPropsMixin({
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
//   }, /* all optional props */ {
//     strategy: mergeStrategy,
//   });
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

