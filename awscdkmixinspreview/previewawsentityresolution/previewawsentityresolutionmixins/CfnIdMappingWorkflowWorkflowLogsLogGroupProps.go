package previewawsentityresolutionmixins


// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { mixins as entityresolution_mixins } from '@aws-cdk/mixins-preview/aws-entityresolution';
//   const cfnIdMappingWorkflowWorkflowLogsLogGroupProps: entityresolution_mixins.CfnIdMappingWorkflowWorkflowLogsLogGroupProps = {
//     outputFormat: entityresolution_mixins.CfnIdMappingWorkflowWorkflowLogsOutputFormat.LogGroup.PLAIN,
//     recordFields: [entityresolution_mixins.CfnIdMappingWorkflowWorkflowLogsRecordFields.TIMESTAMP],
//   };
//
// Experimental.
type CfnIdMappingWorkflowWorkflowLogsLogGroupProps struct {
	// Format for log output, options are plain,json.
	// Experimental.
	OutputFormat CfnIdMappingWorkflowWorkflowLogsOutputFormat_LogGroup `field:"optional" json:"outputFormat" yaml:"outputFormat"`
	// Record fields that can be provided to a log delivery.
	// Experimental.
	RecordFields *[]CfnIdMappingWorkflowWorkflowLogsRecordFields `field:"optional" json:"recordFields" yaml:"recordFields"`
}

