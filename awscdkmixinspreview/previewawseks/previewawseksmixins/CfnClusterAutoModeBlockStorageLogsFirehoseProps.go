package previewawseksmixins


// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { mixins as eks_mixins } from '@aws-cdk/mixins-preview/aws-eks';
//   const cfnClusterAutoModeBlockStorageLogsFirehoseProps: eks_mixins.CfnClusterAutoModeBlockStorageLogsFirehoseProps = {
//     outputFormat: eks_mixins.CfnClusterAutoModeBlockStorageLogsOutputFormat.Firehose.PLAIN,
//     recordFields: [eks_mixins.CfnClusterAutoModeBlockStorageLogsRecordFields.LEVEL],
//   };
//
// Experimental.
type CfnClusterAutoModeBlockStorageLogsFirehoseProps struct {
	// Format for log output, options are plain,json,raw.
	// Experimental.
	OutputFormat CfnClusterAutoModeBlockStorageLogsOutputFormat_Firehose `field:"optional" json:"outputFormat" yaml:"outputFormat"`
	// Record fields that can be provided to a log delivery.
	// Experimental.
	RecordFields *[]CfnClusterAutoModeBlockStorageLogsRecordFields `field:"optional" json:"recordFields" yaml:"recordFields"`
}

