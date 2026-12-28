package awss3tables


// Contains details about the metadata for an Iceberg table.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { aws_s3tables as s3tables } from '@aws-cdk/cfn-property-mixins';
//
//   declare const type: any;
//   const icebergMetadataProperty: s3tables.CfnTablePropsMixin.IcebergMetadataProperty = {
//     icebergPartitionSpec: {
//       fields: [{
//         fieldId: 123,
//         name: 'name',
//         sourceId: 123,
//         transform: 'transform',
//       }],
//       specId: 123,
//     },
//     icebergSchema: {
//       schemaFieldList: [{
//         id: 123,
//         name: 'name',
//         required: false,
//         type: 'type',
//       }],
//     },
//     icebergSchemaV2: {
//       identifierFieldIds: [123],
//       schemaId: 123,
//       schemaV2FieldList: [{
//         doc: 'doc',
//         id: 123,
//         name: 'name',
//         required: false,
//         type: type,
//       }],
//       schemaV2FieldType: 'schemaV2FieldType',
//     },
//     icebergSortOrder: {
//       fields: [{
//         direction: 'direction',
//         nullOrder: 'nullOrder',
//         sourceId: 123,
//         transform: 'transform',
//       }],
//       orderId: 123,
//     },
//     tableProperties: {
//       tablePropertiesKey: 'tableProperties',
//     },
//   };
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-s3tables-table-icebergmetadata.html
//
type CfnTablePropsMixin_IcebergMetadataProperty struct {
	// Partition specification for an Iceberg table.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-s3tables-table-icebergmetadata.html#cfn-s3tables-table-icebergmetadata-icebergpartitionspec
	//
	IcebergPartitionSpec interface{} `field:"optional" json:"icebergPartitionSpec" yaml:"icebergPartitionSpec"`
	// The schema for an Iceberg table.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-s3tables-table-icebergmetadata.html#cfn-s3tables-table-icebergmetadata-icebergschema
	//
	IcebergSchema interface{} `field:"optional" json:"icebergSchema" yaml:"icebergSchema"`
	// Contains details about the schema version 2 (V2) for an Iceberg table that supports Apache Iceberg Nested Types (struct, list, map).
	//
	// Primitive types are also supported.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-s3tables-table-icebergmetadata.html#cfn-s3tables-table-icebergmetadata-icebergschemav2
	//
	IcebergSchemaV2 interface{} `field:"optional" json:"icebergSchemaV2" yaml:"icebergSchemaV2"`
	// Sort order specification for an Iceberg table.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-s3tables-table-icebergmetadata.html#cfn-s3tables-table-icebergmetadata-icebergsortorder
	//
	IcebergSortOrder interface{} `field:"optional" json:"icebergSortOrder" yaml:"icebergSortOrder"`
	// Iceberg table properties (e.g., format-version, write.parquet.compression-codec).
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-s3tables-table-icebergmetadata.html#cfn-s3tables-table-icebergmetadata-tableproperties
	//
	TableProperties interface{} `field:"optional" json:"tableProperties" yaml:"tableProperties"`
}

