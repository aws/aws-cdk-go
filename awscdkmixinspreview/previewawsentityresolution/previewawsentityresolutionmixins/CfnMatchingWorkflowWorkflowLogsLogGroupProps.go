package previewawsentityresolutionmixins


// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { mixins as entityresolution_mixins } from '@aws-cdk/mixins-preview/aws-entityresolution';
//   const cfnMatchingWorkflowWorkflowLogsLogGroupProps: entityresolution_mixins.CfnMatchingWorkflowWorkflowLogsLogGroupProps = {
//     outputFormat: entityresolution_mixins.CfnMatchingWorkflowWorkflowLogsOutputFormat.LogGroup.PLAIN,
//     recordFields: [entityresolution_mixins.CfnMatchingWorkflowWorkflowLogsRecordFields.TIMESTAMP],
//   };
//
// Experimental.
type CfnMatchingWorkflowWorkflowLogsLogGroupProps struct {
	// Format for log output, options are plain,json.
	// Experimental.
	OutputFormat CfnMatchingWorkflowWorkflowLogsOutputFormat_LogGroup `field:"optional" json:"outputFormat" yaml:"outputFormat"`
	// Record fields that can be provided to a log delivery.
	// Experimental.
	RecordFields *[]CfnMatchingWorkflowWorkflowLogsRecordFields `field:"optional" json:"recordFields" yaml:"recordFields"`
}

