package previewawslogsmixins


// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { mixins as logs_mixins } from '@aws-cdk/mixins-preview/aws-logs';
//   const cfnLogGroupInsightsQueryLogsFirehoseProps: logs_mixins.CfnLogGroupInsightsQueryLogsFirehoseProps = {
//     outputFormat: logs_mixins.CfnLogGroupInsightsQueryLogsOutputFormat.Firehose.PLAIN,
//     recordFields: [logs_mixins.CfnLogGroupInsightsQueryLogsRecordFields.TIMESTAMP],
//   };
//
// Experimental.
type CfnLogGroupInsightsQueryLogsFirehoseProps struct {
	// Format for log output, options are plain,json,raw.
	// Experimental.
	OutputFormat CfnLogGroupInsightsQueryLogsOutputFormat_Firehose `field:"optional" json:"outputFormat" yaml:"outputFormat"`
	// Record fields that can be provided to a log delivery.
	// Experimental.
	RecordFields *[]CfnLogGroupInsightsQueryLogsRecordFields `field:"optional" json:"recordFields" yaml:"recordFields"`
}

