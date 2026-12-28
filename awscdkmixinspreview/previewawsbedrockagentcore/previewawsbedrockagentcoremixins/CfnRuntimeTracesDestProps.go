package previewawsbedrockagentcoremixins


// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { mixins as bedrockagentcore_mixins } from '@aws-cdk/mixins-preview/aws-bedrockagentcore';
//   const cfnRuntimeTracesDestProps: bedrockagentcore_mixins.CfnRuntimeTracesDestProps = {
//     recordFields: [bedrockagentcore_mixins.CfnRuntimeTracesRecordFields.TIMESTAMP],
//   };
//
// Experimental.
type CfnRuntimeTracesDestProps struct {
	// Record fields that can be provided to a log delivery.
	// Experimental.
	RecordFields *[]CfnRuntimeTracesRecordFields `field:"optional" json:"recordFields" yaml:"recordFields"`
}

