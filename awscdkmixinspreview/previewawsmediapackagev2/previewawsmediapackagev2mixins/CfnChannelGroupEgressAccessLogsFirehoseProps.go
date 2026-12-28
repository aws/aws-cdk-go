package previewawsmediapackagev2mixins


// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { mixins as mediapackagev2_mixins } from '@aws-cdk/mixins-preview/aws-mediapackagev2';
//   const cfnChannelGroupEgressAccessLogsFirehoseProps: mediapackagev2_mixins.CfnChannelGroupEgressAccessLogsFirehoseProps = {
//     outputFormat: mediapackagev2_mixins.CfnChannelGroupEgressAccessLogsOutputFormat.Firehose.PLAIN,
//     recordFields: [mediapackagev2_mixins.CfnChannelGroupEgressAccessLogsRecordFields.TIMESTAMP],
//   };
//
// Experimental.
type CfnChannelGroupEgressAccessLogsFirehoseProps struct {
	// Format for log output, options are plain,json,raw.
	// Experimental.
	OutputFormat CfnChannelGroupEgressAccessLogsOutputFormat_Firehose `field:"optional" json:"outputFormat" yaml:"outputFormat"`
	// Record fields that can be provided to a log delivery.
	// Experimental.
	RecordFields *[]CfnChannelGroupEgressAccessLogsRecordFields `field:"optional" json:"recordFields" yaml:"recordFields"`
}

