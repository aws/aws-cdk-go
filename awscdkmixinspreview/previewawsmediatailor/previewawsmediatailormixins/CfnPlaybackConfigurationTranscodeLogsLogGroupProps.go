package previewawsmediatailormixins


// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { mixins as mediatailor_mixins } from '@aws-cdk/mixins-preview/aws-mediatailor';
//   const cfnPlaybackConfigurationTranscodeLogsLogGroupProps: mediatailor_mixins.CfnPlaybackConfigurationTranscodeLogsLogGroupProps = {
//     outputFormat: mediatailor_mixins.CfnPlaybackConfigurationTranscodeLogsOutputFormat.LogGroup.PLAIN,
//     recordFields: [mediatailor_mixins.CfnPlaybackConfigurationTranscodeLogsRecordFields.TIMESTAMP],
//   };
//
// Experimental.
type CfnPlaybackConfigurationTranscodeLogsLogGroupProps struct {
	// Format for log output, options are plain,json.
	// Experimental.
	OutputFormat CfnPlaybackConfigurationTranscodeLogsOutputFormat_LogGroup `field:"optional" json:"outputFormat" yaml:"outputFormat"`
	// Record fields that can be provided to a log delivery.
	// Experimental.
	RecordFields *[]CfnPlaybackConfigurationTranscodeLogsRecordFields `field:"optional" json:"recordFields" yaml:"recordFields"`
}

