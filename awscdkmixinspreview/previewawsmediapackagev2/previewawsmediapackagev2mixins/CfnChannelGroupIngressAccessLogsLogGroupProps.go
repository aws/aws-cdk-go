package previewawsmediapackagev2mixins


// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { mixins as mediapackagev2_mixins } from '@aws-cdk/mixins-preview/aws-mediapackagev2';
//   const cfnChannelGroupIngressAccessLogsLogGroupProps: mediapackagev2_mixins.CfnChannelGroupIngressAccessLogsLogGroupProps = {
//     outputFormat: mediapackagev2_mixins.CfnChannelGroupIngressAccessLogsOutputFormat.LogGroup.PLAIN,
//     recordFields: [mediapackagev2_mixins.CfnChannelGroupIngressAccessLogsRecordFields.TIMESTAMP],
//   };
//
// Experimental.
type CfnChannelGroupIngressAccessLogsLogGroupProps struct {
	// Format for log output, options are plain,json.
	// Experimental.
	OutputFormat CfnChannelGroupIngressAccessLogsOutputFormat_LogGroup `field:"optional" json:"outputFormat" yaml:"outputFormat"`
	// Record fields that can be provided to a log delivery.
	// Experimental.
	RecordFields *[]CfnChannelGroupIngressAccessLogsRecordFields `field:"optional" json:"recordFields" yaml:"recordFields"`
}

