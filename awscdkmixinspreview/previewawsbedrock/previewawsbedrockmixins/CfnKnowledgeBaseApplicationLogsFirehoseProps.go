package previewawsbedrockmixins


// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { mixins as bedrock_mixins } from '@aws-cdk/mixins-preview/aws-bedrock';
//   const cfnKnowledgeBaseApplicationLogsFirehoseProps: bedrock_mixins.CfnKnowledgeBaseApplicationLogsFirehoseProps = {
//     outputFormat: bedrock_mixins.CfnKnowledgeBaseApplicationLogsOutputFormat.Firehose.PLAIN,
//     recordFields: [bedrock_mixins.CfnKnowledgeBaseApplicationLogsRecordFields.TIMESTAMP],
//   };
//
// Experimental.
type CfnKnowledgeBaseApplicationLogsFirehoseProps struct {
	// Format for log output, options are plain,json,raw.
	// Experimental.
	OutputFormat CfnKnowledgeBaseApplicationLogsOutputFormat_Firehose `field:"optional" json:"outputFormat" yaml:"outputFormat"`
	// Record fields that can be provided to a log delivery.
	// Experimental.
	RecordFields *[]CfnKnowledgeBaseApplicationLogsRecordFields `field:"optional" json:"recordFields" yaml:"recordFields"`
}

