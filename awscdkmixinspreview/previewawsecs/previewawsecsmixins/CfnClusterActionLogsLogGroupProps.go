package previewawsecsmixins


// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { mixins as ecs_mixins } from '@aws-cdk/mixins-preview/aws-ecs';
//   const cfnClusterActionLogsLogGroupProps: ecs_mixins.CfnClusterActionLogsLogGroupProps = {
//     outputFormat: ecs_mixins.CfnClusterActionLogsOutputFormat.LogGroup.JSON,
//     recordFields: [ecs_mixins.CfnClusterActionLogsRecordFields.TIMESTAMP],
//   };
//
// Experimental.
type CfnClusterActionLogsLogGroupProps struct {
	// Format for log output, options are json.
	// Experimental.
	OutputFormat CfnClusterActionLogsOutputFormat_LogGroup `field:"optional" json:"outputFormat" yaml:"outputFormat"`
	// Record fields that can be provided to a log delivery.
	// Experimental.
	RecordFields *[]CfnClusterActionLogsRecordFields `field:"optional" json:"recordFields" yaml:"recordFields"`
}

