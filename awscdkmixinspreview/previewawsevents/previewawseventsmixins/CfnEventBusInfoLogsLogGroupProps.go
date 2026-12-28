package previewawseventsmixins


// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { mixins as events_mixins } from '@aws-cdk/mixins-preview/aws-events';
//   const cfnEventBusInfoLogsLogGroupProps: events_mixins.CfnEventBusInfoLogsLogGroupProps = {
//     outputFormat: events_mixins.CfnEventBusInfoLogsOutputFormat.LogGroup.PLAIN,
//     recordFields: [events_mixins.CfnEventBusInfoLogsRecordFields.TIMESTAMP],
//   };
//
// Experimental.
type CfnEventBusInfoLogsLogGroupProps struct {
	// Format for log output, options are plain,json.
	// Experimental.
	OutputFormat CfnEventBusInfoLogsOutputFormat_LogGroup `field:"optional" json:"outputFormat" yaml:"outputFormat"`
	// Record fields that can be provided to a log delivery.
	// Experimental.
	RecordFields *[]CfnEventBusInfoLogsRecordFields `field:"optional" json:"recordFields" yaml:"recordFields"`
}

