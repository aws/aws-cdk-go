package previewawspcsmixins


// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { mixins as pcs_mixins } from '@aws-cdk/mixins-preview/aws-pcs';
//   const cfnClusterPcsScalingLogsLogGroupProps: pcs_mixins.CfnClusterPcsScalingLogsLogGroupProps = {
//     outputFormat: pcs_mixins.CfnClusterPcsScalingLogsOutputFormat.LogGroup.PLAIN,
//     recordFields: [pcs_mixins.CfnClusterPcsScalingLogsRecordFields.TIMESTAMP],
//   };
//
// Experimental.
type CfnClusterPcsScalingLogsLogGroupProps struct {
	// Format for log output, options are plain,json.
	// Experimental.
	OutputFormat CfnClusterPcsScalingLogsOutputFormat_LogGroup `field:"optional" json:"outputFormat" yaml:"outputFormat"`
	// Record fields that can be provided to a log delivery.
	// Experimental.
	RecordFields *[]CfnClusterPcsScalingLogsRecordFields `field:"optional" json:"recordFields" yaml:"recordFields"`
}

