package previewawsmediapackagev2mixins


// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { mixins as mediapackagev2_mixins } from '@aws-cdk/mixins-preview/aws-mediapackagev2';
//   const cfnChannelGroupEgressAccessLogsDestProps: mediapackagev2_mixins.CfnChannelGroupEgressAccessLogsDestProps = {
//     recordFields: [mediapackagev2_mixins.CfnChannelGroupEgressAccessLogsRecordFields.TIMESTAMP],
//   };
//
// Experimental.
type CfnChannelGroupEgressAccessLogsDestProps struct {
	// Record fields that can be provided to a log delivery.
	// Experimental.
	RecordFields *[]CfnChannelGroupEgressAccessLogsRecordFields `field:"optional" json:"recordFields" yaml:"recordFields"`
}

