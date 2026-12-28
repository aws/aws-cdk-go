package previewawsqbusinessmixins


// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { mixins as qbusiness_mixins } from '@aws-cdk/mixins-preview/aws-qbusiness';
//   const cfnApplicationSyncJobLogsLogGroupProps: qbusiness_mixins.CfnApplicationSyncJobLogsLogGroupProps = {
//     outputFormat: qbusiness_mixins.CfnApplicationSyncJobLogsOutputFormat.LogGroup.PLAIN,
//     recordFields: [qbusiness_mixins.CfnApplicationSyncJobLogsRecordFields.TIMESTAMP],
//   };
//
// Experimental.
type CfnApplicationSyncJobLogsLogGroupProps struct {
	// Format for log output, options are plain,json.
	// Experimental.
	OutputFormat CfnApplicationSyncJobLogsOutputFormat_LogGroup `field:"optional" json:"outputFormat" yaml:"outputFormat"`
	// Record fields that can be provided to a log delivery.
	// Experimental.
	RecordFields *[]CfnApplicationSyncJobLogsRecordFields `field:"optional" json:"recordFields" yaml:"recordFields"`
}

