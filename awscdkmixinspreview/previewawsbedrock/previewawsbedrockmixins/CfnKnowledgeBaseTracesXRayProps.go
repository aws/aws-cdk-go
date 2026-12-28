package previewawsbedrockmixins


// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { mixins as bedrock_mixins } from '@aws-cdk/mixins-preview/aws-bedrock';
//   const cfnKnowledgeBaseTracesXRayProps: bedrock_mixins.CfnKnowledgeBaseTracesXRayProps = {
//     recordFields: [bedrock_mixins.CfnKnowledgeBaseTracesRecordFields.TIMESTAMP],
//   };
//
// Experimental.
type CfnKnowledgeBaseTracesXRayProps struct {
	// Record fields that can be provided to a log delivery.
	// Experimental.
	RecordFields *[]CfnKnowledgeBaseTracesRecordFields `field:"optional" json:"recordFields" yaml:"recordFields"`
}

