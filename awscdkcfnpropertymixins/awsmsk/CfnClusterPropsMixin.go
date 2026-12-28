package awsmsk

import (
	_init_ "github.com/aws/aws-cdk-go/awscdkcfnpropertymixins/v2/jsii"
	_jsii_ "github.com/aws/jsii-runtime-go/runtime"

	"github.com/aws/aws-cdk-go/awscdk/v2"
	"github.com/aws/aws-cdk-go/awscdkcfnpropertymixins/v2"
	"github.com/aws/aws-cdk-go/awscdkcfnpropertymixins/v2/awsmsk/internal"
	"github.com/aws/constructs-go/constructs/v10"
)

// Creates a new MSK cluster.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { aws_msk as msk } from '@aws-cdk/cfn-property-mixins';
//   import * as cdk from 'aws-cdk-lib';
//
//   declare const mergeStrategy: cdk.IMergeStrategy;
//   const cfnClusterPropsMixin = new msk.CfnClusterPropsMixin({
//     brokerNodeGroupInfo: {
//       brokerAzDistribution: 'brokerAzDistribution',
//       clientSubnets: ['clientSubnets'],
//       connectivityInfo: {
//         networkType: 'networkType',
//         publicAccess: {
//           type: 'type',
//         },
//         vpcConnectivity: {
//           clientAuthentication: {
//             sasl: {
//               iam: {
//                 enabled: false,
//               },
//               scram: {
//                 enabled: false,
//               },
//             },
//             tls: {
//               enabled: false,
//             },
//           },
//         },
//       },
//       instanceType: 'instanceType',
//       securityGroups: ['securityGroups'],
//       storageInfo: {
//         ebsStorageInfo: {
//           provisionedThroughput: {
//             enabled: false,
//             volumeThroughput: 123,
//           },
//           volumeSize: 123,
//         },
//       },
//       topicReassignment: 'topicReassignment',
//     },
//     clientAuthentication: {
//       sasl: {
//         iam: {
//           enabled: false,
//         },
//         scram: {
//           enabled: false,
//         },
//       },
//       tls: {
//         certificateAuthorityArnList: ['certificateAuthorityArnList'],
//         enabled: false,
//       },
//       unauthenticated: {
//         enabled: false,
//       },
//     },
//     clusterName: 'clusterName',
//     configurationInfo: {
//       arn: 'arn',
//       revision: 123,
//     },
//     currentVersion: 'currentVersion',
//     encryptionInfo: {
//       encryptionAtRest: {
//         dataVolumeKmsKeyId: 'dataVolumeKmsKeyId',
//       },
//       encryptionInTransit: {
//         clientBroker: 'clientBroker',
//         inCluster: false,
//       },
//     },
//     enhancedMonitoring: 'enhancedMonitoring',
//     kafkaVersion: 'kafkaVersion',
//     loggingInfo: {
//       authorizerLogs: {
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
//       brokerLogs: {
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
//     numberOfBrokerNodes: 123,
//     openMonitoring: {
//       prometheus: {
//         jmxExporter: {
//           enabledInBroker: false,
//         },
//         nodeExporter: {
//           enabledInBroker: false,
//         },
//       },
//     },
//     rebalancing: {
//       status: 'status',
//     },
//     storageMode: 'storageMode',
//     tags: {
//       tagsKey: 'tags',
//     },
//     zookeeperAccess: {
//       enabled: false,
//     },
//   }, /* all optional props */ {
//     strategy: mergeStrategy,
//   });
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-msk-cluster.html
//
type CfnClusterPropsMixin interface {
	awscdk.Mixin
	constructs.IMixin
	Props() *CfnClusterMixinProps
	Strategy() awscdk.IMergeStrategy
	// Apply the mixin properties to the construct.
	ApplyTo(construct constructs.IConstruct)
	// Check if this mixin supports the given construct.
	Supports(construct constructs.IConstruct) *bool
}

// The jsii proxy struct for CfnClusterPropsMixin
type jsiiProxy_CfnClusterPropsMixin struct {
	internal.Type__awscdkMixin
	internal.Type__constructsIMixin
}

func (j *jsiiProxy_CfnClusterPropsMixin) Props() *CfnClusterMixinProps {
	var returns *CfnClusterMixinProps
	_jsii_.Get(
		j,
		"props",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_CfnClusterPropsMixin) Strategy() awscdk.IMergeStrategy {
	var returns awscdk.IMergeStrategy
	_jsii_.Get(
		j,
		"strategy",
		&returns,
	)
	return returns
}


// Create a mixin to apply properties to `AWS::MSK::Cluster`.
func NewCfnClusterPropsMixin(props *CfnClusterMixinProps, options *awscdkcfnpropertymixins.CfnPropertyMixinOptions) CfnClusterPropsMixin {
	_init_.Initialize()

	if err := validateNewCfnClusterPropsMixinParameters(props, options); err != nil {
		panic(err)
	}
	j := jsiiProxy_CfnClusterPropsMixin{}

	_jsii_.Create(
		"@aws-cdk/cfn-property-mixins.aws_msk.CfnClusterPropsMixin",
		[]interface{}{props, options},
		&j,
	)

	return &j
}

// Create a mixin to apply properties to `AWS::MSK::Cluster`.
func NewCfnClusterPropsMixin_Override(c CfnClusterPropsMixin, props *CfnClusterMixinProps, options *awscdkcfnpropertymixins.CfnPropertyMixinOptions) {
	_init_.Initialize()

	_jsii_.Create(
		"@aws-cdk/cfn-property-mixins.aws_msk.CfnClusterPropsMixin",
		[]interface{}{props, options},
		c,
	)
}

// Checks if `x` is a Mixin.
//
// Returns: true if `x` is an object created from a class which extends `Mixin`.
func CfnClusterPropsMixin_IsMixin(x interface{}) *bool {
	_init_.Initialize()

	if err := validateCfnClusterPropsMixin_IsMixinParameters(x); err != nil {
		panic(err)
	}
	var returns *bool

	_jsii_.StaticInvoke(
		"@aws-cdk/cfn-property-mixins.aws_msk.CfnClusterPropsMixin",
		"isMixin",
		[]interface{}{x},
		&returns,
	)

	return returns
}

func CfnClusterPropsMixin_CFN_PROPERTY_KEYS() *[]*string {
	_init_.Initialize()
	var returns *[]*string
	_jsii_.StaticGet(
		"@aws-cdk/cfn-property-mixins.aws_msk.CfnClusterPropsMixin",
		"CFN_PROPERTY_KEYS",
		&returns,
	)
	return returns
}

func (c *jsiiProxy_CfnClusterPropsMixin) ApplyTo(construct constructs.IConstruct) {
	if err := c.validateApplyToParameters(construct); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		c,
		"applyTo",
		[]interface{}{construct},
	)
}

func (c *jsiiProxy_CfnClusterPropsMixin) Supports(construct constructs.IConstruct) *bool {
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

