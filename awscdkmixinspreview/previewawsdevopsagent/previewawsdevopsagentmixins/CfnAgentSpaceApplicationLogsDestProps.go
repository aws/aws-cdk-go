package previewawsdevopsagentmixins


// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { mixins as devopsagent_mixins } from '@aws-cdk/mixins-preview/aws-devopsagent';
//   const cfnAgentSpaceApplicationLogsDestProps: devopsagent_mixins.CfnAgentSpaceApplicationLogsDestProps = {
//     recordFields: [devopsagent_mixins.CfnAgentSpaceApplicationLogsRecordFields.TIMESTAMP],
//   };
//
// Experimental.
type CfnAgentSpaceApplicationLogsDestProps struct {
	// Record fields that can be provided to a log delivery.
	// Experimental.
	RecordFields *[]CfnAgentSpaceApplicationLogsRecordFields `field:"optional" json:"recordFields" yaml:"recordFields"`
}

