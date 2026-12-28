package awstimestream


// Configuration required for error reporting.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { aws_timestream as timestream } from '@aws-cdk/cfn-property-mixins';
//   const errorReportConfigurationProperty: timestream.CfnScheduledQueryPropsMixin.ErrorReportConfigurationProperty = {
//     s3Configuration: {
//       bucketName: 'bucketName',
//       encryptionOption: 'encryptionOption',
//       objectKeyPrefix: 'objectKeyPrefix',
//     },
//   };
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-timestream-scheduledquery-errorreportconfiguration.html
//
type CfnScheduledQueryPropsMixin_ErrorReportConfigurationProperty struct {
	// The S3 configuration for the error reports.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-timestream-scheduledquery-errorreportconfiguration.html#cfn-timestream-scheduledquery-errorreportconfiguration-s3configuration
	//
	S3Configuration interface{} `field:"optional" json:"s3Configuration" yaml:"s3Configuration"`
}

