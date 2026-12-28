package previewawsbedrockagentcoremixins


// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { mixins as bedrockagentcore_mixins } from '@aws-cdk/mixins-preview/aws-bedrockagentcore';
//   const cfnRuntimeUsageLogsDestProps: bedrockagentcore_mixins.CfnRuntimeUsageLogsDestProps = {
//     recordFields: [bedrockagentcore_mixins.CfnRuntimeUsageLogsRecordFields.TIMESTAMP],
//   };
//
// Experimental.
type CfnRuntimeUsageLogsDestProps struct {
	// Record fields that can be provided to a log delivery.
	// Experimental.
	RecordFields *[]CfnRuntimeUsageLogsRecordFields `field:"optional" json:"recordFields" yaml:"recordFields"`
}

