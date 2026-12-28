package previewawsgameliftmixins


// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { mixins as gamelift_mixins } from '@aws-cdk/mixins-preview/aws-gamelift';
//   const cfnGameSessionQueueQueuePlacementLogsFirehoseProps: gamelift_mixins.CfnGameSessionQueueQueuePlacementLogsFirehoseProps = {
//     outputFormat: gamelift_mixins.CfnGameSessionQueueQueuePlacementLogsOutputFormat.Firehose.PLAIN,
//     recordFields: [gamelift_mixins.CfnGameSessionQueueQueuePlacementLogsRecordFields.TIMESTAMP],
//   };
//
// Experimental.
type CfnGameSessionQueueQueuePlacementLogsFirehoseProps struct {
	// Format for log output, options are plain,json,raw.
	// Experimental.
	OutputFormat CfnGameSessionQueueQueuePlacementLogsOutputFormat_Firehose `field:"optional" json:"outputFormat" yaml:"outputFormat"`
	// Record fields that can be provided to a log delivery.
	// Experimental.
	RecordFields *[]CfnGameSessionQueueQueuePlacementLogsRecordFields `field:"optional" json:"recordFields" yaml:"recordFields"`
}

