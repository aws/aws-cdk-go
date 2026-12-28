package previewawseventsmixins


// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { mixins as events_mixins } from '@aws-cdk/mixins-preview/aws-events';
//   const cfnEventBusTraceLogsDestProps: events_mixins.CfnEventBusTraceLogsDestProps = {
//     recordFields: [events_mixins.CfnEventBusTraceLogsRecordFields.TIMESTAMP],
//   };
//
// Experimental.
type CfnEventBusTraceLogsDestProps struct {
	// Record fields that can be provided to a log delivery.
	// Experimental.
	RecordFields *[]CfnEventBusTraceLogsRecordFields `field:"optional" json:"recordFields" yaml:"recordFields"`
}

