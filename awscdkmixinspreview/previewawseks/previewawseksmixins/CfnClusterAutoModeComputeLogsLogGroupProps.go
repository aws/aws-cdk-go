package previewawseksmixins


// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { mixins as eks_mixins } from '@aws-cdk/mixins-preview/aws-eks';
//   const cfnClusterAutoModeComputeLogsLogGroupProps: eks_mixins.CfnClusterAutoModeComputeLogsLogGroupProps = {
//     outputFormat: eks_mixins.CfnClusterAutoModeComputeLogsOutputFormat.LogGroup.PLAIN,
//     recordFields: [eks_mixins.CfnClusterAutoModeComputeLogsRecordFields.LEVEL],
//   };
//
// Experimental.
type CfnClusterAutoModeComputeLogsLogGroupProps struct {
	// Format for log output, options are plain,json.
	// Experimental.
	OutputFormat CfnClusterAutoModeComputeLogsOutputFormat_LogGroup `field:"optional" json:"outputFormat" yaml:"outputFormat"`
	// Record fields that can be provided to a log delivery.
	// Experimental.
	RecordFields *[]CfnClusterAutoModeComputeLogsRecordFields `field:"optional" json:"recordFields" yaml:"recordFields"`
}

