package awss3tables


// Contains details about the compaction settings for an Iceberg table.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { aws_s3tables as s3tables } from '@aws-cdk/cfn-property-mixins';
//   const compactionProperty: s3tables.CfnTablePropsMixin.CompactionProperty = {
//     status: 'status',
//     targetFileSizeMb: 123,
//   };
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-s3tables-table-compaction.html
//
type CfnTablePropsMixin_CompactionProperty struct {
	// The status of the maintenance configuration.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-s3tables-table-compaction.html#cfn-s3tables-table-compaction-status
	//
	Status *string `field:"optional" json:"status" yaml:"status"`
	// The target file size for the table in MB.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-s3tables-table-compaction.html#cfn-s3tables-table-compaction-targetfilesizemb
	//
	TargetFileSizeMb *float64 `field:"optional" json:"targetFileSizeMb" yaml:"targetFileSizeMb"`
}

