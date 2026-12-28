package previewawsentityresolutionmixins


// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { mixins as entityresolution_mixins } from '@aws-cdk/mixins-preview/aws-entityresolution';
//   const cfnIdMappingWorkflowWorkflowLogsFirehoseProps: entityresolution_mixins.CfnIdMappingWorkflowWorkflowLogsFirehoseProps = {
//     outputFormat: entityresolution_mixins.CfnIdMappingWorkflowWorkflowLogsOutputFormat.Firehose.PLAIN,
//     recordFields: [entityresolution_mixins.CfnIdMappingWorkflowWorkflowLogsRecordFields.TIMESTAMP],
//   };
//
// Experimental.
type CfnIdMappingWorkflowWorkflowLogsFirehoseProps struct {
	// Format for log output, options are plain,json,raw.
	// Experimental.
	OutputFormat CfnIdMappingWorkflowWorkflowLogsOutputFormat_Firehose `field:"optional" json:"outputFormat" yaml:"outputFormat"`
	// Record fields that can be provided to a log delivery.
	// Experimental.
	RecordFields *[]CfnIdMappingWorkflowWorkflowLogsRecordFields `field:"optional" json:"recordFields" yaml:"recordFields"`
}

