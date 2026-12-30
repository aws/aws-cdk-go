package awss3tables


// Specifies a set of table buckets and regions that scope the Storage Lens configuration.
//
// Include and Exclude cannot both be set.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import "github.com/aws/aws-cdk-go/awscdkcfnpropertymixins"
//
//   storageLensScopeProperty := &StorageLensScopeProperty{
//   	Regions: &[]*string{
//   		jsii.String("regions"),
//   	},
//   	TableBuckets: &[]*string{
//   		jsii.String("tableBuckets"),
//   	},
//   }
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

