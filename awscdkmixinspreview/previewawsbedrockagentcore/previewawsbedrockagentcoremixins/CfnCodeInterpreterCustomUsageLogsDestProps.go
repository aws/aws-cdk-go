package previewawsbedrockagentcoremixins


// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { mixins as bedrockagentcore_mixins } from '@aws-cdk/mixins-preview/aws-bedrockagentcore';
//   const cfnCodeInterpreterCustomUsageLogsDestProps: bedrockagentcore_mixins.CfnCodeInterpreterCustomUsageLogsDestProps = {
//     recordFields: [bedrockagentcore_mixins.CfnCodeInterpreterCustomUsageLogsRecordFields.TIMESTAMP],
//   };
//
// Experimental.
type CfnCodeInterpreterCustomUsageLogsDestProps struct {
	// Record fields that can be provided to a log delivery.
	// Experimental.
	RecordFields *[]CfnCodeInterpreterCustomUsageLogsRecordFields `field:"optional" json:"recordFields" yaml:"recordFields"`
}

