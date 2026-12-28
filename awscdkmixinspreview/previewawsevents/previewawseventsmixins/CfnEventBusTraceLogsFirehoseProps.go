package previewawseventsmixins


// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { mixins as events_mixins } from '@aws-cdk/mixins-preview/aws-events';
//   const cfnEventBusTraceLogsFirehoseProps: events_mixins.CfnEventBusTraceLogsFirehoseProps = {
//     outputFormat: events_mixins.CfnEventBusTraceLogsOutputFormat.Firehose.PLAIN,
//     recordFields: [events_mixins.CfnEventBusTraceLogsRecordFields.TIMESTAMP],
//   };
//
// Experimental.
type CfnEventBusTraceLogsFirehoseProps struct {
	// Format for log output, options are plain,json,raw.
	// Experimental.
	OutputFormat CfnEventBusTraceLogsOutputFormat_Firehose `field:"optional" json:"outputFormat" yaml:"outputFormat"`
	// Record fields that can be provided to a log delivery.
	// Experimental.
	RecordFields *[]CfnEventBusTraceLogsRecordFields `field:"optional" json:"recordFields" yaml:"recordFields"`
}

