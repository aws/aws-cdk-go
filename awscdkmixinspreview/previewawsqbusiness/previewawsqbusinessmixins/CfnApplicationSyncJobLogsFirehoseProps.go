package previewawsqbusinessmixins


// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { mixins as qbusiness_mixins } from '@aws-cdk/mixins-preview/aws-qbusiness';
//   const cfnApplicationSyncJobLogsFirehoseProps: qbusiness_mixins.CfnApplicationSyncJobLogsFirehoseProps = {
//     outputFormat: qbusiness_mixins.CfnApplicationSyncJobLogsOutputFormat.Firehose.PLAIN,
//     recordFields: [qbusiness_mixins.CfnApplicationSyncJobLogsRecordFields.TIMESTAMP],
//   };
//
// Experimental.
type CfnApplicationSyncJobLogsFirehoseProps struct {
	// Format for log output, options are plain,json,raw.
	// Experimental.
	OutputFormat CfnApplicationSyncJobLogsOutputFormat_Firehose `field:"optional" json:"outputFormat" yaml:"outputFormat"`
	// Record fields that can be provided to a log delivery.
	// Experimental.
	RecordFields *[]CfnApplicationSyncJobLogsRecordFields `field:"optional" json:"recordFields" yaml:"recordFields"`
}

