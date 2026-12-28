package previewawsbedrockmixins


// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { mixins as bedrock_mixins } from '@aws-cdk/mixins-preview/aws-bedrock';
//   const cfnKnowledgeBaseRuntimeLogsLogGroupProps: bedrock_mixins.CfnKnowledgeBaseRuntimeLogsLogGroupProps = {
//     outputFormat: bedrock_mixins.CfnKnowledgeBaseRuntimeLogsOutputFormat.LogGroup.PLAIN,
//     recordFields: [bedrock_mixins.CfnKnowledgeBaseRuntimeLogsRecordFields.TIMESTAMP],
//   };
//
// Experimental.
type CfnKnowledgeBaseRuntimeLogsLogGroupProps struct {
	// Format for log output, options are plain,json.
	// Experimental.
	OutputFormat CfnKnowledgeBaseRuntimeLogsOutputFormat_LogGroup `field:"optional" json:"outputFormat" yaml:"outputFormat"`
	// Record fields that can be provided to a log delivery.
	// Experimental.
	RecordFields *[]CfnKnowledgeBaseRuntimeLogsRecordFields `field:"optional" json:"recordFields" yaml:"recordFields"`
}

