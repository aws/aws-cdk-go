package previewawseventsmixins


// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { mixins as events_mixins } from '@aws-cdk/mixins-preview/aws-events';
//   const cfnEventBusErrorLogsLogGroupProps: events_mixins.CfnEventBusErrorLogsLogGroupProps = {
//     outputFormat: events_mixins.CfnEventBusErrorLogsOutputFormat.LogGroup.PLAIN,
//     recordFields: [events_mixins.CfnEventBusErrorLogsRecordFields.TIMESTAMP],
//   };
//
// Experimental.
type CfnEventBusErrorLogsLogGroupProps struct {
	// Format for log output, options are plain,json.
	// Experimental.
	OutputFormat CfnEventBusErrorLogsOutputFormat_LogGroup `field:"optional" json:"outputFormat" yaml:"outputFormat"`
	// Record fields that can be provided to a log delivery.
	// Experimental.
	RecordFields *[]CfnEventBusErrorLogsRecordFields `field:"optional" json:"recordFields" yaml:"recordFields"`
}

