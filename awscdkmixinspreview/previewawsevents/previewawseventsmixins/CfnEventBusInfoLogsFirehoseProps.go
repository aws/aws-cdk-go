package previewawseventsmixins


// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { mixins as events_mixins } from '@aws-cdk/mixins-preview/aws-events';
//   const cfnEventBusInfoLogsFirehoseProps: events_mixins.CfnEventBusInfoLogsFirehoseProps = {
//     outputFormat: events_mixins.CfnEventBusInfoLogsOutputFormat.Firehose.PLAIN,
//     recordFields: [events_mixins.CfnEventBusInfoLogsRecordFields.TIMESTAMP],
//   };
//
// Experimental.
type CfnEventBusInfoLogsFirehoseProps struct {
	// Format for log output, options are plain,json,raw.
	// Experimental.
	OutputFormat CfnEventBusInfoLogsOutputFormat_Firehose `field:"optional" json:"outputFormat" yaml:"outputFormat"`
	// Record fields that can be provided to a log delivery.
	// Experimental.
	RecordFields *[]CfnEventBusInfoLogsRecordFields `field:"optional" json:"recordFields" yaml:"recordFields"`
}

