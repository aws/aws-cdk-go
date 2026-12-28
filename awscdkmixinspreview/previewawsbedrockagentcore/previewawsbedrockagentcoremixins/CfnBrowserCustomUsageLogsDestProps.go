package previewawsbedrockagentcoremixins


// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { mixins as bedrockagentcore_mixins } from '@aws-cdk/mixins-preview/aws-bedrockagentcore';
//   const cfnBrowserCustomUsageLogsDestProps: bedrockagentcore_mixins.CfnBrowserCustomUsageLogsDestProps = {
//     recordFields: [bedrockagentcore_mixins.CfnBrowserCustomUsageLogsRecordFields.TIMESTAMP],
//   };
//
// Experimental.
type CfnBrowserCustomUsageLogsDestProps struct {
	// Record fields that can be provided to a log delivery.
	// Experimental.
	RecordFields *[]CfnBrowserCustomUsageLogsRecordFields `field:"optional" json:"recordFields" yaml:"recordFields"`
}

