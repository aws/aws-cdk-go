package previewawsmediatailormixins


// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { mixins as mediatailor_mixins } from '@aws-cdk/mixins-preview/aws-mediatailor';
//   const cfnPlaybackConfigurationTranscodeLogsDestProps: mediatailor_mixins.CfnPlaybackConfigurationTranscodeLogsDestProps = {
//     recordFields: [mediatailor_mixins.CfnPlaybackConfigurationTranscodeLogsRecordFields.TIMESTAMP],
//   };
//
// Experimental.
type CfnPlaybackConfigurationTranscodeLogsDestProps struct {
	// Record fields that can be provided to a log delivery.
	// Experimental.
	RecordFields *[]CfnPlaybackConfigurationTranscodeLogsRecordFields `field:"optional" json:"recordFields" yaml:"recordFields"`
}

