package previewawsbedrockagentcoremixins


// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { mixins as bedrockagentcore_mixins } from '@aws-cdk/mixins-preview/aws-bedrockagentcore';
//   const cfnCodeInterpreterCustomApplicationLogsDestProps: bedrockagentcore_mixins.CfnCodeInterpreterCustomApplicationLogsDestProps = {
//     recordFields: [bedrockagentcore_mixins.CfnCodeInterpreterCustomApplicationLogsRecordFields.TIMESTAMP],
//   };
//
// Experimental.
type CfnCodeInterpreterCustomApplicationLogsDestProps struct {
	// Record fields that can be provided to a log delivery.
	// Experimental.
	RecordFields *[]CfnCodeInterpreterCustomApplicationLogsRecordFields `field:"optional" json:"recordFields" yaml:"recordFields"`
}

