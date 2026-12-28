package previewawsmediapackagev2mixins


// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { mixins as mediapackagev2_mixins } from '@aws-cdk/mixins-preview/aws-mediapackagev2';
//   const cfnChannelGroupEgressAccessLogsLogGroupProps: mediapackagev2_mixins.CfnChannelGroupEgressAccessLogsLogGroupProps = {
//     outputFormat: mediapackagev2_mixins.CfnChannelGroupEgressAccessLogsOutputFormat.LogGroup.PLAIN,
//     recordFields: [mediapackagev2_mixins.CfnChannelGroupEgressAccessLogsRecordFields.TIMESTAMP],
//   };
//
// Experimental.
type CfnChannelGroupEgressAccessLogsLogGroupProps struct {
	// Format for log output, options are plain,json.
	// Experimental.
	OutputFormat CfnChannelGroupEgressAccessLogsOutputFormat_LogGroup `field:"optional" json:"outputFormat" yaml:"outputFormat"`
	// Record fields that can be provided to a log delivery.
	// Experimental.
	RecordFields *[]CfnChannelGroupEgressAccessLogsRecordFields `field:"optional" json:"recordFields" yaml:"recordFields"`
}

