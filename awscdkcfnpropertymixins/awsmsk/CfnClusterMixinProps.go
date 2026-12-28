package awsmsk


// Properties for CfnClusterPropsMixin.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { aws_msk as msk } from '@aws-cdk/cfn-property-mixins';
//   const cfnClusterMixinProps: msk.CfnClusterMixinProps = {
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
//   };
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-msk-cluster.html
//
type CfnClusterMixinProps struct {
	// Information about the broker nodes in the cluster.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-msk-cluster.html#cfn-msk-cluster-brokernodegroupinfo
	//
	BrokerNodeGroupInfo interface{} `field:"optional" json:"brokerNodeGroupInfo" yaml:"brokerNodeGroupInfo"`
	// Includes all client authentication related information.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-msk-cluster.html#cfn-msk-cluster-clientauthentication
	//
	ClientAuthentication interface{} `field:"optional" json:"clientAuthentication" yaml:"clientAuthentication"`
	// The name of the cluster.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-msk-cluster.html#cfn-msk-cluster-clustername
	//
	ClusterName *string `field:"optional" json:"clusterName" yaml:"clusterName"`
	// Represents the configuration that you want MSK to use for the cluster.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-msk-cluster.html#cfn-msk-cluster-configurationinfo
	//
	ConfigurationInfo interface{} `field:"optional" json:"configurationInfo" yaml:"configurationInfo"`
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-msk-cluster.html#cfn-msk-cluster-currentversion
	//
	CurrentVersion *string `field:"optional" json:"currentVersion" yaml:"currentVersion"`
	// Includes all encryption-related information.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-msk-cluster.html#cfn-msk-cluster-encryptioninfo
	//
	EncryptionInfo interface{} `field:"optional" json:"encryptionInfo" yaml:"encryptionInfo"`
	// Specifies the level of monitoring for the MSK cluster.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-msk-cluster.html#cfn-msk-cluster-enhancedmonitoring
	//
	EnhancedMonitoring *string `field:"optional" json:"enhancedMonitoring" yaml:"enhancedMonitoring"`
	// The version of Apache Kafka.
	//
	// You can use Amazon MSK to create clusters that use [supported Apache Kafka versions](https://docs.aws.amazon.com/msk/latest/developerguide/supported-kafka-versions.html) .
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-msk-cluster.html#cfn-msk-cluster-kafkaversion
	//
	KafkaVersion *string `field:"optional" json:"kafkaVersion" yaml:"kafkaVersion"`
	// Logging info details for the cluster.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-msk-cluster.html#cfn-msk-cluster-logginginfo
	//
	LoggingInfo interface{} `field:"optional" json:"loggingInfo" yaml:"loggingInfo"`
	// The number of broker nodes in the cluster.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-msk-cluster.html#cfn-msk-cluster-numberofbrokernodes
	//
	NumberOfBrokerNodes *float64 `field:"optional" json:"numberOfBrokerNodes" yaml:"numberOfBrokerNodes"`
	// The settings for open monitoring.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-msk-cluster.html#cfn-msk-cluster-openmonitoring
	//
	OpenMonitoring interface{} `field:"optional" json:"openMonitoring" yaml:"openMonitoring"`
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-msk-cluster.html#cfn-msk-cluster-rebalancing
	//
	Rebalancing interface{} `field:"optional" json:"rebalancing" yaml:"rebalancing"`
	// This controls storage mode for supported storage tiers.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-msk-cluster.html#cfn-msk-cluster-storagemode
	//
	StorageMode *string `field:"optional" json:"storageMode" yaml:"storageMode"`
	// An arbitrary set of tags (key-value pairs) for the cluster.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-msk-cluster.html#cfn-msk-cluster-tags
	//
	Tags *map[string]*string `field:"optional" json:"tags" yaml:"tags"`
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-msk-cluster.html#cfn-msk-cluster-zookeeperaccess
	//
	ZookeeperAccess interface{} `field:"optional" json:"zookeeperAccess" yaml:"zookeeperAccess"`
}

