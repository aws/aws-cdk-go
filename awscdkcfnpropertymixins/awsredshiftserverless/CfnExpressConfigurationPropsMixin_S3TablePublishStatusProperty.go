package awsredshiftserverless


// The current state of S3 Tables log publishing.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { aws_redshiftserverless as redshiftserverless } from '@aws-cdk/cfn-property-mixins';
//   const s3TablePublishStatusProperty: redshiftserverless.CfnExpressConfigurationPropsMixin.S3TablePublishStatusProperty = {
//     enabledAll: false,
//     lastIngestionTimes: {
//       lastIngestionTimesKey: 'lastIngestionTimes',
//     },
//     s3TableNamespace: 's3TableNamespace',
//     s3Tables: ['s3Tables'],
//   };
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-redshiftserverless-expressconfiguration-s3tablepublishstatus.html
//
type CfnExpressConfigurationPropsMixin_S3TablePublishStatusProperty struct {
	// True when enrolled in every current and future system table rather than an explicit list.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-redshiftserverless-expressconfiguration-s3tablepublishstatus.html#cfn-redshiftserverless-expressconfiguration-s3tablepublishstatus-enabledall
	//
	EnabledAll interface{} `field:"optional" json:"enabledAll" yaml:"enabledAll"`
	// Map of system table name to the last ingestion time (ISO-8601).
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-redshiftserverless-expressconfiguration-s3tablepublishstatus.html#cfn-redshiftserverless-expressconfiguration-s3tablepublishstatus-lastingestiontimes
	//
	LastIngestionTimes interface{} `field:"optional" json:"lastIngestionTimes" yaml:"lastIngestionTimes"`
	// The identifier of the namespace in the S3 table bucket that holds the published tables.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-redshiftserverless-expressconfiguration-s3tablepublishstatus.html#cfn-redshiftserverless-expressconfiguration-s3tablepublishstatus-s3tablenamespace
	//
	S3TableNamespace *string `field:"optional" json:"s3TableNamespace" yaml:"s3TableNamespace"`
	// The system tables currently being published.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-redshiftserverless-expressconfiguration-s3tablepublishstatus.html#cfn-redshiftserverless-expressconfiguration-s3tablepublishstatus-s3tables
	//
	S3Tables *[]*string `field:"optional" json:"s3Tables" yaml:"s3Tables"`
}

