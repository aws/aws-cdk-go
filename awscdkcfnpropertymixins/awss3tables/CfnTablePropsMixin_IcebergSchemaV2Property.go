package awss3tables


// Contains details about the schema version 2 (V2) for an Iceberg table that supports Apache Iceberg Nested Types (struct, list, map).
//
// Primitive types are also supported.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { aws_s3tables as s3tables } from '@aws-cdk/cfn-property-mixins';
//
//   declare const type: any;
//   const icebergSchemaV2Property: s3tables.CfnTablePropsMixin.IcebergSchemaV2Property = {
//     identifierFieldIds: [123],
//     schemaId: 123,
//     schemaV2FieldList: [{
//       doc: 'doc',
//       id: 123,
//       name: 'name',
//       required: false,
//       type: type,
//     }],
//     schemaV2FieldType: 'schemaV2FieldType',
//   };
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-s3tables-table-icebergschemav2.html
//
type CfnTablePropsMixin_IcebergSchemaV2Property struct {
	// A list of field IDs that are used as the identifier fields for the table.
	//
	// Identifier fields uniquely identify a row in the table.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-s3tables-table-icebergschemav2.html#cfn-s3tables-table-icebergschemav2-identifierfieldids
	//
	IdentifierFieldIds interface{} `field:"optional" json:"identifierFieldIds" yaml:"identifierFieldIds"`
	// An optional unique identifier for the schema.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-s3tables-table-icebergschemav2.html#cfn-s3tables-table-icebergschemav2-schemaid
	//
	SchemaId *float64 `field:"optional" json:"schemaId" yaml:"schemaId"`
	// List of schema fields that support nested types.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-s3tables-table-icebergschemav2.html#cfn-s3tables-table-icebergschemav2-schemav2fieldlist
	//
	SchemaV2FieldList interface{} `field:"optional" json:"schemaV2FieldList" yaml:"schemaV2FieldList"`
	// The type of the top-level schema, which is always 'struct'.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-s3tables-table-icebergschemav2.html#cfn-s3tables-table-icebergschemav2-schemav2fieldtype
	//
	SchemaV2FieldType *string `field:"optional" json:"schemaV2FieldType" yaml:"schemaV2FieldType"`
}

