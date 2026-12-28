package previewawsmediatailormixins


// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { mixins as mediatailor_mixins } from '@aws-cdk/mixins-preview/aws-mediatailor';
//   const cfnPlaybackConfigurationAdDecisionServerLogsLogGroupProps: mediatailor_mixins.CfnPlaybackConfigurationAdDecisionServerLogsLogGroupProps = {
//     outputFormat: mediatailor_mixins.CfnPlaybackConfigurationAdDecisionServerLogsOutputFormat.LogGroup.PLAIN,
//     recordFields: [mediatailor_mixins.CfnPlaybackConfigurationAdDecisionServerLogsRecordFields.TIMESTAMP],
//   };
//
// Experimental.
type CfnPlaybackConfigurationAdDecisionServerLogsLogGroupProps struct {
	// Format for log output, options are plain,json.
	// Experimental.
	OutputFormat CfnPlaybackConfigurationAdDecisionServerLogsOutputFormat_LogGroup `field:"optional" json:"outputFormat" yaml:"outputFormat"`
	// Record fields that can be provided to a log delivery.
	// Experimental.
	RecordFields *[]CfnPlaybackConfigurationAdDecisionServerLogsRecordFields `field:"optional" json:"recordFields" yaml:"recordFields"`
}

