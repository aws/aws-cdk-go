package previewawsbedrockagentcoremixins


// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { mixins as bedrockagentcore_mixins } from '@aws-cdk/mixins-preview/aws-bedrockagentcore';
//   const cfnRuntimeUsageLogsFirehoseProps: bedrockagentcore_mixins.CfnRuntimeUsageLogsFirehoseProps = {
//     outputFormat: bedrockagentcore_mixins.CfnRuntimeUsageLogsOutputFormat.Firehose.PLAIN,
//     recordFields: [bedrockagentcore_mixins.CfnRuntimeUsageLogsRecordFields.TIMESTAMP],
//   };
//
// Experimental.
type CfnRuntimeUsageLogsFirehoseProps struct {
	// Format for log output, options are plain,json,raw.
	// Experimental.
	OutputFormat CfnRuntimeUsageLogsOutputFormat_Firehose `field:"optional" json:"outputFormat" yaml:"outputFormat"`
	// Record fields that can be provided to a log delivery.
	// Experimental.
	RecordFields *[]CfnRuntimeUsageLogsRecordFields `field:"optional" json:"recordFields" yaml:"recordFields"`
}

