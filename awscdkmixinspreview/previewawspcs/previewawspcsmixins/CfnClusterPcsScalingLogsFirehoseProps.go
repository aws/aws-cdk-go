package previewawspcsmixins


// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { mixins as pcs_mixins } from '@aws-cdk/mixins-preview/aws-pcs';
//   const cfnClusterPcsScalingLogsFirehoseProps: pcs_mixins.CfnClusterPcsScalingLogsFirehoseProps = {
//     outputFormat: pcs_mixins.CfnClusterPcsScalingLogsOutputFormat.Firehose.PLAIN,
//     recordFields: [pcs_mixins.CfnClusterPcsScalingLogsRecordFields.TIMESTAMP],
//   };
//
// Experimental.
type CfnClusterPcsScalingLogsFirehoseProps struct {
	// Format for log output, options are plain,json,raw.
	// Experimental.
	OutputFormat CfnClusterPcsScalingLogsOutputFormat_Firehose `field:"optional" json:"outputFormat" yaml:"outputFormat"`
	// Record fields that can be provided to a log delivery.
	// Experimental.
	RecordFields *[]CfnClusterPcsScalingLogsRecordFields `field:"optional" json:"recordFields" yaml:"recordFields"`
}

