package previewawsbedrockagentcoremixins


// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { mixins as bedrockagentcore_mixins } from '@aws-cdk/mixins-preview/aws-bedrockagentcore';
//   const cfnRuntimeUsageLogsLogGroupProps: bedrockagentcore_mixins.CfnRuntimeUsageLogsLogGroupProps = {
//     outputFormat: bedrockagentcore_mixins.CfnRuntimeUsageLogsOutputFormat.LogGroup.PLAIN,
//     recordFields: [bedrockagentcore_mixins.CfnRuntimeUsageLogsRecordFields.TIMESTAMP],
//   };
//
// Experimental.
type CfnRuntimeUsageLogsLogGroupProps struct {
	// Format for log output, options are plain,json.
	// Experimental.
	OutputFormat CfnRuntimeUsageLogsOutputFormat_LogGroup `field:"optional" json:"outputFormat" yaml:"outputFormat"`
	// Record fields that can be provided to a log delivery.
	// Experimental.
	RecordFields *[]CfnRuntimeUsageLogsRecordFields `field:"optional" json:"recordFields" yaml:"recordFields"`
}

