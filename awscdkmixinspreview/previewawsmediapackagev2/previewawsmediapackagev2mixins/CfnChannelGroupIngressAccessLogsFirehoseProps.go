package previewawsmediapackagev2mixins


// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { mixins as mediapackagev2_mixins } from '@aws-cdk/mixins-preview/aws-mediapackagev2';
//   const cfnChannelGroupIngressAccessLogsFirehoseProps: mediapackagev2_mixins.CfnChannelGroupIngressAccessLogsFirehoseProps = {
//     outputFormat: mediapackagev2_mixins.CfnChannelGroupIngressAccessLogsOutputFormat.Firehose.PLAIN,
//     recordFields: [mediapackagev2_mixins.CfnChannelGroupIngressAccessLogsRecordFields.TIMESTAMP],
//   };
//
// Experimental.
type CfnChannelGroupIngressAccessLogsFirehoseProps struct {
	// Format for log output, options are plain,json,raw.
	// Experimental.
	OutputFormat CfnChannelGroupIngressAccessLogsOutputFormat_Firehose `field:"optional" json:"outputFormat" yaml:"outputFormat"`
	// Record fields that can be provided to a log delivery.
	// Experimental.
	RecordFields *[]CfnChannelGroupIngressAccessLogsRecordFields `field:"optional" json:"recordFields" yaml:"recordFields"`
}

