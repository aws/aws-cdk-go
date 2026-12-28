package previewawsbedrockmixins


// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { mixins as bedrock_mixins } from '@aws-cdk/mixins-preview/aws-bedrock';
//   const cfnAgentAliasApplicationLogsLogGroupProps: bedrock_mixins.CfnAgentAliasApplicationLogsLogGroupProps = {
//     outputFormat: bedrock_mixins.CfnAgentAliasApplicationLogsOutputFormat.LogGroup.PLAIN,
//     recordFields: [bedrock_mixins.CfnAgentAliasApplicationLogsRecordFields.TIMESTAMP],
//   };
//
// Experimental.
type CfnAgentAliasApplicationLogsLogGroupProps struct {
	// Format for log output, options are plain,json.
	// Experimental.
	OutputFormat CfnAgentAliasApplicationLogsOutputFormat_LogGroup `field:"optional" json:"outputFormat" yaml:"outputFormat"`
	// Record fields that can be provided to a log delivery.
	// Experimental.
	RecordFields *[]CfnAgentAliasApplicationLogsRecordFields `field:"optional" json:"recordFields" yaml:"recordFields"`
}

