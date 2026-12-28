package previewawswisdommixins


// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { mixins as wisdom_mixins } from '@aws-cdk/mixins-preview/aws-wisdom';
//   const cfnAssistantEventLogsDestProps: wisdom_mixins.CfnAssistantEventLogsDestProps = {
//     recordFields: [wisdom_mixins.CfnAssistantEventLogsRecordFields.TIMESTAMP],
//   };
//
// Experimental.
type CfnAssistantEventLogsDestProps struct {
	// Record fields that can be provided to a log delivery.
	// Experimental.
	RecordFields *[]CfnAssistantEventLogsRecordFields `field:"optional" json:"recordFields" yaml:"recordFields"`
}

