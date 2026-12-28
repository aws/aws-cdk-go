package previewawsbedrockagentcoremixins


// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { mixins as bedrockagentcore_mixins } from '@aws-cdk/mixins-preview/aws-bedrockagentcore';
//   const cfnRuntimeApplicationLogsLogGroupProps: bedrockagentcore_mixins.CfnRuntimeApplicationLogsLogGroupProps = {
//     outputFormat: bedrockagentcore_mixins.CfnRuntimeApplicationLogsOutputFormat.LogGroup.PLAIN,
//     recordFields: [bedrockagentcore_mixins.CfnRuntimeApplicationLogsRecordFields.TIMESTAMP],
//   };
//
// Experimental.
type CfnRuntimeApplicationLogsLogGroupProps struct {
	// Format for log output, options are plain,json.
	// Experimental.
	OutputFormat CfnRuntimeApplicationLogsOutputFormat_LogGroup `field:"optional" json:"outputFormat" yaml:"outputFormat"`
	// Record fields that can be provided to a log delivery.
	// Experimental.
	RecordFields *[]CfnRuntimeApplicationLogsRecordFields `field:"optional" json:"recordFields" yaml:"recordFields"`
}

