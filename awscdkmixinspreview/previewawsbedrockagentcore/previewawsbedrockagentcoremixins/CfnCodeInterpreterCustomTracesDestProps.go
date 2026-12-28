package previewawsbedrockagentcoremixins


// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { mixins as bedrockagentcore_mixins } from '@aws-cdk/mixins-preview/aws-bedrockagentcore';
//   const cfnCodeInterpreterCustomTracesDestProps: bedrockagentcore_mixins.CfnCodeInterpreterCustomTracesDestProps = {
//     recordFields: [bedrockagentcore_mixins.CfnCodeInterpreterCustomTracesRecordFields.TIMESTAMP],
//   };
//
// Experimental.
type CfnCodeInterpreterCustomTracesDestProps struct {
	// Record fields that can be provided to a log delivery.
	// Experimental.
	RecordFields *[]CfnCodeInterpreterCustomTracesRecordFields `field:"optional" json:"recordFields" yaml:"recordFields"`
}

