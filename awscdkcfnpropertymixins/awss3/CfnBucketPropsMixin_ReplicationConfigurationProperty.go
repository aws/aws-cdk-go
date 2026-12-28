package awss3


// A container for replication rules.
//
// You can add up to 1,000 rules. The maximum size of a replication configuration is 2 MB. The latest version of the replication configuration XML is V2. For more information about XML V2 replication configurations, see [Replication configuration](https://docs.aws.amazon.com/AmazonS3/latest/userguide/replication-add-config.html) in the *Amazon S3 User Guide* .
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { aws_s3 as s3 } from '@aws-cdk/cfn-property-mixins';
//   const replicationConfigurationProperty: s3.CfnBucketPropsMixin.ReplicationConfigurationProperty = {
//     role: 'role',
//     rules: [{
//       deleteMarkerReplication: {
//         status: 'status',
//       },
//       destination: {
//         accessControlTranslation: {
//           owner: 'owner',
//         },
//         account: 'account',
//         bucket: 'bucket',
//         encryptionConfiguration: {
//           replicaKmsKeyId: 'replicaKmsKeyId',
//         },
//         metrics: {
//           eventThreshold: {
//             minutes: 123,
//           },
//           status: 'status',
//         },
//         replicationTime: {
//           status: 'status',
//           time: {
//             minutes: 123,
//           },
//         },
//         storageClass: 'storageClass',
//       },
//       filter: {
//         and: {
//           prefix: 'prefix',
//           tagFilters: [{
//             key: 'key',
//             value: 'value',
//           }],
//         },
//         prefix: 'prefix',
//         tagFilter: {
//           key: 'key',
//           value: 'value',
//         },
//       },
//       id: 'id',
//       prefix: 'prefix',
//       priority: 123,
//       sourceSelectionCriteria: {
//         replicaModifications: {
//           status: 'status',
//         },
//         sseKmsEncryptedObjects: {
//           status: 'status',
//         },
//       },
//       status: 'status',
//     }],
//   };
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-s3-bucket-replicationconfiguration.html
//
type CfnBucketPropsMixin_ReplicationConfigurationProperty struct {
	// The Amazon Resource Name (ARN) of the AWS Identity and Access Management (IAM) role that Amazon S3 assumes when replicating objects.
	//
	// For more information, see [How to Set Up Replication](https://docs.aws.amazon.com/AmazonS3/latest/dev/replication-how-setup.html) in the *Amazon S3 User Guide* .
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-s3-bucket-replicationconfiguration.html#cfn-s3-bucket-replicationconfiguration-role
	//
	Role interface{} `field:"optional" json:"role" yaml:"role"`
	// A container for one or more replication rules.
	//
	// A replication configuration must have at least one rule and can contain a maximum of 1,000 rules.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-s3-bucket-replicationconfiguration.html#cfn-s3-bucket-replicationconfiguration-rules
	//
	Rules interface{} `field:"optional" json:"rules" yaml:"rules"`
}

