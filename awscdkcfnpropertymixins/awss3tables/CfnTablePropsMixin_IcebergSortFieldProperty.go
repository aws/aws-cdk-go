package awss3tables


// A sort field specification for an Iceberg table.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { aws_s3tables as s3tables } from '@aws-cdk/cfn-property-mixins';
//   const icebergSortFieldProperty: s3tables.CfnTablePropsMixin.IcebergSortFieldProperty = {
//     direction: 'direction',
//     nullOrder: 'nullOrder',
//     sourceId: 123,
//     transform: 'transform',
//   };
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-s3tables-table-icebergsortfield.html
//
type CfnTablePropsMixin_IcebergSortFieldProperty struct {
	// Sort direction (asc or desc).
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-s3tables-table-icebergsortfield.html#cfn-s3tables-table-icebergsortfield-direction
	//
	Direction *string `field:"optional" json:"direction" yaml:"direction"`
	// Null value ordering (nulls-first or nulls-last).
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-s3tables-table-icebergsortfield.html#cfn-s3tables-table-icebergsortfield-nullorder
	//
	NullOrder *string `field:"optional" json:"nullOrder" yaml:"nullOrder"`
	// The source column ID to sort on.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-s3tables-table-icebergsortfield.html#cfn-s3tables-table-icebergsortfield-sourceid
	//
	SourceId *float64 `field:"optional" json:"sourceId" yaml:"sourceId"`
	// The sort transform function.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-s3tables-table-icebergsortfield.html#cfn-s3tables-table-icebergsortfield-transform
	//
	Transform *string `field:"optional" json:"transform" yaml:"transform"`
}

