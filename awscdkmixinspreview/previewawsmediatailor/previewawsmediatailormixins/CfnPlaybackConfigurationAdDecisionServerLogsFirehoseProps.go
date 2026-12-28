package previewawsmediatailormixins


// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { mixins as mediatailor_mixins } from '@aws-cdk/mixins-preview/aws-mediatailor';
//   const cfnPlaybackConfigurationAdDecisionServerLogsFirehoseProps: mediatailor_mixins.CfnPlaybackConfigurationAdDecisionServerLogsFirehoseProps = {
//     outputFormat: mediatailor_mixins.CfnPlaybackConfigurationAdDecisionServerLogsOutputFormat.Firehose.PLAIN,
//     recordFields: [mediatailor_mixins.CfnPlaybackConfigurationAdDecisionServerLogsRecordFields.TIMESTAMP],
//   };
//
// Experimental.
type CfnPlaybackConfigurationAdDecisionServerLogsFirehoseProps struct {
	// Format for log output, options are plain,json,raw.
	// Experimental.
	OutputFormat CfnPlaybackConfigurationAdDecisionServerLogsOutputFormat_Firehose `field:"optional" json:"outputFormat" yaml:"outputFormat"`
	// Record fields that can be provided to a log delivery.
	// Experimental.
	RecordFields *[]CfnPlaybackConfigurationAdDecisionServerLogsRecordFields `field:"optional" json:"recordFields" yaml:"recordFields"`
}

