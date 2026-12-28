package previewawsmediatailormixins


// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { mixins as mediatailor_mixins } from '@aws-cdk/mixins-preview/aws-mediatailor';
//   const cfnPlaybackConfigurationAdDecisionServerLogsDestProps: mediatailor_mixins.CfnPlaybackConfigurationAdDecisionServerLogsDestProps = {
//     recordFields: [mediatailor_mixins.CfnPlaybackConfigurationAdDecisionServerLogsRecordFields.TIMESTAMP],
//   };
//
// Experimental.
type CfnPlaybackConfigurationAdDecisionServerLogsDestProps struct {
	// Record fields that can be provided to a log delivery.
	// Experimental.
	RecordFields *[]CfnPlaybackConfigurationAdDecisionServerLogsRecordFields `field:"optional" json:"recordFields" yaml:"recordFields"`
}

