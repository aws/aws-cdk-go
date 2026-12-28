package previewawseventsmixins


// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { mixins as events_mixins } from '@aws-cdk/mixins-preview/aws-events';
//   const cfnEventBusErrorLogsFirehoseProps: events_mixins.CfnEventBusErrorLogsFirehoseProps = {
//     outputFormat: events_mixins.CfnEventBusErrorLogsOutputFormat.Firehose.PLAIN,
//     recordFields: [events_mixins.CfnEventBusErrorLogsRecordFields.TIMESTAMP],
//   };
//
// Experimental.
type CfnEventBusErrorLogsFirehoseProps struct {
	// Format for log output, options are plain,json,raw.
	// Experimental.
	OutputFormat CfnEventBusErrorLogsOutputFormat_Firehose `field:"optional" json:"outputFormat" yaml:"outputFormat"`
	// Record fields that can be provided to a log delivery.
	// Experimental.
	RecordFields *[]CfnEventBusErrorLogsRecordFields `field:"optional" json:"recordFields" yaml:"recordFields"`
}

