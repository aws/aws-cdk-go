package awss3tables


// Contains details about a schema field for an Iceberg table that supports nested types (struct, list, map).
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { aws_s3tables as s3tables } from '@aws-cdk/cfn-property-mixins';
//
//   declare const type: any;
//   const schemaV2FieldProperty: s3tables.CfnTablePropsMixin.SchemaV2FieldProperty = {
//     doc: 'doc',
//     id: 123,
//     name: 'name',
//     required: false,
//     type: type,
//   };
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-s3tables-table-schemav2field.html
//
type CfnTablePropsMixin_SchemaV2FieldProperty struct {
	// Optional documentation for the field.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-s3tables-table-schemav2field.html#cfn-s3tables-table-schemav2field-doc
	//
	Doc *string `field:"optional" json:"doc" yaml:"doc"`
	// The unique identifier for the field.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-s3tables-table-schemav2field.html#cfn-s3tables-table-schemav2field-id
	//
	Id *float64 `field:"optional" json:"id" yaml:"id"`
	// The name of the field.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-s3tables-table-schemav2field.html#cfn-s3tables-table-schemav2field-name
	//
	Name *string `field:"optional" json:"name" yaml:"name"`
	// A Boolean value that specifies whether values are required for each row in this field.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-s3tables-table-schemav2field.html#cfn-s3tables-table-schemav2field-required
	//
	Required interface{} `field:"optional" json:"required" yaml:"required"`
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-s3tables-table-schemav2field.html#cfn-s3tables-table-schemav2field-type
	//
	Type interface{} `field:"optional" json:"type" yaml:"type"`
}

