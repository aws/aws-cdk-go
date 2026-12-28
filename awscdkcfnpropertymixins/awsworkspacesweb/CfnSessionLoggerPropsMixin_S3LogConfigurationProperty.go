package awsworkspacesweb


// The S3 log configuration.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { aws_workspacesweb as workspacesweb } from '@aws-cdk/cfn-property-mixins';
//   const s3LogConfigurationProperty: workspacesweb.CfnSessionLoggerPropsMixin.S3LogConfigurationProperty = {
//     bucket: 'bucket',
//     bucketOwner: 'bucketOwner',
//     folderStructure: 'folderStructure',
//     keyPrefix: 'keyPrefix',
//     logFileFormat: 'logFileFormat',
//   };
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-workspacesweb-sessionlogger-s3logconfiguration.html
//
type CfnSessionLoggerPropsMixin_S3LogConfigurationProperty struct {
	// The S3 bucket name where logs are delivered.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-workspacesweb-sessionlogger-s3logconfiguration.html#cfn-workspacesweb-sessionlogger-s3logconfiguration-bucket
	//
	Bucket *string `field:"optional" json:"bucket" yaml:"bucket"`
	// The expected bucket owner of the target S3 bucket.
	//
	// The caller must have permissions to write to the target bucket.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-workspacesweb-sessionlogger-s3logconfiguration.html#cfn-workspacesweb-sessionlogger-s3logconfiguration-bucketowner
	//
	BucketOwner *string `field:"optional" json:"bucketOwner" yaml:"bucketOwner"`
	// The folder structure that defines the organizational structure for log files in S3.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-workspacesweb-sessionlogger-s3logconfiguration.html#cfn-workspacesweb-sessionlogger-s3logconfiguration-folderstructure
	//
	FolderStructure *string `field:"optional" json:"folderStructure" yaml:"folderStructure"`
	// The S3 path prefix that determines where log files are stored.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-workspacesweb-sessionlogger-s3logconfiguration.html#cfn-workspacesweb-sessionlogger-s3logconfiguration-keyprefix
	//
	KeyPrefix *string `field:"optional" json:"keyPrefix" yaml:"keyPrefix"`
	// The format of the LogFile that is written to S3.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-workspacesweb-sessionlogger-s3logconfiguration.html#cfn-workspacesweb-sessionlogger-s3logconfiguration-logfileformat
	//
	LogFileFormat *string `field:"optional" json:"logFileFormat" yaml:"logFileFormat"`
}

