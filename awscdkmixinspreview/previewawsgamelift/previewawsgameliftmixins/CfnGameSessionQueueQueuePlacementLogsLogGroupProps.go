package previewawsgameliftmixins


// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { mixins as gamelift_mixins } from '@aws-cdk/mixins-preview/aws-gamelift';
//   const cfnGameSessionQueueQueuePlacementLogsLogGroupProps: gamelift_mixins.CfnGameSessionQueueQueuePlacementLogsLogGroupProps = {
//     outputFormat: gamelift_mixins.CfnGameSessionQueueQueuePlacementLogsOutputFormat.LogGroup.PLAIN,
//     recordFields: [gamelift_mixins.CfnGameSessionQueueQueuePlacementLogsRecordFields.TIMESTAMP],
//   };
//
// Experimental.
type CfnGameSessionQueueQueuePlacementLogsLogGroupProps struct {
	// Format for log output, options are plain,json.
	// Experimental.
	OutputFormat CfnGameSessionQueueQueuePlacementLogsOutputFormat_LogGroup `field:"optional" json:"outputFormat" yaml:"outputFormat"`
	// Record fields that can be provided to a log delivery.
	// Experimental.
	RecordFields *[]CfnGameSessionQueueQueuePlacementLogsRecordFields `field:"optional" json:"recordFields" yaml:"recordFields"`
}

