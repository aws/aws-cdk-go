package previewawseksmixins


// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { mixins as eks_mixins } from '@aws-cdk/mixins-preview/aws-eks';
//   const cfnClusterAutoModeComputeLogsFirehoseProps: eks_mixins.CfnClusterAutoModeComputeLogsFirehoseProps = {
//     outputFormat: eks_mixins.CfnClusterAutoModeComputeLogsOutputFormat.Firehose.PLAIN,
//     recordFields: [eks_mixins.CfnClusterAutoModeComputeLogsRecordFields.LEVEL],
//   };
//
// Experimental.
type CfnClusterAutoModeComputeLogsFirehoseProps struct {
	// Format for log output, options are plain,json,raw.
	// Experimental.
	OutputFormat CfnClusterAutoModeComputeLogsOutputFormat_Firehose `field:"optional" json:"outputFormat" yaml:"outputFormat"`
	// Record fields that can be provided to a log delivery.
	// Experimental.
	RecordFields *[]CfnClusterAutoModeComputeLogsRecordFields `field:"optional" json:"recordFields" yaml:"recordFields"`
}

