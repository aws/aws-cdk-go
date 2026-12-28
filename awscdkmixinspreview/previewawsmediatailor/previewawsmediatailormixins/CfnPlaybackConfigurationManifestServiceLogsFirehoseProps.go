package previewawsmediatailormixins


// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { mixins as mediatailor_mixins } from '@aws-cdk/mixins-preview/aws-mediatailor';
//   const cfnPlaybackConfigurationManifestServiceLogsFirehoseProps: mediatailor_mixins.CfnPlaybackConfigurationManifestServiceLogsFirehoseProps = {
//     outputFormat: mediatailor_mixins.CfnPlaybackConfigurationManifestServiceLogsOutputFormat.Firehose.PLAIN,
//     recordFields: [mediatailor_mixins.CfnPlaybackConfigurationManifestServiceLogsRecordFields.TIMESTAMP],
//   };
//
// Experimental.
type CfnPlaybackConfigurationManifestServiceLogsFirehoseProps struct {
	// Format for log output, options are plain,json,raw.
	// Experimental.
	OutputFormat CfnPlaybackConfigurationManifestServiceLogsOutputFormat_Firehose `field:"optional" json:"outputFormat" yaml:"outputFormat"`
	// Record fields that can be provided to a log delivery.
	// Experimental.
	RecordFields *[]CfnPlaybackConfigurationManifestServiceLogsRecordFields `field:"optional" json:"recordFields" yaml:"recordFields"`
}

