package awss3tables


// Contains details about the schema for an Iceberg table.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { aws_s3tables as s3tables } from '@aws-cdk/cfn-property-mixins';
//   const icebergSchemaProperty: s3tables.CfnTablePropsMixin.IcebergSchemaProperty = {
//     schemaFieldList: [{
//       id: 123,
//       name: 'name',
//       required: false,
//       type: 'type',
//     }],
//   };
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-s3tables-table-icebergschema.html
//
type CfnTablePropsMixin_IcebergSchemaProperty struct {
	// The schema fields for the table.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-s3tables-table-icebergschema.html#cfn-s3tables-table-icebergschema-schemafieldlist
	//
	SchemaFieldList interface{} `field:"optional" json:"schemaFieldList" yaml:"schemaFieldList"`
}

