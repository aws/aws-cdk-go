package awstimestream


// Configuration for S3 bucket log delivery.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { aws_timestream as timestream } from '@aws-cdk/cfn-property-mixins';
//   const s3ConfigurationProperty: timestream.CfnInfluxDBBackupPropsMixin.S3ConfigurationProperty = {
//     bucketName: 'bucketName',
//     enabled: false,
//   };
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-timestream-influxdbbackup-s3configuration.html
//
type CfnInfluxDBBackupPropsMixin_S3ConfigurationProperty struct {
	// The name of the S3 bucket to deliver logs to.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-timestream-influxdbbackup-s3configuration.html#cfn-timestream-influxdbbackup-s3configuration-bucketname
	//
	BucketName *string `field:"optional" json:"bucketName" yaml:"bucketName"`
	// Indicates whether log delivery to the S3 bucket is enabled.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-timestream-influxdbbackup-s3configuration.html#cfn-timestream-influxdbbackup-s3configuration-enabled
	//
	Enabled interface{} `field:"optional" json:"enabled" yaml:"enabled"`
}

