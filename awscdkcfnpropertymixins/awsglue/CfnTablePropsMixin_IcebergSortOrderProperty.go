package awsglue


// The sort order for an Iceberg table.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import "github.com/aws/aws-cdk-go/awscdkcfnpropertymixins"
//
//   icebergSortOrderProperty := &IcebergSortOrderProperty{
//   	Fields: &[]interface{}{
//   		&IcebergSortFieldProperty{
//   			Direction: jsii.String("direction"),
//   			NullOrder: jsii.String("nullOrder"),
//   			SourceId: jsii.Number(123),
//   			Transform: jsii.String("transform"),
//   		},
//   	},
//   	OrderId: jsii.Number(123),
//   }
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-glue-table-icebergsortorder.html
//
type CfnTablePropsMixin_IcebergSortOrderProperty struct {
	// The sort fields.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-glue-table-icebergsortorder.html#cfn-glue-table-icebergsortorder-fields
	//
	Fields interface{} `field:"optional" json:"fields" yaml:"fields"`
	// The order ID.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-glue-table-icebergsortorder.html#cfn-glue-table-icebergsortorder-orderid
	//
	OrderId *float64 `field:"optional" json:"orderId" yaml:"orderId"`
}

