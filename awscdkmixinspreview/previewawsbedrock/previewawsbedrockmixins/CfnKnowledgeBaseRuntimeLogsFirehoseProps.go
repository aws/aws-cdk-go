package previewawsbedrockmixins


// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { mixins as bedrock_mixins } from '@aws-cdk/mixins-preview/aws-bedrock';
//   const cfnKnowledgeBaseRuntimeLogsFirehoseProps: bedrock_mixins.CfnKnowledgeBaseRuntimeLogsFirehoseProps = {
//     outputFormat: bedrock_mixins.CfnKnowledgeBaseRuntimeLogsOutputFormat.Firehose.PLAIN,
//     recordFields: [bedrock_mixins.CfnKnowledgeBaseRuntimeLogsRecordFields.TIMESTAMP],
//   };
//
// Experimental.
type CfnKnowledgeBaseRuntimeLogsFirehoseProps struct {
	// Format for log output, options are plain,json,raw.
	// Experimental.
	OutputFormat CfnKnowledgeBaseRuntimeLogsOutputFormat_Firehose `field:"optional" json:"outputFormat" yaml:"outputFormat"`
	// Record fields that can be provided to a log delivery.
	// Experimental.
	RecordFields *[]CfnKnowledgeBaseRuntimeLogsRecordFields `field:"optional" json:"recordFields" yaml:"recordFields"`
}

