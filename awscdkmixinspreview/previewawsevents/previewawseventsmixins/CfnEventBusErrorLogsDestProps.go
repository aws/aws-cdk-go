package previewawseventsmixins


// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { mixins as events_mixins } from '@aws-cdk/mixins-preview/aws-events';
//   const cfnEventBusErrorLogsDestProps: events_mixins.CfnEventBusErrorLogsDestProps = {
//     recordFields: [events_mixins.CfnEventBusErrorLogsRecordFields.TIMESTAMP],
//   };
//
// Experimental.
type CfnEventBusErrorLogsDestProps struct {
	// Record fields that can be provided to a log delivery.
	// Experimental.
	RecordFields *[]CfnEventBusErrorLogsRecordFields `field:"optional" json:"recordFields" yaml:"recordFields"`
}

