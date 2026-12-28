package previewawsmediatailormixins


// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { mixins as mediatailor_mixins } from '@aws-cdk/mixins-preview/aws-mediatailor';
//   const cfnPlaybackConfigurationManifestServiceLogsLogGroupProps: mediatailor_mixins.CfnPlaybackConfigurationManifestServiceLogsLogGroupProps = {
//     outputFormat: mediatailor_mixins.CfnPlaybackConfigurationManifestServiceLogsOutputFormat.LogGroup.PLAIN,
//     recordFields: [mediatailor_mixins.CfnPlaybackConfigurationManifestServiceLogsRecordFields.TIMESTAMP],
//   };
//
// Experimental.
type CfnPlaybackConfigurationManifestServiceLogsLogGroupProps struct {
	// Format for log output, options are plain,json.
	// Experimental.
	OutputFormat CfnPlaybackConfigurationManifestServiceLogsOutputFormat_LogGroup `field:"optional" json:"outputFormat" yaml:"outputFormat"`
	// Record fields that can be provided to a log delivery.
	// Experimental.
	RecordFields *[]CfnPlaybackConfigurationManifestServiceLogsRecordFields `field:"optional" json:"recordFields" yaml:"recordFields"`
}

