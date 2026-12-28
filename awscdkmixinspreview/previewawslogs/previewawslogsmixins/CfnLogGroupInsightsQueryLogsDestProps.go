package previewawslogsmixins


// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { mixins as logs_mixins } from '@aws-cdk/mixins-preview/aws-logs';
//   const cfnLogGroupInsightsQueryLogsDestProps: logs_mixins.CfnLogGroupInsightsQueryLogsDestProps = {
//     recordFields: [logs_mixins.CfnLogGroupInsightsQueryLogsRecordFields.TIMESTAMP],
//   };
//
// Experimental.
type CfnLogGroupInsightsQueryLogsDestProps struct {
	// Record fields that can be provided to a log delivery.
	// Experimental.
	RecordFields *[]CfnLogGroupInsightsQueryLogsRecordFields `field:"optional" json:"recordFields" yaml:"recordFields"`
}

