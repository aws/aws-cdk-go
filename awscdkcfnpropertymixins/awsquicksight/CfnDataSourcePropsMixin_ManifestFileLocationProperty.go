package awsquicksight


// Amazon S3 manifest file location.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { aws_quicksight as quicksight } from '@aws-cdk/cfn-property-mixins';
//   const manifestFileLocationProperty: quicksight.CfnDataSourcePropsMixin.ManifestFileLocationProperty = {
//     bucket: 'bucket',
//     key: 'key',
//   };
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-datasource-manifestfilelocation.html
//
type CfnDataSourcePropsMixin_ManifestFileLocationProperty struct {
	// Amazon S3 bucket.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-datasource-manifestfilelocation.html#cfn-quicksight-datasource-manifestfilelocation-bucket
	//
	Bucket *string `field:"optional" json:"bucket" yaml:"bucket"`
	// Amazon S3 key that identifies an object.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-datasource-manifestfilelocation.html#cfn-quicksight-datasource-manifestfilelocation-key
	//
	Key *string `field:"optional" json:"key" yaml:"key"`
}

