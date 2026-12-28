package previewawspcsmixins


// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { mixins as pcs_mixins } from '@aws-cdk/mixins-preview/aws-pcs';
//   const cfnClusterPcsSchedulerLogsFirehoseProps: pcs_mixins.CfnClusterPcsSchedulerLogsFirehoseProps = {
//     outputFormat: pcs_mixins.CfnClusterPcsSchedulerLogsOutputFormat.Firehose.PLAIN,
//     recordFields: [pcs_mixins.CfnClusterPcsSchedulerLogsRecordFields.TIMESTAMP],
//   };
//
// Experimental.
type CfnClusterPcsSchedulerLogsFirehoseProps struct {
	// Format for log output, options are plain,json,raw.
	// Experimental.
	OutputFormat CfnClusterPcsSchedulerLogsOutputFormat_Firehose `field:"optional" json:"outputFormat" yaml:"outputFormat"`
	// Record fields that can be provided to a log delivery.
	// Experimental.
	RecordFields *[]CfnClusterPcsSchedulerLogsRecordFields `field:"optional" json:"recordFields" yaml:"recordFields"`
}

