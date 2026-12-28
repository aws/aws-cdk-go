package awss3tables


// Sort order specification for an Iceberg table.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { aws_s3tables as s3tables } from '@aws-cdk/cfn-property-mixins';
//   const icebergSortOrderProperty: s3tables.CfnTablePropsMixin.IcebergSortOrderProperty = {
//     fields: [{
//       direction: 'direction',
//       nullOrder: 'nullOrder',
//       sourceId: 123,
//       transform: 'transform',
//     }],
//     orderId: 123,
//   };
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-s3tables-table-icebergsortorder.html
//
type CfnTablePropsMixin_IcebergSortOrderProperty struct {
	// List of sort fields for an Iceberg table.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-s3tables-table-icebergsortorder.html#cfn-s3tables-table-icebergsortorder-fields
	//
	Fields interface{} `field:"optional" json:"fields" yaml:"fields"`
	// The sort order ID (defaults to 1 if not specified, 0 is reserved for unsorted).
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-s3tables-table-icebergsortorder.html#cfn-s3tables-table-icebergsortorder-orderid
	//
	OrderId *float64 `field:"optional" json:"orderId" yaml:"orderId"`
}

