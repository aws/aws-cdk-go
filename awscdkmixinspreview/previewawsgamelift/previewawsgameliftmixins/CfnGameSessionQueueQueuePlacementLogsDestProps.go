package previewawsgameliftmixins


// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { mixins as gamelift_mixins } from '@aws-cdk/mixins-preview/aws-gamelift';
//   const cfnGameSessionQueueQueuePlacementLogsDestProps: gamelift_mixins.CfnGameSessionQueueQueuePlacementLogsDestProps = {
//     recordFields: [gamelift_mixins.CfnGameSessionQueueQueuePlacementLogsRecordFields.TIMESTAMP],
//   };
//
// Experimental.
type CfnGameSessionQueueQueuePlacementLogsDestProps struct {
	// Record fields that can be provided to a log delivery.
	// Experimental.
	RecordFields *[]CfnGameSessionQueueQueuePlacementLogsRecordFields `field:"optional" json:"recordFields" yaml:"recordFields"`
}

