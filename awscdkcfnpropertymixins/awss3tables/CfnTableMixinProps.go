package awss3tables

import (
	"github.com/aws/aws-cdk-go/awscdk/v2"
)

// Properties for CfnTablePropsMixin.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { aws_s3tables as s3tables } from '@aws-cdk/cfn-property-mixins';
//
//   declare const type: any;
//   const cfnTableMixinProps: s3tables.CfnTableMixinProps = {
//     compaction: {
//       status: 'status',
//       targetFileSizeMb: 123,
//     },
//     icebergMetadata: {
//       icebergPartitionSpec: {
//         fields: [{
//           fieldId: 123,
//           name: 'name',
//           sourceId: 123,
//           transform: 'transform',
//         }],
//         specId: 123,
//       },
//       icebergSchema: {
//         schemaFieldList: [{
//           id: 123,
//           name: 'name',
//           required: false,
//           type: 'type',
//         }],
//       },
//       icebergSchemaV2: {
//         identifierFieldIds: [123],
//         schemaId: 123,
//         schemaV2FieldList: [{
//           doc: 'doc',
//           id: 123,
//           name: 'name',
//           required: false,
//           type: type,
//         }],
//         schemaV2FieldType: 'schemaV2FieldType',
//       },
//       icebergSortOrder: {
//         fields: [{
//           direction: 'direction',
//           nullOrder: 'nullOrder',
//           sourceId: 123,
//           transform: 'transform',
//         }],
//         orderId: 123,
//       },
//       tableProperties: {
//         tablePropertiesKey: 'tableProperties',
//       },
//     },
//     namespace: 'namespace',
//     openTableFormat: 'openTableFormat',
//     snapshotManagement: {
//       maxSnapshotAgeHours: 123,
//       minSnapshotsToKeep: 123,
//       status: 'status',
//     },
//     storageClassConfiguration: {
//       storageClass: 'storageClass',
//     },
//     tableBucketArn: 'tableBucketArn',
//     tableName: 'tableName',
//     tags: [{
//       key: 'key',
//       value: 'value',
//     }],
//     withoutMetadata: 'withoutMetadata',
//   };
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-s3tables-table.html
//
type CfnTableMixinProps struct {
	// Contains details about the compaction settings for an Iceberg table.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-s3tables-table.html#cfn-s3tables-table-compaction
	//
	Compaction interface{} `field:"optional" json:"compaction" yaml:"compaction"`
	// Contains details about the metadata for an Iceberg table.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-s3tables-table.html#cfn-s3tables-table-icebergmetadata
	//
	IcebergMetadata interface{} `field:"optional" json:"icebergMetadata" yaml:"icebergMetadata"`
	// The name of the namespace.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-s3tables-table.html#cfn-s3tables-table-namespace
	//
	Namespace *string `field:"optional" json:"namespace" yaml:"namespace"`
	// The format of the table.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-s3tables-table.html#cfn-s3tables-table-opentableformat
	//
	OpenTableFormat *string `field:"optional" json:"openTableFormat" yaml:"openTableFormat"`
	// Contains details about the Iceberg snapshot management settings for the table.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-s3tables-table.html#cfn-s3tables-table-snapshotmanagement
	//
	SnapshotManagement interface{} `field:"optional" json:"snapshotManagement" yaml:"snapshotManagement"`
	// The configuration details for the storage class of tables or table buckets.
	//
	// This allows you to optimize storage costs by selecting the appropriate storage class based on your access patterns and performance requirements.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-s3tables-table.html#cfn-s3tables-table-storageclassconfiguration
	//
	StorageClassConfiguration interface{} `field:"optional" json:"storageClassConfiguration" yaml:"storageClassConfiguration"`
	// The Amazon Resource Name (ARN) of the table bucket to create the table in.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-s3tables-table.html#cfn-s3tables-table-tablebucketarn
	//
	TableBucketArn *string `field:"optional" json:"tableBucketArn" yaml:"tableBucketArn"`
	// The name for the table.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-s3tables-table.html#cfn-s3tables-table-tablename
	//
	TableName *string `field:"optional" json:"tableName" yaml:"tableName"`
	// User tags (key-value pairs) to associate with the table.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-s3tables-table.html#cfn-s3tables-table-tags
	//
	Tags *[]*awscdk.CfnTag `field:"optional" json:"tags" yaml:"tags"`
	// Indicates that you don't want to specify a schema for the table.
	//
	// This property is mutually exclusive to `IcebergMetadata` , and its only possible value is `Yes` .
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-s3tables-table.html#cfn-s3tables-table-withoutmetadata
	//
	WithoutMetadata *string `field:"optional" json:"withoutMetadata" yaml:"withoutMetadata"`
}

