package previewawsbedrockagentcoremixins


// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { mixins as bedrockagentcore_mixins } from '@aws-cdk/mixins-preview/aws-bedrockagentcore';
//   const cfnBrowserCustomUsageLogsFirehoseProps: bedrockagentcore_mixins.CfnBrowserCustomUsageLogsFirehoseProps = {
//     outputFormat: bedrockagentcore_mixins.CfnBrowserCustomUsageLogsOutputFormat.Firehose.PLAIN,
//     recordFields: [bedrockagentcore_mixins.CfnBrowserCustomUsageLogsRecordFields.TIMESTAMP],
//   };
//
// Experimental.
type CfnBrowserCustomUsageLogsFirehoseProps struct {
	// Format for log output, options are plain,json,raw.
	// Experimental.
	OutputFormat CfnBrowserCustomUsageLogsOutputFormat_Firehose `field:"optional" json:"outputFormat" yaml:"outputFormat"`
	// Record fields that can be provided to a log delivery.
	// Experimental.
	RecordFields *[]CfnBrowserCustomUsageLogsRecordFields `field:"optional" json:"recordFields" yaml:"recordFields"`
}

