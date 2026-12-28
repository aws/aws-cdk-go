package previewawss3mixins


// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { mixins as s3_mixins } from '@aws-cdk/mixins-preview/aws-s3';
//   const cfnBucketS3ServerAccessLogsLogGroupProps: s3_mixins.CfnBucketS3ServerAccessLogsLogGroupProps = {
//     outputFormat: s3_mixins.CfnBucketS3ServerAccessLogsOutputFormat.LogGroup.JSON,
//     recordFields: [s3_mixins.CfnBucketS3ServerAccessLogsRecordFields.SCHEMA_VERSION_ID],
//   };
//
// Experimental.
type CfnBucketS3ServerAccessLogsLogGroupProps struct {
	// Format for log output, options are json.
	// Experimental.
	OutputFormat CfnBucketS3ServerAccessLogsOutputFormat_LogGroup `field:"optional" json:"outputFormat" yaml:"outputFormat"`
	// Record fields that can be provided to a log delivery.
	// Experimental.
	RecordFields *[]CfnBucketS3ServerAccessLogsRecordFields `field:"optional" json:"recordFields" yaml:"recordFields"`
}

