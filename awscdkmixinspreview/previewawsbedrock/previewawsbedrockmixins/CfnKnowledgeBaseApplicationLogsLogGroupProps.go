package previewawsbedrockmixins


// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { mixins as bedrock_mixins } from '@aws-cdk/mixins-preview/aws-bedrock';
//   const cfnKnowledgeBaseApplicationLogsLogGroupProps: bedrock_mixins.CfnKnowledgeBaseApplicationLogsLogGroupProps = {
//     outputFormat: bedrock_mixins.CfnKnowledgeBaseApplicationLogsOutputFormat.LogGroup.PLAIN,
//     recordFields: [bedrock_mixins.CfnKnowledgeBaseApplicationLogsRecordFields.TIMESTAMP],
//   };
//
// Experimental.
type CfnKnowledgeBaseApplicationLogsLogGroupProps struct {
	// Format for log output, options are plain,json.
	// Experimental.
	OutputFormat CfnKnowledgeBaseApplicationLogsOutputFormat_LogGroup `field:"optional" json:"outputFormat" yaml:"outputFormat"`
	// Record fields that can be provided to a log delivery.
	// Experimental.
	RecordFields *[]CfnKnowledgeBaseApplicationLogsRecordFields `field:"optional" json:"recordFields" yaml:"recordFields"`
}

