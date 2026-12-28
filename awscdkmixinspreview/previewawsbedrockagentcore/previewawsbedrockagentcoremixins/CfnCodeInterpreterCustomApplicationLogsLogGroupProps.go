package previewawsbedrockagentcoremixins


// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { mixins as bedrockagentcore_mixins } from '@aws-cdk/mixins-preview/aws-bedrockagentcore';
//   const cfnCodeInterpreterCustomApplicationLogsLogGroupProps: bedrockagentcore_mixins.CfnCodeInterpreterCustomApplicationLogsLogGroupProps = {
//     outputFormat: bedrockagentcore_mixins.CfnCodeInterpreterCustomApplicationLogsOutputFormat.LogGroup.PLAIN,
//     recordFields: [bedrockagentcore_mixins.CfnCodeInterpreterCustomApplicationLogsRecordFields.TIMESTAMP],
//   };
//
// Experimental.
type CfnCodeInterpreterCustomApplicationLogsLogGroupProps struct {
	// Format for log output, options are plain,json.
	// Experimental.
	OutputFormat CfnCodeInterpreterCustomApplicationLogsOutputFormat_LogGroup `field:"optional" json:"outputFormat" yaml:"outputFormat"`
	// Record fields that can be provided to a log delivery.
	// Experimental.
	RecordFields *[]CfnCodeInterpreterCustomApplicationLogsRecordFields `field:"optional" json:"recordFields" yaml:"recordFields"`
}

