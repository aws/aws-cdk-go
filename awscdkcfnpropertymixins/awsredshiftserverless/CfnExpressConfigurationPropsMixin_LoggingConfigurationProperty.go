package awsredshiftserverless


// The logging configuration for the express configuration, including Amazon S3 Tables system-table log publishing.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import "github.com/aws/aws-cdk-go/awscdkcfnpropertymixins"
//
//   loggingConfigurationProperty := &LoggingConfigurationProperty{
//   	LogDestinationType: jsii.String("logDestinationType"),
//   	LogExports: &[]*string{
//   		jsii.String("logExports"),
//   	},
//   	S3TableAction: jsii.String("s3TableAction"),
//   	S3TableGranularity: jsii.String("s3TableGranularity"),
//   	S3TableKmsKeyId: jsii.String("s3TableKmsKeyId"),
//   	S3TableNames: &[]*string{
//   		jsii.String("s3TableNames"),
//   	},
//   	S3TablePublishStatus: &S3TablePublishStatusProperty{
//   		EnabledAll: jsii.Boolean(false),
//   		LastIngestionTimes: map[string]*string{
//   			"lastIngestionTimesKey": jsii.String("lastIngestionTimes"),
//   		},
//   		S3TableNamespace: jsii.String("s3TableNamespace"),
//   		S3Tables: &[]*string{
//   			jsii.String("s3Tables"),
//   		},
//   	},
//   }
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-redshiftserverless-expressconfiguration-loggingconfiguration.html
//
type CfnExpressConfigurationPropsMixin_LoggingConfigurationProperty struct {
	// The destination type for log publishing.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-redshiftserverless-expressconfiguration-loggingconfiguration.html#cfn-redshiftserverless-expressconfiguration-loggingconfiguration-logdestinationtype
	//
	LogDestinationType *string `field:"optional" json:"logDestinationType" yaml:"logDestinationType"`
	// The types of logs exported to Amazon CloudWatch for the workgroup.
	//
	// An empty list means no logs are exported.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-redshiftserverless-expressconfiguration-loggingconfiguration.html#cfn-redshiftserverless-expressconfiguration-loggingconfiguration-logexports
	//
	LogExports *[]*string `field:"optional" json:"logExports" yaml:"logExports"`
	// Whether to enable or disable S3 Tables log publishing.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-redshiftserverless-expressconfiguration-loggingconfiguration.html#cfn-redshiftserverless-expressconfiguration-loggingconfiguration-s3tableaction
	//
	S3TableAction *string `field:"optional" json:"s3TableAction" yaml:"s3TableAction"`
	// The scope for S3 Tables publishing.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-redshiftserverless-expressconfiguration-loggingconfiguration.html#cfn-redshiftserverless-expressconfiguration-loggingconfiguration-s3tablegranularity
	//
	S3TableGranularity *string `field:"optional" json:"s3TableGranularity" yaml:"s3TableGranularity"`
	// The KMS key used to encrypt the published S3 Tables.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-redshiftserverless-expressconfiguration-loggingconfiguration.html#cfn-redshiftserverless-expressconfiguration-loggingconfiguration-s3tablekmskeyid
	//
	S3TableKmsKeyId *string `field:"optional" json:"s3TableKmsKeyId" yaml:"s3TableKmsKeyId"`
	// The system tables (or "all") to publish to S3 Tables.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-redshiftserverless-expressconfiguration-loggingconfiguration.html#cfn-redshiftserverless-expressconfiguration-loggingconfiguration-s3tablenames
	//
	S3TableNames *[]*string `field:"optional" json:"s3TableNames" yaml:"s3TableNames"`
	// The current state of S3 Tables log publishing.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-redshiftserverless-expressconfiguration-loggingconfiguration.html#cfn-redshiftserverless-expressconfiguration-loggingconfiguration-s3tablepublishstatus
	//
	S3TablePublishStatus interface{} `field:"optional" json:"s3TablePublishStatus" yaml:"s3TablePublishStatus"`
}

