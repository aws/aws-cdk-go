package previewawslogsmixins


// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { mixins as logs_mixins } from '@aws-cdk/mixins-preview/aws-logs';
//   const cfnLogGroupInsightsQueryLogsLogGroupProps: logs_mixins.CfnLogGroupInsightsQueryLogsLogGroupProps = {
//     outputFormat: logs_mixins.CfnLogGroupInsightsQueryLogsOutputFormat.LogGroup.PLAIN,
//     recordFields: [logs_mixins.CfnLogGroupInsightsQueryLogsRecordFields.TIMESTAMP],
//   };
//
// Experimental.
type CfnLogGroupInsightsQueryLogsLogGroupProps struct {
	// Format for log output, options are plain,json.
	// Experimental.
	OutputFormat CfnLogGroupInsightsQueryLogsOutputFormat_LogGroup `field:"optional" json:"outputFormat" yaml:"outputFormat"`
	// Record fields that can be provided to a log delivery.
	// Experimental.
	RecordFields *[]CfnLogGroupInsightsQueryLogsRecordFields `field:"optional" json:"recordFields" yaml:"recordFields"`
}

