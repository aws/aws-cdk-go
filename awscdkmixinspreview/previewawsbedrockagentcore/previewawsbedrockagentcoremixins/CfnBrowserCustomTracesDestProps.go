package previewawsbedrockagentcoremixins


// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { mixins as bedrockagentcore_mixins } from '@aws-cdk/mixins-preview/aws-bedrockagentcore';
//   const cfnBrowserCustomTracesDestProps: bedrockagentcore_mixins.CfnBrowserCustomTracesDestProps = {
//     recordFields: [bedrockagentcore_mixins.CfnBrowserCustomTracesRecordFields.TIMESTAMP],
//   };
//
// Experimental.
type CfnBrowserCustomTracesDestProps struct {
	// Record fields that can be provided to a log delivery.
	// Experimental.
	RecordFields *[]CfnBrowserCustomTracesRecordFields `field:"optional" json:"recordFields" yaml:"recordFields"`
}

