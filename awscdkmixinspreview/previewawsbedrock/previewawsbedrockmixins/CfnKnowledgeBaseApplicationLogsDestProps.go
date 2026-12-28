package previewawsbedrockmixins


// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { mixins as bedrock_mixins } from '@aws-cdk/mixins-preview/aws-bedrock';
//   const cfnKnowledgeBaseApplicationLogsDestProps: bedrock_mixins.CfnKnowledgeBaseApplicationLogsDestProps = {
//     recordFields: [bedrock_mixins.CfnKnowledgeBaseApplicationLogsRecordFields.TIMESTAMP],
//   };
//
// Experimental.
type CfnKnowledgeBaseApplicationLogsDestProps struct {
	// Record fields that can be provided to a log delivery.
	// Experimental.
	RecordFields *[]CfnKnowledgeBaseApplicationLogsRecordFields `field:"optional" json:"recordFields" yaml:"recordFields"`
}

