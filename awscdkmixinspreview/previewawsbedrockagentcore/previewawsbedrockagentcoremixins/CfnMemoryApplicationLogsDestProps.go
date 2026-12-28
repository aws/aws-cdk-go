package previewawsbedrockagentcoremixins


// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { mixins as bedrockagentcore_mixins } from '@aws-cdk/mixins-preview/aws-bedrockagentcore';
//   const cfnMemoryApplicationLogsDestProps: bedrockagentcore_mixins.CfnMemoryApplicationLogsDestProps = {
//     recordFields: [bedrockagentcore_mixins.CfnMemoryApplicationLogsRecordFields.TIMESTAMP],
//   };
//
// Experimental.
type CfnMemoryApplicationLogsDestProps struct {
	// Record fields that can be provided to a log delivery.
	// Experimental.
	RecordFields *[]CfnMemoryApplicationLogsRecordFields `field:"optional" json:"recordFields" yaml:"recordFields"`
}

