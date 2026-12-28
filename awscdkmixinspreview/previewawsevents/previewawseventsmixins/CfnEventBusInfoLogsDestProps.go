package previewawseventsmixins


// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { mixins as events_mixins } from '@aws-cdk/mixins-preview/aws-events';
//   const cfnEventBusInfoLogsDestProps: events_mixins.CfnEventBusInfoLogsDestProps = {
//     recordFields: [events_mixins.CfnEventBusInfoLogsRecordFields.TIMESTAMP],
//   };
//
// Experimental.
type CfnEventBusInfoLogsDestProps struct {
	// Record fields that can be provided to a log delivery.
	// Experimental.
	RecordFields *[]CfnEventBusInfoLogsRecordFields `field:"optional" json:"recordFields" yaml:"recordFields"`
}

