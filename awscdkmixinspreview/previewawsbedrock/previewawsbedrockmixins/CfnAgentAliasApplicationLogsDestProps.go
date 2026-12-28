package previewawsbedrockmixins


// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { mixins as bedrock_mixins } from '@aws-cdk/mixins-preview/aws-bedrock';
//   const cfnAgentAliasApplicationLogsDestProps: bedrock_mixins.CfnAgentAliasApplicationLogsDestProps = {
//     recordFields: [bedrock_mixins.CfnAgentAliasApplicationLogsRecordFields.TIMESTAMP],
//   };
//
// Experimental.
type CfnAgentAliasApplicationLogsDestProps struct {
	// Record fields that can be provided to a log delivery.
	// Experimental.
	RecordFields *[]CfnAgentAliasApplicationLogsRecordFields `field:"optional" json:"recordFields" yaml:"recordFields"`
}

