package previewawsbedrockagentcoremixins


// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { mixins as bedrockagentcore_mixins } from '@aws-cdk/mixins-preview/aws-bedrockagentcore';
//   const cfnRuntimeApplicationLogsDestProps: bedrockagentcore_mixins.CfnRuntimeApplicationLogsDestProps = {
//     recordFields: [bedrockagentcore_mixins.CfnRuntimeApplicationLogsRecordFields.TIMESTAMP],
//   };
//
// Experimental.
type CfnRuntimeApplicationLogsDestProps struct {
	// Record fields that can be provided to a log delivery.
	// Experimental.
	RecordFields *[]CfnRuntimeApplicationLogsRecordFields `field:"optional" json:"recordFields" yaml:"recordFields"`
}

