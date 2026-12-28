package awss3tables


// Specifies a set of table buckets and regions that scope the Storage Lens configuration.
//
// Include and Exclude cannot both be set.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { aws_s3tables as s3tables } from '@aws-cdk/cfn-property-mixins';
//   const storageLensScopeProperty: s3tables.CfnStorageLensPropsMixin.StorageLensScopeProperty = {
//     regions: ['regions'],
//     tableBuckets: ['tableBuckets'],
//   };
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-s3tables-storagelens-storagelensscope.html
//
type CfnStorageLensPropsMixin_StorageLensScopeProperty struct {
	// The list of AWS Regions.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-s3tables-storagelens-storagelensscope.html#cfn-s3tables-storagelens-storagelensscope-regions
	//
	Regions *[]*string `field:"optional" json:"regions" yaml:"regions"`
	// The list of table bucket ARNs.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-s3tables-storagelens-storagelensscope.html#cfn-s3tables-storagelens-storagelensscope-tablebuckets
	//
	TableBuckets *[]*string `field:"optional" json:"tableBuckets" yaml:"tableBuckets"`
}

