package awsglue


// Specifies the Iceberg table configuration.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import "github.com/aws/aws-cdk-go/awscdkcfnpropertymixins"
//
//   icebergTableInputProperty := &IcebergTableInputProperty{
//   	Location: jsii.String("location"),
//   	PartitionSpec: &IcebergPartitionSpecProperty{
//   		Fields: &[]interface{}{
//   			&IcebergPartitionFieldProperty{
//   				FieldId: jsii.Number(123),
//   				Name: jsii.String("name"),
//   				SourceId: jsii.Number(123),
//   				Transform: jsii.String("transform"),
//   			},
//   		},
//   		SpecId: jsii.Number(123),
//   	},
//   	Properties: map[string]*string{
//   		"propertiesKey": jsii.String("properties"),
//   	},
//   	Schema: &IcebergSchemaProperty{
//   		Fields: &[]interface{}{
//   			&IcebergStructFieldProperty{
//   				Doc: jsii.String("doc"),
//   				Id: jsii.Number(123),
//   				Name: jsii.String("name"),
//   				Required: jsii.Boolean(false),
//   				Type: jsii.String("type"),
//   			},
//   		},
//   		IdentifierFieldIds: &[]interface{}{
//   			jsii.Number(123),
//   		},
//   		SchemaId: jsii.Number(123),
//   		Type: jsii.String("type"),
//   	},
//   	WriteOrder: &IcebergSortOrderProperty{
//   		Fields: &[]interface{}{
//   			&IcebergSortFieldProperty{
//   				Direction: jsii.String("direction"),
//   				NullOrder: jsii.String("nullOrder"),
//   				SourceId: jsii.Number(123),
//   				Transform: jsii.String("transform"),
//   			},
//   		},
//   		OrderId: jsii.Number(123),
//   	},
//   }
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-glue-table-icebergtableinput.html
//
type CfnTablePropsMixin_IcebergTableInputProperty struct {
	// The location of the Iceberg table.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-glue-table-icebergtableinput.html#cfn-glue-table-icebergtableinput-location
	//
	Location *string `field:"optional" json:"location" yaml:"location"`
	// The partition spec for an Iceberg table.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-glue-table-icebergtableinput.html#cfn-glue-table-icebergtableinput-partitionspec
	//
	PartitionSpec interface{} `field:"optional" json:"partitionSpec" yaml:"partitionSpec"`
	// The properties for the Iceberg table.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-glue-table-icebergtableinput.html#cfn-glue-table-icebergtableinput-properties
	//
	Properties interface{} `field:"optional" json:"properties" yaml:"properties"`
	// The schema for an Iceberg table.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-glue-table-icebergtableinput.html#cfn-glue-table-icebergtableinput-schema
	//
	Schema interface{} `field:"optional" json:"schema" yaml:"schema"`
	// The sort order for an Iceberg table.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-glue-table-icebergtableinput.html#cfn-glue-table-icebergtableinput-writeorder
	//
	WriteOrder interface{} `field:"optional" json:"writeOrder" yaml:"writeOrder"`
}

