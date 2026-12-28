package previewawsbedrockagentcoremixins


// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { mixins as bedrockagentcore_mixins } from '@aws-cdk/mixins-preview/aws-bedrockagentcore';
//   const cfnMemoryTracesDestProps: bedrockagentcore_mixins.CfnMemoryTracesDestProps = {
//     recordFields: [bedrockagentcore_mixins.CfnMemoryTracesRecordFields.TIMESTAMP],
//   };
//
// Experimental.
type CfnMemoryTracesDestProps struct {
	// Record fields that can be provided to a log delivery.
	// Experimental.
	RecordFields *[]CfnMemoryTracesRecordFields `field:"optional" json:"recordFields" yaml:"recordFields"`
}

