package previewawsentityresolutionmixins


// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { mixins as entityresolution_mixins } from '@aws-cdk/mixins-preview/aws-entityresolution';
//   const cfnMatchingWorkflowWorkflowLogsDestProps: entityresolution_mixins.CfnMatchingWorkflowWorkflowLogsDestProps = {
//     recordFields: [entityresolution_mixins.CfnMatchingWorkflowWorkflowLogsRecordFields.TIMESTAMP],
//   };
//
// Experimental.
type CfnMatchingWorkflowWorkflowLogsDestProps struct {
	// Record fields that can be provided to a log delivery.
	// Experimental.
	RecordFields *[]CfnMatchingWorkflowWorkflowLogsRecordFields `field:"optional" json:"recordFields" yaml:"recordFields"`
}

