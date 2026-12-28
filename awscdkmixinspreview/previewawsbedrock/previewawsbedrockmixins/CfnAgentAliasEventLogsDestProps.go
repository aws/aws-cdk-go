package previewawsbedrockmixins


// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { mixins as bedrock_mixins } from '@aws-cdk/mixins-preview/aws-bedrock';
//   const cfnAgentAliasEventLogsDestProps: bedrock_mixins.CfnAgentAliasEventLogsDestProps = {
//     recordFields: [bedrock_mixins.CfnAgentAliasEventLogsRecordFields.RESOURCE_ID],
//   };
//
// Experimental.
type CfnAgentAliasEventLogsDestProps struct {
	// Record fields that can be provided to a log delivery.
	// Experimental.
	RecordFields *[]CfnAgentAliasEventLogsRecordFields `field:"optional" json:"recordFields" yaml:"recordFields"`
}

