package previewawsmediapackagev2mixins


// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { mixins as mediapackagev2_mixins } from '@aws-cdk/mixins-preview/aws-mediapackagev2';
//   const cfnChannelGroupIngressAccessLogsDestProps: mediapackagev2_mixins.CfnChannelGroupIngressAccessLogsDestProps = {
//     recordFields: [mediapackagev2_mixins.CfnChannelGroupIngressAccessLogsRecordFields.TIMESTAMP],
//   };
//
// Experimental.
type CfnChannelGroupIngressAccessLogsDestProps struct {
	// Record fields that can be provided to a log delivery.
	// Experimental.
	RecordFields *[]CfnChannelGroupIngressAccessLogsRecordFields `field:"optional" json:"recordFields" yaml:"recordFields"`
}

