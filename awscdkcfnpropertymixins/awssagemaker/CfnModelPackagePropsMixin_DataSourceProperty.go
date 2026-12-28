package awssagemaker


// Describes the location of the channel data.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { aws_sagemaker as sagemaker } from '@aws-cdk/cfn-property-mixins';
//   const dataSourceProperty: sagemaker.CfnModelPackagePropsMixin.DataSourceProperty = {
//     s3DataSource: {
//       s3DataType: 's3DataType',
//       s3Uri: 's3Uri',
//     },
//   };
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-sagemaker-modelpackage-datasource.html
//
type CfnModelPackagePropsMixin_DataSourceProperty struct {
	// The S3 location of the data source that is associated with a channel.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-sagemaker-modelpackage-datasource.html#cfn-sagemaker-modelpackage-datasource-s3datasource
	//
	S3DataSource interface{} `field:"optional" json:"s3DataSource" yaml:"s3DataSource"`
}

