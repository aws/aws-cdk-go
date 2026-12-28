package previewawsbedrockagentcoremixins


// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { mixins as bedrockagentcore_mixins } from '@aws-cdk/mixins-preview/aws-bedrockagentcore';
//   const cfnMemoryApplicationLogsLogGroupProps: bedrockagentcore_mixins.CfnMemoryApplicationLogsLogGroupProps = {
//     outputFormat: bedrockagentcore_mixins.CfnMemoryApplicationLogsOutputFormat.LogGroup.PLAIN,
//     recordFields: [bedrockagentcore_mixins.CfnMemoryApplicationLogsRecordFields.TIMESTAMP],
//   };
//
// Experimental.
type CfnMemoryApplicationLogsLogGroupProps struct {
	// Format for log output, options are plain,json.
	// Experimental.
	OutputFormat CfnMemoryApplicationLogsOutputFormat_LogGroup `field:"optional" json:"outputFormat" yaml:"outputFormat"`
	// Record fields that can be provided to a log delivery.
	// Experimental.
	RecordFields *[]CfnMemoryApplicationLogsRecordFields `field:"optional" json:"recordFields" yaml:"recordFields"`
}

